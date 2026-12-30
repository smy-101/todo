package ui_test

import (
	"context"
	"slices"
	"testing"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

func (h *harness) setDates(id, planned, deadline string) {
	h.t.Helper()
	patch := core.TaskPatch{}
	if planned != "" {
		patch.PlannedDate = &planned
	}
	if deadline != "" {
		patch.Deadline = &deadline
	}
	if _, err := h.svc.UpdateTask(context.Background(), id, patch); err != nil {
		h.t.Fatalf("set dates on %s: %v", id, err)
	}
}

func (h *harness) createDated(title, planned, deadline string) core.Task {
	h.t.Helper()
	task, err := h.svc.CreateTask(context.Background(), core.NewTask{Title: title})
	if err != nil {
		h.t.Fatalf("create task %q: %v", title, err)
	}
	h.setDates(task.ID, planned, deadline)
	return task
}

func (h *harness) stored(id string) core.Task {
	h.t.Helper()
	task, err := h.store.GetTask(context.Background(), id)
	if err != nil {
		h.t.Fatalf("get task %s: %v", id, err)
	}
	return task
}

func exactCount(tt *mui.Tester, s string) int {
	n := 0
	for _, text := range tt.Texts() {
		if text == s {
			n++
		}
	}
	return n
}

func (h *harness) top(title string) float32 {
	h.t.Helper()
	rect, ok := h.tt.Find(title)
	if !ok {
		h.t.Fatalf("task %q not shown; texts %q", title, h.tt.Texts())
	}
	return rect.Y
}

func TestTodayViewShowsOverdueFirstAndExcludesFuture(t *testing.T) {
	h := newHarness(t)
	yesterday := h.createDated("昨天任务", "2026-12-28", "")
	h.createDated("今天任务", "2026-12-29", "")
	h.createDated("明天任务", "2026-12-30", "")
	deadlineOverdue := h.createDated("截止逾期任务", "2026-12-29", "2026-12-28")
	completed := h.createDated("已完成任务", "2026-12-29", "")
	if _, err := h.svc.CompleteTask(context.Background(), completed.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	h.restart()

	if err := h.tt.Click("今天"); err != nil {
		t.Fatalf("open Today from sidebar: %v", err)
	}
	// The reschedule action sits in the header's more menu while any Task
	// is overdue.
	if items := h.moreMenuItems(); !slices.Contains(items, "把逾期的改到今天") {
		t.Fatalf("Today's more menu is missing the reschedule action: %v; texts %q", items, h.tt.Texts())
	}
	if h.tt.HasText("明天任务") {
		t.Errorf("future task shows in Today; texts %q", h.tt.Texts())
	}
	// 显示已完成 is on, so a Task completed today stays in Today, after the
	// unfinished ones; turning it off hides the row again.
	if !h.tt.HasExactText("已完成任务") {
		t.Errorf("completed task is missing from Today with 显示已完成 on; texts %q", h.tt.Texts())
	}
	if got := h.top("今天任务"); got >= h.top("已完成任务") {
		t.Errorf("completed row Y=%v, want below the unfinished row Y=%v", h.top("已完成任务"), got)
	}
	h.chooseMore("显示已完成")
	if h.tt.HasText("已完成任务") {
		t.Errorf("completed task still shows in Today after hiding completed; texts %q", h.tt.Texts())
	}
	for _, title := range []string{"昨天任务", "今天任务", "截止逾期任务"} {
		if !h.tt.HasText(title) {
			t.Errorf("Today is missing %q; texts %q", title, h.tt.Texts())
		}
	}
	if got := h.top("昨天任务"); got >= h.top("截止逾期任务") {
		t.Errorf("yesterday task Y=%v, want above deadline-overdue task Y=%v", got, h.top("截止逾期任务"))
	}
	if got := h.top("截止逾期任务"); got >= h.top("今天任务") {
		t.Errorf("overdue task Y=%v, want above today task Y=%v", got, h.top("今天任务"))
	}
	if got := exactCount(h.tt, "逾期"); got != 2 {
		t.Errorf("overdue markers = %d, want 2 (yesterday and deadline overdue); texts %q", got, h.tt.Texts())
	}
	if h.stored(yesterday.ID).PlannedDate != "2026-12-28" {
		t.Errorf("yesterday task changed without a reschedule")
	}
	if h.stored(deadlineOverdue.ID).Deadline != "2026-12-28" {
		t.Errorf("deadline changed without a reschedule")
	}
	h.noUntracked()
}

func TestInboxMarksDeadlineOverdueTask(t *testing.T) {
	h := newHarness(t)
	h.createDated("截止逾期", "", "2026-12-28")
	h.createDated("正常任务", "", "2026-12-30")
	h.restart()

	if !h.tt.HasExactText("逾期") {
		t.Fatalf("deadline-overdue task is not marked; texts %q", h.tt.Texts())
	}
	if got := exactCount(h.tt, "逾期"); got != 1 {
		t.Errorf("overdue markers = %d, want 1; texts %q", got, h.tt.Texts())
	}
	// A set date is a chip on the row, 计划 12-29; an unset one is no text
	// at all and takes no room, only an action that shows as the row is
	// hovered.
	if !h.tt.HasExactText("截止 12-28") {
		t.Errorf("deadline chip is not shown; texts %q", h.tt.Texts())
	}
	if h.tt.HasText("未设置") || h.tt.HasExactText("+ 计划日") {
		t.Errorf("unset date should be a hover action, not a text saying so; texts %q", h.tt.Texts())
	}
	if err := h.tt.Hover("截止逾期"); err != nil {
		t.Fatalf("hover the row: %v", err)
	}
	if !h.tt.HasExactText("+ 计划日") {
		t.Errorf("hovered row is missing its planned-date action; texts %q", h.tt.Texts())
	}

	h.noUntracked()
}

func TestCalendarPopoverSetsChangesAndClearsDates(t *testing.T) {
	h := newHarness(t)
	task := h.addTask("买牛奶")

	// A date the Task does not have is set from an action that shows as the
	// row is hovered or chosen; it takes no click while it is hidden.
	if err := h.tt.Hover("买牛奶"); err != nil {
		t.Fatalf("hover the row: %v", err)
	}
	if err := h.tt.Click("截止日：买牛奶"); err != nil {
		t.Fatalf("open deadline calendar from list row: %v", err)
	}
	if !h.tt.HasExactText("清除") {
		t.Fatalf("calendar popover did not open; texts %q", h.tt.Texts())
	}
	h.tt.Key(0, mui.KeyRight)
	h.tt.Key(0, mui.KeyEnter)
	if h.tt.HasExactText("清除") {
		t.Fatalf("calendar popover stayed open after choosing a day; texts %q", h.tt.Texts())
	}
	got := h.stored(task.ID)
	if got.Deadline != "2026-12-30" {
		t.Errorf("deadline = %q, want 2026-12-30", got.Deadline)
	}
	if got.PlannedDate != "" {
		t.Errorf("planned_date = %q, want empty when only deadline was set", got.PlannedDate)
	}
	if !h.tt.HasExactText("截止 12-30") || !h.tt.HasExactText("+ 计划日") {
		t.Errorf("row dates not updated; texts %q", h.tt.Texts())
	}

	if err := h.tt.Click("截止日：买牛奶"); err != nil {
		t.Fatalf("reopen deadline calendar: %v", err)
	}
	h.tt.Key(0, mui.KeyRight)
	h.tt.Key(0, mui.KeyEnter)
	if got := h.stored(task.ID); got.Deadline != "2026-12-31" {
		t.Errorf("changed deadline = %q, want 2026-12-31", got.Deadline)
	}
	if !h.tt.HasExactText("截止 12-31") {
		t.Errorf("row deadline not changed; texts %q", h.tt.Texts())
	}

	if err := h.tt.Click("截止日：买牛奶"); err != nil {
		t.Fatalf("open deadline calendar to clear: %v", err)
	}
	if err := h.tt.Click("清除"); err != nil {
		t.Fatalf("clear deadline: %v", err)
	}
	if got := h.stored(task.ID); got.Deadline != "" {
		t.Errorf("deadline after clear = %q, want empty", got.Deadline)
	}
	if !h.tt.HasExactText("+ 截止日") {
		t.Errorf("row still shows a deadline; texts %q", h.tt.Texts())
	}

	if err := h.tt.Click("买牛奶"); err != nil {
		t.Fatalf("select task: %v", err)
	}
	if err := h.tt.Click("计划日"); err != nil {
		t.Fatalf("open planned-date calendar from details panel: %v", err)
	}
	if !h.tt.HasExactText("清除") {
		t.Fatalf("details calendar popover did not open; texts %q", h.tt.Texts())
	}
	h.tt.Key(0, mui.KeyEnter)
	if got := h.stored(task.ID); got.PlannedDate != "2026-12-29" {
		t.Errorf("planned_date = %q, want today 2026-12-29", got.PlannedDate)
	}
	if got := h.inbox(); len(got) != 0 {
		t.Errorf("task with a Planned Date still in Inbox: %v", titles(got))
	}
	if h.tt.HasText("买牛奶") {
		t.Errorf("task with a Planned Date still shown in Inbox; texts %q", h.tt.Texts())
	}
	if !h.tt.HasText("收件箱是空的") {
		t.Errorf("Inbox empty state not shown; texts %q", h.tt.Texts())
	}

	h.tt.Key(mui.Cmd, mui.Key2)
	if !h.tt.HasExactText("买牛奶") {
		t.Fatalf("task missing from Today; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("买牛奶"); err != nil {
		t.Fatalf("select task in Today: %v", err)
	}
	if err := h.tt.Click("计划日"); err != nil {
		t.Fatalf("open planned-date calendar in Today: %v", err)
	}
	if err := h.tt.Click("清除"); err != nil {
		t.Fatalf("clear planned date: %v", err)
	}
	if got := h.stored(task.ID); got.PlannedDate != "" {
		t.Errorf("planned_date after clear = %q, want empty", got.PlannedDate)
	}
	if h.tt.HasText("买牛奶") {
		t.Errorf("task with cleared Planned Date still shown in Today; texts %q", h.tt.Texts())
	}
	if !h.tt.HasText("今天没有要做的任务") {
		t.Errorf("Today empty state not shown; texts %q", h.tt.Texts())
	}

	h.tt.Key(mui.Cmd, mui.Key1)
	if got, want := titles(h.inbox()), []string{"买牛奶"}; !slices.Equal(got, want) {
		t.Errorf("inbox after clearing planned date = %v, want %v", got, want)
	}
	if !h.tt.HasExactText("买牛奶") {
		t.Errorf("task not back in Inbox after clearing planned date; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestCtrlArrowReschedulesSelectedTask(t *testing.T) {
	h := newHarness(t)
	backward := h.addTask("向后改期")
	if err := h.tt.Click("向后改期"); err != nil {
		t.Fatalf("select task: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyRight)
	if got := h.stored(backward.ID); got.PlannedDate != "2026-12-30" || got.RolloverCount != 0 {
		t.Errorf("no-date task after Ctrl+Right = planned %q rollover %d, want 2026-12-30 and 0", got.PlannedDate, got.RolloverCount)
	}
	if len(h.inbox()) != 0 {
		t.Errorf("task still in Inbox after reschedule: %v", titles(h.inbox()))
	}

	forward := h.addTask("向前改期")
	if err := h.tt.Click("向前改期"); err != nil {
		t.Fatalf("select second task: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyLeft)
	if got := h.stored(forward.ID); got.PlannedDate != "2026-12-28" || got.RolloverCount != 0 {
		t.Errorf("no-date task after Ctrl+Left = planned %q rollover %d, want 2026-12-28 and 0", got.PlannedDate, got.RolloverCount)
	}

	h.tt.Key(mui.Cmd, mui.Key2)
	if !h.tt.HasExactText("向前改期") {
		t.Fatalf("rescheduled task missing from Today; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("向前改期"); err != nil {
		t.Fatalf("select task in Today: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyRight)
	if got := h.stored(forward.ID); got.PlannedDate != "2026-12-29" || got.RolloverCount != 0 {
		t.Errorf("dated task after Ctrl+Right = planned %q rollover %d, want 2026-12-29 and 0", got.PlannedDate, got.RolloverCount)
	}
	if !h.tt.HasExactText("向前改期") {
		t.Errorf("task planned today disappeared from Today; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestTodayRescheduleOverdueButtonMovesOverdueToToday(t *testing.T) {
	h := newHarness(t)
	overdue := h.createDated("昨天逾期", "2026-12-28", "")
	overdueTwo := h.createDated("前天逾期", "2026-12-27", "")
	today := h.createDated("今天任务", "2026-12-29", "")
	future := h.createDated("明天任务", "2026-12-30", "")
	futureDeadlineOverdue := h.createDated("明天但截止逾期", "2026-12-30", "2026-12-28")
	deadlineOverdue := h.createDated("截止逾期任务", "2026-12-29", "2026-12-28")
	datelessOverdue := h.createDated("无计划截止逾期", "", "2026-12-28")
	h.restart()

	h.tt.Key(mui.Cmd, mui.Key2)
	if got := exactCount(h.tt, "逾期"); got != 2 {
		t.Fatalf("overdue markers before action = %d, want 2 (one-day badges); texts %q", got, h.tt.Texts())
	}
	// The task two days overdue says how many.
	if !h.tt.HasExactText("逾期 2 天") {
		t.Errorf("two-day overdue badge missing; texts %q", h.tt.Texts())
	}
	h.chooseMore("把逾期的改到今天")
	if !h.tt.HasExactText("已把 4 个逾期的任务改到今天") {
		t.Errorf("reschedule toast missing; texts %q", h.tt.Texts())
	}
	for _, id := range []string{overdue.ID, overdueTwo.ID, futureDeadlineOverdue.ID, datelessOverdue.ID} {
		task := h.stored(id)
		if task.PlannedDate != "2026-12-29" {
			t.Errorf("%q planned_date = %q, want today 2026-12-29", task.Title, task.PlannedDate)
		}
		if task.RolloverCount != 0 {
			t.Errorf("%q rollover_count = %d, want unchanged 0", task.Title, task.RolloverCount)
		}
	}
	if got := h.stored(today.ID); got.PlannedDate != "2026-12-29" {
		t.Errorf("today task planned_date = %q, want unchanged 2026-12-29", got.PlannedDate)
	}
	if got := h.stored(future.ID); got.PlannedDate != "2026-12-30" {
		t.Errorf("future task planned_date = %q, want unchanged 2026-12-30", got.PlannedDate)
	}
	for _, title := range []string{"昨天逾期", "前天逾期", "今天任务", "明天但截止逾期", "截止逾期任务", "无计划截止逾期"} {
		if !h.tt.HasExactText(title) {
			t.Errorf("%q missing from Today after action; texts %q", title, h.tt.Texts())
		}
	}
	if h.tt.HasText("明天任务") {
		t.Errorf("future task appeared in Today; texts %q", h.tt.Texts())
	}
	if got := exactCount(h.tt, "逾期"); got != 3 {
		t.Errorf("overdue markers after action = %d, want 3 (only past deadlines remain overdue); texts %q", got, h.tt.Texts())
	}
	if got := h.stored(deadlineOverdue.ID); got.PlannedDate != "2026-12-29" || got.Deadline != "2026-12-28" {
		t.Errorf("deadline-overdue task changed = planned %q deadline %q", got.PlannedDate, got.Deadline)
	}
	if inbox := h.inbox(); len(inbox) != 0 {
		t.Errorf("inbox still has overdue tasks after action: %v", titles(inbox))
	}
	h.noUntracked()
}
