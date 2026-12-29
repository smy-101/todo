// Package seed fills a data directory with example Tasks for checking how
// the window copes with many of them: `todo -seed N` creates N Tasks through
// core, spread over Inbox, Today, This Week, This Month and a few Projects
// with Subtasks, and quits without opening a window.
package seed

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"time"

	"todo/core"
	"todo/store"
)

// Options configure Run.
type Options struct {
	// N is how many Tasks to create; it must be positive.
	N int
	// Dir is the data directory todo.db lives in. attachments/ sits beside
	// it and is made by the first embedded Attachment. The directory is
	// created when missing; an existing database keeps its Tasks and gets N
	// more.
	Dir string
	// Now places the Planned Dates relative to its day, as the core's clock;
	// it is time.Now when nil.
	Now func() time.Time
}

// Summary counts what Run wrote.
type Summary struct {
	// Dir is the data directory written to.
	Dir string
	// Projects is how many Projects were created to hold the Project Tasks.
	Projects int
	// Tasks is how many Tasks were created.
	Tasks int
	// Inbox, Overdue, Today, ThisWeek, ThisMonth, Project and Subtask count
	// the Tasks by the bucket they were made for:
	//
	//   - Inbox: no parent and no Planned Date, so Inbox shows them.
	//   - Overdue: Planned Date 1 to 10 days before today, so Today shows
	//     them first as overdue.
	//   - Today: Planned Date today.
	//   - ThisWeek: Planned Date later this week (or earlier in it when the
	//     week has no day left, which shows them as overdue there).
	//   - ThisMonth: Planned Date after this week within the month (or
	//     earlier in the month when it has no such day).
	//   - Project: under one of the Projects, no Planned Date, so Anytime
	//     and the Project's view show them.
	//   - Subtask: under a Project Task, no Planned Date.
	Inbox, Overdue, Today, ThisWeek, ThisMonth, Project, Subtask int
	// Completed is how many of the Inbox Tasks were completed afterwards,
	// so Completed has rows too; Inbox keeps the other Inbox Tasks.
	Completed int
}

// Run creates opt.N example Tasks in opt.Dir through core and reports what
// it wrote. The database is opened without fsyncing commits (see
// store.OpenEphemeral): a data set made for a scroll check is worth minutes
// of nothing else.
func Run(ctx context.Context, opt Options) (Summary, error) {
	if opt.N <= 0 {
		return Summary{}, fmt.Errorf("seed: N must be positive, got %d", opt.N)
	}
	if opt.Dir == "" {
		return Summary{}, errors.New("seed: data directory is required")
	}
	clock := opt.Now
	if clock == nil {
		clock = time.Now
	}
	st, err := store.OpenEphemeral(filepath.Join(opt.Dir, "todo.db"))
	if err != nil {
		return Summary{}, err
	}
	defer st.Close()
	svc, err := core.New(core.Deps{
		Store:          st,
		Now:            clock,
		AttachmentsDir: filepath.Join(opt.Dir, "attachments"),
	})
	if err != nil {
		return Summary{}, err
	}
	summary, err := write(ctx, svc, opt.N, clock())
	summary.Dir = opt.Dir
	return summary, err
}

// buckets splits n Tasks over the buckets Summary counts, by share: a fifth
// Inbox; a tenth each Overdue, Today and Subtask; three twentieths each This
// Week and This Month; and the rest, about a fifth, Project Tasks. Completed
// is taken out of the Inbox bucket.
type buckets struct {
	inbox, overdue, today, week, month, project, subtask, completed int
}

func split(n int) buckets {
	b := buckets{
		inbox:     n / 5,
		overdue:   n / 10,
		today:     n / 10,
		week:      n * 3 / 20,
		month:     n * 3 / 20,
		subtask:   n / 10,
		completed: n / 20,
	}
	b.project = n - b.inbox - b.overdue - b.today - b.week - b.month - b.subtask
	return b
}

// projectCount is how many Projects n Tasks get: one per 2,500 Tasks, so a
// Project's view has several hundred rows at 10,000, and always at least one.
func projectCount(n int) int {
	count := n / 2500
	if count < 1 {
		return 1
	}
	return count
}

// subjects and projectSubjects name the example Tasks and Projects; a Task
// title is "<subject> · <bucket> #<n>", so the list shows where a row came
// from and how far it is down.
var subjects = [...]string{
	"写周报", "回复邮件", "整理笔记", "预约体检", "续订域名", "读书", "跑步", "买菜",
	"打扫房间", "给妈妈打电话", "复盘项目", "备份照片", "更新简历", "修自行车", "学英语",
	"练习吉他", "缴水电费", "整理发票", "规划旅行", "洗车",
}

var projectSubjects = [...]string{
	"迁移到新系统", "整理家庭照片", "读完一本长篇小说", "准备马拉松", "装修书房", "学会一道新菜",
}

// Bucket names as they appear in Task titles.
const (
	bucketInbox     = "收件箱"
	bucketOverdue   = "逾期"
	bucketToday     = "今天"
	bucketThisWeek  = "本周"
	bucketThisMonth = "本月"
	bucketProject   = "项目"
	bucketSubtask   = "子任务"
)

func write(ctx context.Context, svc *core.Service, n int, now time.Time) (Summary, error) {
	b := split(n)
	settings, err := svc.Settings(ctx)
	if err != nil {
		return Summary{}, fmt.Errorf("seed: read settings: %w", err)
	}
	days := planDays(now, settings.WeekStart.Weekday())

	summary := Summary{
		Tasks:     n,
		Inbox:     b.inbox,
		Overdue:   b.overdue,
		Today:     b.today,
		ThisWeek:  b.week,
		ThisMonth: b.month,
		Project:   b.project,
		Subtask:   b.subtask,
		Completed: b.completed,
	}

	// create makes one Task of a bucket: in the Inbox unless parent names a
	// container, with a Planned Date when planned is set.
	create := func(bucket string, seq int, parent core.TaskParent, planned string) (core.Task, error) {
		task, err := svc.CreateTask(ctx, core.NewTask{
			Title:      fmt.Sprintf("%s · %s #%d", subjects[seq%len(subjects)], bucket, seq+1),
			ParentType: parent.Type,
			ParentID:   parent.ID,
		})
		if err != nil {
			return core.Task{}, fmt.Errorf("seed: create %s task #%d: %w", bucket, seq+1, err)
		}
		if planned == "" {
			return task, nil
		}
		task, err = svc.UpdateTask(ctx, task.ID, core.TaskPatch{PlannedDate: &planned})
		if err != nil {
			return core.Task{}, fmt.Errorf("seed: plan %s task #%d for %s: %w", bucket, seq+1, planned, err)
		}
		return task, nil
	}

	projectIDs := make([]string, 0, projectCount(n))
	for i := range projectCount(n) {
		project, err := svc.CreateProject(ctx, core.NewProject{
			Title: fmt.Sprintf("示例项目 %d · %s", i+1, projectSubjects[i%len(projectSubjects)]),
		})
		if err != nil {
			return Summary{}, fmt.Errorf("seed: create project #%d: %w", i+1, err)
		}
		projectIDs = append(projectIDs, project.ID)
	}
	summary.Projects = len(projectIDs)

	inboxTasks := make([]core.Task, 0, b.inbox)
	for i := range b.inbox {
		task, err := create(bucketInbox, i, core.TaskParent{}, "")
		if err != nil {
			return Summary{}, err
		}
		inboxTasks = append(inboxTasks, task)
	}
	for _, group := range []struct {
		bucket string
		count  int
		days   []string
	}{
		{bucketOverdue, b.overdue, days.overdue},
		{bucketToday, b.today, days.today},
		{bucketThisWeek, b.week, days.week},
		{bucketThisMonth, b.month, days.month},
	} {
		for i := range group.count {
			if _, err := create(group.bucket, i, core.TaskParent{}, group.days[i%len(group.days)]); err != nil {
				return Summary{}, err
			}
		}
	}

	// The Project Tasks are dealt out to the Projects in blocks, so each
	// Project holds about as many.
	perProject := b.project / len(projectIDs)
	if perProject < 1 {
		perProject = 1
	}
	projectTasks := make([]core.Task, 0, b.project)
	for i := range b.project {
		parent := core.TaskParent{Type: core.ParentProject, ID: projectIDs[min(i/perProject, len(projectIDs)-1)]}
		task, err := create(bucketProject, i, parent, "")
		if err != nil {
			return Summary{}, err
		}
		projectTasks = append(projectTasks, task)
	}
	// Every second Project Task gets one Subtask, so every Project has them.
	for i := range b.subtask {
		parent := core.TaskParent{Type: core.ParentTask, ID: projectTasks[min(2*i, len(projectTasks)-1)].ID}
		if _, err := create(bucketSubtask, i, parent, ""); err != nil {
			return Summary{}, err
		}
	}

	// The last Inbox Tasks are the ones completed, so the unfinished Inbox
	// keeps its Order from the first.
	for _, task := range inboxTasks[b.inbox-b.completed:] {
		if _, err := svc.CompleteTask(ctx, task.ID); err != nil {
			return Summary{}, fmt.Errorf("seed: complete inbox task %s: %w", task.ID, err)
		}
	}
	return summary, nil
}

// days lists the Planned Dates of the dated buckets, as YYYY-MM-DD.
type days struct {
	overdue, today, week, month []string
}

const dateLayout = "2006-01-02"

// planDays places the dated buckets around today, the day of now, with
// weeks starting on weekStart as the settings have them:
//
//   - overdue: the 10 days before today;
//   - today: today;
//   - week: the days after today within the current week, or when today is
//     the week's last day, the days of the week before it;
//   - month: the days after the current week within the month, or when the
//     week holds the month's last day, the 10 days before today within the
//     month.
//
// The alternatives keep This Week and This Month populated on any day of the
// week and month; their Tasks are overdue, so the View pins them first.
func planDays(now time.Time, weekStart time.Weekday) days {
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	format := func(t time.Time) string { return t.Format(dateLayout) }
	rangeDays := func(from, to time.Time) []string {
		var out []string
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			out = append(out, format(d))
		}
		return out
	}

	var d days
	for k := 10; k >= 1; k-- {
		d.overdue = append(d.overdue, format(today.AddDate(0, 0, -k)))
	}
	d.today = []string{format(today)}

	offset := (int(today.Weekday()) - int(weekStart) + 7) % 7
	weekStartDay := today.AddDate(0, 0, -offset)
	weekEnd := weekStartDay.AddDate(0, 0, 6)
	d.week = rangeDays(today.AddDate(0, 0, 1), weekEnd)
	if len(d.week) == 0 {
		d.week = rangeDays(weekStartDay, today.AddDate(0, 0, -1))
	}

	monthStart := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, now.Location())
	monthEnd := monthStart.AddDate(0, 1, -1)
	d.month = rangeDays(weekEnd.AddDate(0, 0, 1), monthEnd)
	if len(d.month) == 0 {
		from := today.AddDate(0, 0, -10)
		if from.Before(monthStart) {
			from = monthStart
		}
		d.month = rangeDays(from, today.AddDate(0, 0, -1))
	}
	return d
}
