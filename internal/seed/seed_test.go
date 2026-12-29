package seed_test

import (
	"context"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"todo/core"
	"todo/internal/seed"
	"todo/store"
)

func fixed(now time.Time) func() time.Time {
	return func() time.Time { return now }
}

// reopen opens the seeded data directory the way the app does, with
// store.Open, and builds the core over it, so the test observes what seed
// wrote through the same seam the window uses.
func reopen(t *testing.T, dir string, now func() time.Time) *core.Service {
	t.Helper()
	st, err := store.Open(filepath.Join(dir, "todo.db"))
	if err != nil {
		t.Fatalf("open seeded store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	svc, err := core.New(core.Deps{
		Store:          st,
		Now:            now,
		AttachmentsDir: filepath.Join(dir, "attachments"),
	})
	if err != nil {
		t.Fatalf("new core service: %v", err)
	}
	return svc
}

func sectionTasks(sections []core.TaskSection) []core.Task {
	var tasks []core.Task
	for _, section := range sections {
		tasks = append(tasks, section.Tasks...)
	}
	return tasks
}

func countTasks(tasks []core.Task, pred func(core.Task) bool) int {
	n := 0
	for _, task := range tasks {
		if pred(task) {
			n++
		}
	}
	return n
}

func TestRunCreatesAHundredTasksSpreadOverTheViews(t *testing.T) {
	// Tuesday the 8th: the week runs Dec 7–13 and the month has days after
	// it, so no dated bucket needs its fallback and every count is exact.
	now := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	dir := t.TempDir()

	summary, err := seed.Run(context.Background(), seed.Options{N: 100, Dir: dir, Now: fixed(now)})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	want := seed.Summary{
		Dir:       dir,
		Projects:  1,
		Tasks:     100,
		Inbox:     20,
		Overdue:   10,
		Today:     10,
		ThisWeek:  15,
		ThisMonth: 15,
		Project:   20,
		Subtask:   10,
		Completed: 5,
	}
	if summary != want {
		t.Errorf("summary = %+v, want %+v", summary, want)
	}

	svc := reopen(t, dir, fixed(now))
	ctx := context.Background()

	inbox, err := svc.Inbox(ctx)
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	if len(inbox) != want.Inbox-want.Completed {
		t.Errorf("unfinished Inbox has %d Tasks, want %d", len(inbox), want.Inbox-want.Completed)
	}
	inboxAll, err := svc.InboxWithCompleted(ctx)
	if err != nil {
		t.Fatalf("inbox with completed: %v", err)
	}
	if len(inboxAll) != want.Inbox {
		t.Errorf("Inbox with completed has %d Tasks, want %d", len(inboxAll), want.Inbox)
	}
	completed, err := svc.Completed(ctx)
	if err != nil {
		t.Fatalf("completed: %v", err)
	}
	if len(completed) != want.Completed {
		t.Errorf("Completed has %d Tasks, want %d", len(completed), want.Completed)
	}
	for _, task := range completed {
		if task.ParentType != "" || task.PlannedDate != "" {
			t.Errorf("completed Task %q has parent %q or planned date %q, want an Inbox Task", task.Title, task.ParentType, task.PlannedDate)
		}
	}

	today, err := svc.Today(ctx)
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	// Only the Overdue and Today buckets are planned on or before today.
	if len(today) != want.Overdue+want.Today {
		t.Errorf("Today has %d Tasks, want %d", len(today), want.Overdue+want.Today)
	}
	for i, task := range today {
		bucket := "逾期"
		if i >= want.Overdue {
			bucket = "今天"
		}
		if !strings.Contains(task.Title, " · "+bucket+" #") {
			t.Errorf("Today row %d is %q, want a %s Task in Order (overdue first)", i, task.Title, bucket)
		}
	}

	week, err := svc.ThisWeek(ctx)
	if err != nil {
		t.Fatalf("this week: %v", err)
	}
	// Dec 7–13: the 10 today Tasks, the 15 week Tasks (3 on each of Dec
	// 9–13), and the one overdue Task planned Dec 7, pinned first.
	if got, wantCount := len(sectionTasks(week)), 26; got != wantCount {
		t.Errorf("This Week has %d Tasks, want %d; sections %+v", got, wantCount, week)
	}
	if len(week) != 7 || !week[0].Overdue || len(week[0].Tasks) != 1 {
		t.Errorf("This Week sections = %+v, want an Overdue section of 1 first", week)
	}
	for i, date := range []string{"2026-12-08", "2026-12-09", "2026-12-10", "2026-12-11", "2026-12-12", "2026-12-13"} {
		if week[i+1].Start != date {
			t.Errorf("This Week section %d starts %q, want %q", i+1, week[i+1].Start, date)
		}
		wantCount := 3
		if i == 0 {
			wantCount = 10
		}
		if len(week[i+1].Tasks) != wantCount {
			t.Errorf("This Week section %q has %d Tasks, want %d", date, len(week[i+1].Tasks), wantCount)
		}
	}

	month, err := svc.ThisMonth(ctx)
	if err != nil {
		t.Fatalf("this month: %v", err)
	}
	// December: the 7 overdue Tasks planned Dec 1–7, the 10 today Tasks, the
	// 15 week Tasks, and the 15 month Tasks planned Dec 14–28.
	if got, wantCount := len(sectionTasks(month)), 47; got != wantCount {
		t.Errorf("This Month has %d Tasks, want %d; sections %+v", got, wantCount, month)
	}

	anytime, err := svc.Anytime(ctx)
	if err != nil {
		t.Fatalf("anytime: %v", err)
	}
	if len(anytime) != want.Project+want.Subtask {
		t.Errorf("Anytime has %d Tasks, want %d", len(anytime), want.Project+want.Subtask)
	}

	projects, err := svc.Projects(ctx)
	if err != nil {
		t.Fatalf("projects: %v", err)
	}
	if len(projects) != want.Projects {
		t.Fatalf("Projects = %d, want %d", len(projects), want.Projects)
	}
	projectTasks, err := svc.ProjectTasks(ctx, projects[0].ID)
	if err != nil {
		t.Fatalf("project tasks: %v", err)
	}
	if len(projectTasks) != want.Project+want.Subtask {
		t.Errorf("Project has %d Tasks, want %d", len(projectTasks), want.Project+want.Subtask)
	}
	subtasks := countTasks(projectTasks, func(task core.Task) bool { return task.ParentType == core.ParentTask })
	if subtasks != want.Subtask {
		t.Errorf("Project has %d Subtasks, want %d", subtasks, want.Subtask)
	}
	roots := map[string]bool{}
	for _, task := range projectTasks {
		if task.ParentType == core.ParentProject {
			roots[task.ID] = true
		}
	}
	for _, task := range projectTasks {
		if task.ParentType == core.ParentTask && !roots[task.ParentID] {
			t.Errorf("Subtask %q hangs under %s, which is not a Task of the Project", task.Title, task.ParentID)
		}
	}

	// Every Task title is "<中文 subject> · <bucket> #<n>", so the window
	// shows where a row came from and how far down it is.
	for _, task := range append(append([]core.Task{}, today...), projectTasks...) {
		if !titlePattern.MatchString(task.Title) {
			t.Errorf("title %q is not <subject> · <bucket> #<n>", task.Title)
		}
	}
}

var titlePattern = regexp.MustCompile(`^[\p{Han}]+ · (收件箱|逾期|今天|本周|本月|项目|子任务) #[1-9]\d*$`)

func TestProjectTitlesAreChineseAndNumbered(t *testing.T) {
	now := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	if _, err := seed.Run(context.Background(), seed.Options{N: 100, Dir: dir, Now: fixed(now)}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	projects, err := reopen(t, dir, fixed(now)).Projects(context.Background())
	if err != nil {
		t.Fatalf("projects: %v", err)
	}
	if len(projects) != 1 || !regexp.MustCompile(`^示例项目 1 · \p{Han}+$`).MatchString(projects[0].Title) {
		t.Errorf("projects = %+v, want one Chinese-titled 示例项目", projects)
	}
}

func TestRunKeepsEveryViewPopulatedOnTheLastDayOfTheWeekAndMonth(t *testing.T) {
	// Sunday Jan 31st 2027 with weeks starting Monday: the week ends today
	// and so does the month, so the week and month buckets fall back to
	// earlier days, where their Tasks show as overdue.
	now := time.Date(2027, 1, 31, 9, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	summary, err := seed.Run(context.Background(), seed.Options{N: 100, Dir: dir, Now: fixed(now)})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	svc := reopen(t, dir, fixed(now))
	ctx := context.Background()

	today, err := svc.Today(ctx)
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	// Every dated bucket is planned on or before today.
	if len(today) != summary.Overdue+summary.Today+summary.ThisWeek+summary.ThisMonth {
		t.Errorf("Today has %d Tasks, want all %d dated ones", len(today), summary.Overdue+summary.Today+summary.ThisWeek+summary.ThisMonth)
	}
	week, err := svc.ThisWeek(ctx)
	if err != nil {
		t.Fatalf("this week: %v", err)
	}
	if got := len(sectionTasks(week)); got < summary.ThisWeek {
		t.Errorf("This Week has %d Tasks, want at least the %d made for it", got, summary.ThisWeek)
	}
	if len(week) == 0 || !week[0].Overdue {
		t.Errorf("This Week sections = %+v, want the fallback Tasks pinned as Overdue first", week)
	}
	month, err := svc.ThisMonth(ctx)
	if err != nil {
		t.Fatalf("this month: %v", err)
	}
	if got := len(sectionTasks(month)); got < summary.ThisMonth {
		t.Errorf("This Month has %d Tasks, want at least the %d made for it", got, summary.ThisMonth)
	}
	if len(month) == 0 || !month[0].Overdue {
		t.Errorf("This Month sections = %+v, want the fallback Tasks pinned as Overdue first", month)
	}
}

func TestRunPlacesTheWeekByTheConfiguredWeekStart(t *testing.T) {
	// The same Sunday, with weeks starting Sunday: today is the week's
	// first day, so the week bucket lands on Feb 1–6, outside both This
	// Week's overdue days and January.
	now := time.Date(2027, 1, 31, 9, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	if _, err := seed.Run(context.Background(), seed.Options{N: 100, Dir: dir, Now: fixed(now)}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	svc := reopen(t, dir, fixed(now))
	ctx := context.Background()
	if _, err := svc.SetWeekStart(ctx, core.WeekStartSunday); err != nil {
		t.Fatalf("set week start: %v", err)
	}
	week, err := svc.ThisWeek(ctx)
	if err != nil {
		t.Fatalf("this week: %v", err)
	}
	// Jan 31 – Feb 6 holds only the 10 Tasks planned today: the week
	// bucket went to February and nothing else is dated this week.
	if got := len(sectionTasks(week)); got != 10 {
		t.Errorf("This Week (from Sunday) has %d Tasks, want the 10 planned today; sections %+v", got, week)
	}
}

func TestRunAddsToAnExistingDatabaseAndCreatesItsDirectory(t *testing.T) {
	now := time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
	dir := filepath.Join(t.TempDir(), "nested", "todo")

	// An Inbox Task made by the app itself survives the seed.
	st, err := store.Open(filepath.Join(dir, "todo.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	svc, err := core.New(core.Deps{Store: st, Now: fixed(now), AttachmentsDir: filepath.Join(dir, "attachments")})
	if err != nil {
		t.Fatalf("new core service: %v", err)
	}
	if _, err := svc.CreateTask(context.Background(), core.NewTask{Title: "已有的任务"}); err != nil {
		t.Fatalf("create task: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	for range 2 {
		if _, err := seed.Run(context.Background(), seed.Options{N: 100, Dir: dir, Now: fixed(now)}); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	svc = reopen(t, dir, fixed(now))
	ctx := context.Background()
	inbox, err := svc.Inbox(ctx)
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	if len(inbox) != 1+2*(20-5) {
		t.Errorf("unfinished Inbox has %d Tasks, want the existing one plus two runs' %d", len(inbox), 1+2*(20-5))
	}
	if inbox[0].Title != "已有的任务" {
		t.Errorf("first Inbox Task is %q, want the existing one to keep its Order", inbox[0].Title)
	}
}

func TestRunRefusesBadOptions(t *testing.T) {
	for _, tc := range []struct {
		name string
		opt  seed.Options
	}{
		{"zero tasks", seed.Options{N: 0, Dir: t.TempDir()}},
		{"negative tasks", seed.Options{N: -5, Dir: t.TempDir()}},
		{"no directory", seed.Options{N: 10}},
	} {
		if _, err := seed.Run(context.Background(), tc.opt); err == nil {
			t.Errorf("%s: Run succeeded, want an error", tc.name)
		}
	}
}
