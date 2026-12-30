package ui_test

import (
	"context"
	"testing"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

func (h *harness) setRepeatRule(id, rrule string) {
	h.t.Helper()
	if _, err := h.svc.UpdateTask(context.Background(), id, core.TaskPatch{RepeatRule: &rrule}); err != nil {
		h.t.Fatalf("set repeat rule on %s: %v", id, err)
	}
}

func (h *harness) today() []core.Task {
	h.t.Helper()
	tasks, err := h.svc.Today(context.Background())
	if err != nil {
		h.t.Fatalf("today: %v", err)
	}
	return tasks
}

func TestDetailsPanelSetsModifiesAndCancelsRepeatRule(t *testing.T) {
	h := newHarness(t)
	task := h.addTask("写周报")

	if err := h.tt.Click("写周报"); err != nil {
		t.Fatalf("select task: %v", err)
	}
	// With no rule the select alone says 不重复; no line repeats it.
	if info, ok := h.tt.AccessByRole(mui.RolePopUpButton, "重复规则"); !ok || info.Value != "不重复" {
		t.Fatalf("details panel's repeat select = %+v, want 不重复; texts %q", info, h.tt.Texts())
	}
	if h.tt.HasText("重复：") {
		t.Errorf("no rule, yet a description line shows: texts %q", h.tt.Texts())
	}

	// Set every day.
	if err := h.tt.Click("重复规则"); err != nil {
		t.Fatalf("open repeat rule select: %v", err)
	}
	if err := h.tt.Click("每天"); err != nil {
		t.Fatalf("choose daily: %v", err)
	}
	if got := h.stored(task.ID); got.RepeatRule != "FREQ=DAILY" || got.SeriesID == "" {
		t.Fatalf("task after choosing daily = rule %q series %q, want FREQ=DAILY and a series", got.RepeatRule, got.SeriesID)
	}
	if !h.tt.HasExactText("重复：每天") {
		t.Errorf("daily description missing; texts %q", h.tt.Texts())
	}
	seriesID := h.stored(task.ID).SeriesID

	// Modify to every 3 days.
	if err := h.tt.Click("重复规则"); err != nil {
		t.Fatalf("reopen repeat rule select: %v", err)
	}
	if err := h.tt.Click("每隔 N 天"); err != nil {
		t.Fatalf("choose every n days: %v", err)
	}
	if !h.tt.Focused("每隔几天") {
		if err := h.tt.Click("每隔几天"); err != nil {
			t.Fatalf("focus every-n-days field: %v", err)
		}
	}
	h.tt.Type("3")
	h.tt.Key(0, mui.KeyEnter)
	if got := h.stored(task.ID); got.RepeatRule != "FREQ=DAILY;INTERVAL=3" {
		t.Fatalf("task after every 3 days = rule %q, want FREQ=DAILY;INTERVAL=3", got.RepeatRule)
	}
	if !h.tt.HasExactText("重复：每隔 3 天") {
		t.Errorf("every-n-days description missing; texts %q", h.tt.Texts())
	}
	if got := h.stored(task.ID).SeriesID; got != seriesID {
		t.Errorf("series id after modifying rule = %q, want unchanged %q", got, seriesID)
	}

	// Modify to weekly on Monday, Wednesday and Friday.
	if err := h.tt.Click("重复规则"); err != nil {
		t.Fatalf("reopen repeat rule select for weekly: %v", err)
	}
	if err := h.tt.Click("每周几"); err != nil {
		t.Fatalf("choose weekly: %v", err)
	}
	for _, day := range []string{"周一", "周三", "周五"} {
		if err := h.tt.Click(day); err != nil {
			t.Fatalf("check %s: %v", day, err)
		}
	}
	if got := h.stored(task.ID); got.RepeatRule != "FREQ=WEEKLY;BYDAY=MO,WE,FR" {
		t.Fatalf("task after weekly = rule %q, want FREQ=WEEKLY;BYDAY=MO,WE,FR", got.RepeatRule)
	}
	if !h.tt.HasExactText("重复：每周一、三、五") {
		t.Errorf("weekly description missing; texts %q", h.tt.Texts())
	}

	// Modify to monthly on the 15th.
	if err := h.tt.Click("重复规则"); err != nil {
		t.Fatalf("reopen repeat rule select for monthly: %v", err)
	}
	if err := h.tt.Click("每月几号"); err != nil {
		t.Fatalf("choose monthly: %v", err)
	}
	if err := h.tt.Click("每月第几天"); err != nil {
		t.Fatalf("focus monthly day field: %v", err)
	}
	h.tt.Type("15")
	h.tt.Key(0, mui.KeyEnter)
	if got := h.stored(task.ID); got.RepeatRule != "FREQ=MONTHLY;BYMONTHDAY=15" {
		t.Fatalf("task after monthly = rule %q, want FREQ=MONTHLY;BYMONTHDAY=15", got.RepeatRule)
	}
	if !h.tt.HasExactText("重复：每月 15 号") {
		t.Errorf("monthly description missing; texts %q", h.tt.Texts())
	}

	// Cancel the Repeat Rule.
	if err := h.tt.Click("重复规则"); err != nil {
		t.Fatalf("reopen repeat rule select to cancel: %v", err)
	}
	if err := h.tt.Click("不重复"); err != nil {
		t.Fatalf("choose no repeat: %v", err)
	}
	if got := h.stored(task.ID); got.RepeatRule != "" || got.SeriesID != "" {
		t.Fatalf("task after cancelling = rule %q series %q, want both empty", got.RepeatRule, got.SeriesID)
	}
	if h.tt.HasText("重复：") {
		t.Errorf("cancelled rule, yet a description line shows: texts %q", h.tt.Texts())
	}

	// A weekly rule set again survives reopening the app and shows its
	// description and checked weekdays.
	if err := h.tt.Click("重复规则"); err != nil {
		t.Fatalf("reopen repeat rule select to set weekly again: %v", err)
	}
	if err := h.tt.Click("每周几"); err != nil {
		t.Fatalf("choose weekly again: %v", err)
	}
	for _, day := range []string{"周一", "周三", "周五"} {
		if err := h.tt.Click(day); err != nil {
			t.Fatalf("check %s again: %v", day, err)
		}
	}
	if got := h.stored(task.ID); got.RepeatRule != "FREQ=WEEKLY;BYDAY=MO,WE,FR" {
		t.Fatalf("rule before restart = %q, want FREQ=WEEKLY;BYDAY=MO,WE,FR", got.RepeatRule)
	}
	h.noUntracked()

	h.restart()
	if err := h.tt.Click("写周报"); err != nil {
		t.Fatalf("select task after restart: %v", err)
	}
	if !h.tt.HasExactText("重复：每周一、三、五") {
		t.Errorf("weekly description missing after restart; texts %q", h.tt.Texts())
	}
	for _, day := range []string{"周一", "周三", "周五"} {
		if !h.tt.Checked(day) {
			t.Errorf("%s checkbox is not checked after restart", day)
		}
	}
	if h.tt.Checked("周二") {
		t.Error("周二 checkbox is checked after restart, want unchecked")
	}
	h.noUntracked()
}

func TestCompletingRecurringTaskInProjectViewShowsNextInstance(t *testing.T) {
	h := newHarness(t)
	project := h.createProject("日常")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	task := h.createTaskIn(parent, "每天拉伸")
	h.setDates(task.ID, "2026-12-29", "")
	h.setRepeatRule(task.ID, "FREQ=DAILY")
	h.restart()

	if err := h.tt.Click("日常"); err != nil {
		t.Fatalf("open project: %v", err)
	}
	if err := h.tt.Click("每天拉伸"); err != nil {
		t.Fatalf("select task: %v", err)
	}
	if !h.tt.HasExactText("重复：每天") {
		t.Fatalf("details panel missing the daily description; texts %q", h.tt.Texts())
	}

	h.tt.Key(0, mui.KeySpace)

	completed := h.stored(task.ID)
	if completed.CompletedAt == nil {
		t.Fatal("task was not completed by Space")
	}
	tasks := h.projectTasks(project.ID)
	if len(tasks) != 2 {
		t.Fatalf("project has %d tasks after completing, want the completed instance and the next one", len(tasks))
	}
	var next core.Task
	for _, candidate := range tasks {
		if candidate.ID != task.ID {
			next = candidate
		}
	}
	if next.CompletedAt != nil {
		t.Errorf("next instance is completed: %+v", next)
	}
	if next.PlannedDate != "2026-12-30" {
		t.Errorf("next planned_date = %q, want 2026-12-30", next.PlannedDate)
	}
	if next.RepeatRule != "FREQ=DAILY" {
		t.Errorf("next repeat_rule = %q, want FREQ=DAILY", next.RepeatRule)
	}
	if next.SeriesID != completed.SeriesID {
		t.Errorf("next series_id = %q, want shared %q", next.SeriesID, completed.SeriesID)
	}
	// The next instance is visible in the project view with its own date
	// chip, beside the completed instance's.
	if !h.tt.HasExactText("计划 12-30") {
		t.Errorf("next instance is not shown in the project list; texts %q", h.tt.Texts())
	}
	if !h.tt.HasExactText("计划 12-29") {
		t.Errorf("completed instance date is no longer shown; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestCompletingRecurringTaskInTodayShowsNextAndRescheduleOnlyTouchesIt(t *testing.T) {
	h := newHarness(t)
	task, err := h.svc.CreateTask(context.Background(), core.NewTask{Title: "写日记"})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	h.setDates(task.ID, "2026-12-28", "")
	h.setRepeatRule(task.ID, "FREQ=DAILY")
	h.restart()

	h.tt.Key(mui.Cmd, mui.Key2)
	if !h.tt.HasExactText("写日记") {
		t.Fatalf("task missing from Today; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("写日记"); err != nil {
		t.Fatalf("select task: %v", err)
	}
	h.tt.Key(0, mui.KeySpace)

	today := h.today()
	if len(today) != 1 {
		t.Fatalf("Today has %d tasks after completing yesterday's instance, want only the next one", len(today))
	}
	next := today[0]
	if next.ID == task.ID {
		t.Fatal("next instance reused the completed id")
	}
	if next.PlannedDate != "2026-12-29" {
		t.Errorf("next planned_date = %q, want today 2026-12-29", next.PlannedDate)
	}
	if !h.tt.HasExactText("写日记") || !h.tt.HasExactText("计划 12-29") {
		t.Fatalf("next instance is not shown in Today; texts %q", h.tt.Texts())
	}
	completed := h.stored(task.ID)
	if completed.CompletedAt == nil {
		t.Fatal("first instance was not completed")
	}
	if completed.RepeatRule != "FREQ=DAILY" || completed.SeriesID != next.SeriesID {
		t.Errorf("completed instance rule/series = %q / %q, want FREQ=DAILY and %q", completed.RepeatRule, completed.SeriesID, next.SeriesID)
	}

	// Hide the completed instance so the click picks the next one; 显示已完成
	// off leaves Today with the next instance alone.
	h.chooseMore("显示已完成")
	if h.tt.HasText("写日记") && h.tt.HasText("计划 12-28") {
		t.Errorf("completed instance still shown after hiding completed; texts %q", h.tt.Texts())
	}
	// Reschedule only this instance; the rule and the completed instance stay.
	if err := h.tt.Click("写日记"); err != nil {
		t.Fatalf("select next instance: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyRight)
	rescheduled := h.stored(next.ID)
	if rescheduled.PlannedDate != "2026-12-30" {
		t.Fatalf("rescheduled planned_date = %q, want 2026-12-30", rescheduled.PlannedDate)
	}
	if rescheduled.RepeatRule != "FREQ=DAILY" || rescheduled.SeriesID != next.SeriesID {
		t.Errorf("reschedule changed rule/series to %q / %q", rescheduled.RepeatRule, rescheduled.SeriesID)
	}
	if got := h.stored(task.ID); !got.Equal(completed) {
		t.Errorf("rescheduling the next instance changed the completed one: %+v", got)
	}
	if got := h.today(); len(got) != 0 {
		t.Errorf("Today still has %v after moving the instance to tomorrow", titles(got))
	}
	if !h.tt.HasText("今天没有要做的任务") {
		t.Errorf("Today empty state missing after rescheduling; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestRecurringRuleSetThroughCoreSurvivesRestartInDetails(t *testing.T) {
	h := newHarness(t)
	task := h.addTask("吃药")
	rule := "FREQ=MONTHLY;BYMONTHDAY=31"
	h.setRepeatRule(task.ID, rule)
	h.restart()

	if err := h.tt.Click("吃药"); err != nil {
		t.Fatalf("select task after restart: %v", err)
	}
	if !h.tt.HasExactText("重复：每月 31 号") {
		t.Errorf("monthly description missing after restart; texts %q", h.tt.Texts())
	}
	if got := h.stored(task.ID).RepeatRule; got != rule {
		t.Errorf("stored repeat_rule after restart = %q, want %q", got, rule)
	}
	h.noUntracked()
}
