package ui_test

import (
	"slices"
	"testing"

	mui "github.com/egoist/mygo/ui"
)

// createInline presses the new Task's button or key, types title into the
// inline field and submits it.
func (h *harness) createInline(t *testing.T, title string) {
	h.t.Helper()
	if !h.tt.Focused("新任务标题") {
		h.t.Fatalf("the inline title is not focused; texts %q", h.tt.Texts())
	}
	h.tt.Type(title)
	h.tt.Key(0, mui.KeyEnter)
}

func TestNewTaskButtonInTheHeaderCreatesInline(t *testing.T) {
	h := newHarness(t)

	if info, ok := h.tt.AccessByRole(mui.RoleButton, "新建任务"); !ok {
		t.Fatalf("the page header has no 新建任务 button; texts %q", h.tt.Texts())
	} else if info.Description != "新建任务 · Enter" {
		t.Errorf("新建任务 button description = %q, want its key in the tooltip", info.Description)
	}
	if err := h.tt.Click("新建任务"); err != nil {
		t.Fatalf("click 新建任务: %v", err)
	}
	if !h.tt.Focused("新任务标题") {
		t.Fatalf("新建任务 did not open the focused inline title; texts %q", h.tt.Texts())
	}
	h.createInline(t, "买牛奶")
	if got, want := titles(h.inbox()), []string{"买牛奶"}; !slices.Equal(got, want) {
		t.Fatalf("inbox titles = %v, want %v", got, want)
	}
	// With the list empty, its empty state offers the button too; once a
	// Task is there, that one is gone and the header's stays.
	if got := exactCount(h.tt, "新建任务"); got != 1 {
		t.Errorf("新建任务 texts = %d, want the header's alone; texts %q", got, h.tt.Texts())
	}
	h.noUntracked()

	h.restart()
	if err := h.tt.Click("新建任务"); err != nil {
		t.Fatalf("click 新建任务 after restart: %v", err)
	}
	h.createInline(t, "写周报")
	if got, want := titles(h.inbox()), []string{"买牛奶", "写周报"}; !slices.Equal(got, want) {
		t.Errorf("inbox titles = %v, want %v", got, want)
	}
}

func TestEmptyStateOffersANewTaskButtonWhereATaskCanBeCreated(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()

	// The empty state's button beside the hint that names the key.
	if got := exactCount(h.tt, "新建任务"); got != 2 {
		t.Errorf("新建任务 texts = %d, want the header's and the empty state's; texts %q", got, h.tt.Texts())
	}
	// The empty state's button, under its hint, opens the inline title like
	// the header's does.
	hint, ok := h.tt.Find("收件箱是空的，按 Enter 新建任务")
	if !ok {
		t.Fatalf("the empty state's hint is not shown; texts %q", h.tt.Texts())
	}
	h.tt.ClickAt(mui.Point{X: hint.X + 24, Y: hint.Y + hint.H + 16})
	if !h.tt.Focused("新任务标题") {
		t.Fatalf("the empty state's new-task button did not open the inline title; texts %q", h.tt.Texts())
	}
	h.tt.Key(0, mui.KeyEscape)

	// The Views that only show what happened offer no button.
	h.tt.Key(mui.Cmd, mui.Key7)
	if h.tt.HasExactText("新建任务") {
		t.Errorf("Completed offers a 新建任务 button; texts %q", h.tt.Texts())
	}
	h.tt.Key(mui.Cmd, mui.Key1)
	if err := h.tt.Click("回收站"); err != nil {
		t.Fatalf("open the Trash: %v", err)
	}
	if h.tt.HasExactText("新建任务") {
		t.Errorf("Trash offers a 新建任务 button; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestTaskCreatedInADatedViewStaysInThatView(t *testing.T) {
	h := newHarness(t)

	// Today: planned today, so it stays in Today instead of falling into
	// the Inbox.
	h.tt.Key(mui.Cmd, mui.Key2)
	if err := h.tt.Click("新建任务"); err != nil {
		t.Fatalf("click 新建任务 in Today: %v", err)
	}
	h.createInline(t, "去西湖")
	if got, want := titles(h.today()), []string{"去西湖"}; !slices.Equal(got, want) {
		t.Fatalf("today after creating in Today = %v, want %v", got, want)
	}
	if inbox := h.inbox(); len(inbox) != 0 {
		t.Errorf("inbox after creating in Today = %v, want empty", titles(inbox))
	}
	if !h.tt.HasExactText("去西湖") {
		t.Errorf("the new Task is not listed in Today where it was made; texts %q", h.tt.Texts())
	}
	if !h.tt.HasExactText("计划 12-29") {
		t.Errorf("the new Task's row does not show its Planned Date; texts %q", h.tt.Texts())
	}

	// This Week and This Month: today too, the first day of theirs that is
	// not past, under today's section; each made Task is planned today, so
	// Today lists them all.
	made := []string{"去西湖"}
	for _, tc := range []struct {
		key  mui.Key
		view string
	}{{mui.Key3, "本周"}, {mui.Key4, "本月"}} {
		h.tt.Key(mui.Cmd, tc.key)
		if err := h.tt.Click("新建任务"); err != nil {
			t.Fatalf("click 新建任务 in %s: %v", tc.view, err)
		}
		h.createInline(t, tc.view+"新建")
		made = append(made, tc.view+"新建")
		if got, want := titles(h.today()), made; !slices.Equal(got, want) {
			t.Errorf("today after creating in %s = %v, want %v", tc.view, got, want)
		}
		if !h.tt.HasExactText(tc.view + "新建") {
			t.Errorf("the Task made in %s is not listed there; texts %q", tc.view, h.tt.Texts())
		}
	}

	// Upcoming: tomorrow, its first day.
	h.tt.Key(mui.Cmd, mui.Key5)
	if err := h.tt.Click("新建任务"); err != nil {
		t.Fatalf("click 新建任务 in Upcoming: %v", err)
	}
	h.createInline(t, "未来新建")
	stored := h.stored(h.unfinishedByTitle("未来新建"))
	if stored.PlannedDate != "2026-12-30" {
		t.Errorf("planned date of the Task made in Upcoming = %q, want tomorrow 2026-12-30", stored.PlannedDate)
	}
	if !h.tt.HasExactText("未来新建") || !h.tt.HasExactText("计划 12-30") {
		t.Errorf("the Task made in Upcoming is not listed there with its date; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestTaskCreatedInAnytimeJoinsTheInboxAndSaysSo(t *testing.T) {
	h := newHarness(t)

	h.tt.Key(mui.Cmd, mui.Key6)
	if err := h.tt.Click("新建任务"); err != nil {
		t.Fatalf("click 新建任务 in Anytime: %v", err)
	}
	h.createInline(t, "想到一件事")
	if got, want := titles(h.inbox()), []string{"想到一件事"}; !slices.Equal(got, want) {
		t.Fatalf("inbox after creating in Anytime = %v, want %v", got, want)
	}
	if !h.tt.HasText("已加入收件箱") {
		t.Errorf("creating in Anytime is not explained; texts %q", h.tt.Texts())
	}
	if !h.tt.HasText("随时没有任务") {
		t.Errorf("Anytime should stay empty until the Task is classified; texts %q", h.tt.Texts())
	}
	h.toastGone()
	h.noUntracked()
}

// unfinishedByTitle returns the id of the unfinished Task titled title
// among Today's and Upcoming's.
func (h *harness) unfinishedByTitle(title string) string {
	h.t.Helper()
	tasks, err := h.svc.Today(h.t.Context())
	if err != nil {
		h.t.Fatalf("today: %v", err)
	}
	sections, err := h.svc.Upcoming(h.t.Context())
	if err != nil {
		h.t.Fatalf("upcoming: %v", err)
	}
	for _, section := range sections {
		tasks = append(tasks, section.Tasks...)
	}
	for _, task := range tasks {
		if task.Title == title {
			return task.ID
		}
	}
	h.t.Fatalf("unfinished task %q not found", title)
	return ""
}

func TestUpcomingViewListsEverythingAfterTodayByMonth(t *testing.T) {
	// 2026-12-29 (Tuesday): 下周三 is 2027-01-06, in another month, which
	// no View listed before.
	h := newHarness(t)
	h.createDated("明天任务", "2026-12-30", "")
	h.createDated("下周三去西湖", "2027-01-06", "")
	h.createDated("一月十五", "2027-01-15", "")
	h.createDated("二月三日", "2027-02-03", "")
	h.createDated("今天任务", "2026-12-29", "")
	h.createDated("昨天逾期", "2026-12-28", "")
	h.createDated("收件箱任务", "", "")
	completed := h.createDated("完成的任务", "2026-12-30", "")
	if _, err := h.svc.CompleteTask(h.t.Context(), completed.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	h.restart()

	h.tt.Key(mui.Cmd, mui.Key5)
	if got := exactCount(h.tt, "未来"); got != 2 {
		t.Errorf("未来 texts = %d, want sidebar item and heading; texts %q", got, h.tt.Texts())
	}
	for _, title := range []string{"明天任务", "完成的任务", "下周三去西湖", "一月十五", "二月三日"} {
		if !h.tt.HasExactText(title) {
			t.Errorf("Upcoming is missing %q; texts %q", title, h.tt.Texts())
		}
	}
	for _, title := range []string{"今天任务", "昨天逾期", "收件箱任务"} {
		if h.tt.HasText(title) {
			t.Errorf("Upcoming unexpectedly shows %q; texts %q", title, h.tt.Texts())
		}
	}
	// Month sections in order, the year said when it is not today's; every
	// row shows its date, the whole date in another year.
	for _, header := range []string{"12月", "2027年1月", "2027年2月"} {
		if !h.tt.HasExactText(header) {
			t.Errorf("Upcoming is missing section header %q; texts %q", header, h.tt.Texts())
		}
	}
	if !(h.top("12月") < h.top("明天任务") && h.top("明天任务") < h.top("2027年1月") &&
		h.top("2027年1月") < h.top("下周三去西湖") && h.top("下周三去西湖") < h.top("一月十五") &&
		h.top("一月十五") < h.top("2027年2月") && h.top("2027年2月") < h.top("二月三日")) {
		t.Errorf("Upcoming rows are not in month then date order; texts %q", h.tt.Texts())
	}
	if !h.tt.HasExactText("计划 12-30") || !h.tt.HasExactText("计划 2027-01-06") {
		t.Errorf("Upcoming rows do not show their Planned Dates; texts %q", h.tt.Texts())
	}
	if items := h.moreMenuItems(); slices.Contains(items, "全部顺延") {
		t.Errorf("Upcoming's more menu offers a Rollover, which is for Overdue Tasks of a period View: %v", items)
	}
	// The default sidebar counts Inbox, Today and Upcoming only.
	if got, want := bareBadges(h.tt), []string{"1", "2", "4"}; !slices.Equal(got, want) {
		t.Errorf("sidebar badges = %v, want %v (收件箱 1, 今天 2, 未来 4); texts %q", got, want, h.tt.Texts())
	}
	h.tt.Key(mui.Cmd, mui.Key6)
	if !h.tt.HasText("随时没有任务") {
		t.Errorf("Ctrl+6 is not Anytime; texts %q", h.tt.Texts())
	}
	h.tt.Key(mui.Cmd, mui.Key7)
	// Ctrl+7 still opens Completed, which is not in the default sidebar.
	if got := exactCount(h.tt, "已完成"); got != 1 || h.tt.HasExactText("明天任务") || !h.tt.HasExactText("完成的任务") {
		t.Errorf("Ctrl+7 is not Completed; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}
