package core_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"todo/core"
	"todo/store"
)

func TestUpdateTaskSetsAndClearsDatesIndependently(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("买牛奶")

	planned := "2026-12-30"
	got, err := f.svc.UpdateTask(t.Context(), task.ID, core.TaskPatch{PlannedDate: &planned})
	if err != nil {
		t.Fatalf("set planned date: %v", err)
	}
	if got.PlannedDate != planned {
		t.Errorf("planned_date = %q, want %q", got.PlannedDate, planned)
	}
	if got.Deadline != "" {
		t.Errorf("deadline = %q, want empty", got.Deadline)
	}
	if inbox := mustInbox(t, f); len(inbox) != 0 {
		t.Errorf("inbox has %d tasks after setting planned date, want 0", len(inbox))
	}

	deadline := "2026-12-31"
	got, err = f.svc.UpdateTask(t.Context(), task.ID, core.TaskPatch{Deadline: &deadline})
	if err != nil {
		t.Fatalf("set deadline: %v", err)
	}
	if got.PlannedDate != planned {
		t.Errorf("planned_date after deadline patch = %q, want %q", got.PlannedDate, planned)
	}
	if got.Deadline != deadline {
		t.Errorf("deadline = %q, want %q", got.Deadline, deadline)
	}

	clear := ""
	got, err = f.svc.UpdateTask(t.Context(), task.ID, core.TaskPatch{PlannedDate: &clear})
	if err != nil {
		t.Fatalf("clear planned date: %v", err)
	}
	if got.PlannedDate != "" {
		t.Errorf("planned_date after clear = %q, want empty", got.PlannedDate)
	}
	if got.Deadline != deadline {
		t.Errorf("deadline after clearing planned date = %q, want %q", got.Deadline, deadline)
	}
	if inbox := mustInbox(t, f); len(inbox) != 1 {
		t.Errorf("inbox has %d tasks after clearing planned date, want 1", len(inbox))
	}

	got, err = f.svc.UpdateTask(t.Context(), task.ID, core.TaskPatch{Deadline: &clear})
	if err != nil {
		t.Fatalf("clear deadline: %v", err)
	}
	if got.Deadline != "" {
		t.Errorf("deadline after clear = %q, want empty", got.Deadline)
	}

	deadlineOnly := f.createTask("写周报")
	deadlineDate := "2026-12-29"
	got, err = f.svc.UpdateTask(t.Context(), deadlineOnly.ID, core.TaskPatch{Deadline: &deadlineDate})
	if err != nil {
		t.Fatalf("set deadline only: %v", err)
	}
	if got.PlannedDate != "" || got.Deadline != deadlineDate {
		t.Errorf("deadline-only task = planned %q deadline %q, want empty and %q", got.PlannedDate, got.Deadline, deadlineDate)
	}
	if got := taskIDs(mustInbox(t, f)); len(got) != 2 {
		t.Errorf("inbox ids = %v, want both dateless tasks", got)
	}

	for _, bad := range []string{"2026-02-30", "2026-1-2", "yesterday", "2026/12/30"} {
		if _, err := f.svc.UpdateTask(t.Context(), task.ID, core.TaskPatch{PlannedDate: &bad}); !errors.Is(err, core.ErrInvalidDate) {
			t.Errorf("planned date %q: err = %v, want ErrInvalidDate", bad, err)
		}
		if _, err := f.svc.UpdateTask(t.Context(), task.ID, core.TaskPatch{Deadline: &bad}); !errors.Is(err, core.ErrInvalidDate) {
			t.Errorf("deadline %q: err = %v, want ErrInvalidDate", bad, err)
		}
	}
}

func TestTodayMembershipOverdueOrderAndFlags(t *testing.T) {
	f := newFixture(t)

	future := f.createTask("未来")
	today := f.createTask("今天")
	yesterday := f.createTask("昨天")
	dayBefore := f.createTask("前天")
	deadlineOverdueToday := f.createTask("今天但截止日已过")
	completedOverdue := f.createTask("已完成但计划日已过")
	completedToday := f.createTask("今天已完成")

	f.setTask(future.ID, core.TaskPatch{PlannedDate: datePtr("2026-12-30")})
	f.setTask(today.ID, core.TaskPatch{PlannedDate: datePtr("2026-12-29")})
	f.setTask(yesterday.ID, core.TaskPatch{PlannedDate: datePtr("2026-12-28")})
	f.setTask(dayBefore.ID, core.TaskPatch{PlannedDate: datePtr("2026-12-27")})
	f.setTask(deadlineOverdueToday.ID, core.TaskPatch{
		PlannedDate: datePtr("2026-12-29"),
		Deadline:    datePtr("2026-12-28"),
	})
	f.setTask(completedOverdue.ID, core.TaskPatch{PlannedDate: datePtr("2026-12-28")})
	f.setTask(completedToday.ID, core.TaskPatch{PlannedDate: datePtr("2026-12-29")})
	if _, err := f.svc.CompleteTask(t.Context(), completedOverdue.ID); err != nil {
		t.Fatalf("complete overdue task: %v", err)
	}
	if _, err := f.svc.CompleteTask(t.Context(), completedToday.ID); err != nil {
		t.Fatalf("complete today task: %v", err)
	}

	got, err := f.svc.Today(t.Context())
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	want := []string{yesterday.ID, dayBefore.ID, deadlineOverdueToday.ID, today.ID}
	if ids := taskIDs(got); !slices.Equal(ids, want) {
		t.Errorf("today ids = %v, want overdue first then today in Order %v", ids, want)
	}

	all := []core.Task{}
	for _, id := range []string{future.ID, today.ID, yesterday.ID, dayBefore.ID, deadlineOverdueToday.ID, completedOverdue.ID, completedToday.ID} {
		task, err := f.store.GetTask(t.Context(), id)
		if err != nil {
			t.Fatalf("get task %s: %v", id, err)
		}
		all = append(all, task)
	}
	flags := map[string][3]bool{}
	for _, task := range all {
		flags[task.Title] = [3]bool{
			f.svc.TaskOverdue(task),
			f.svc.TaskPlannedOverdue(task),
			f.svc.TaskDeadlineOverdue(task),
		}
	}
	if got := flags["昨天"]; got != [3]bool{true, true, false} {
		t.Errorf("昨天 flags = %v, want overdue and planned overdue", got)
	}
	if got := flags["今天但截止日已过"]; got != [3]bool{true, false, true} {
		t.Errorf("deadline-overdue today flags = %v, want overdue and deadline overdue", got)
	}
	for _, title := range []string{"未来", "今天", "今天已完成", "已完成但计划日已过"} {
		if got := flags[title]; got != [3]bool{false, false, false} {
			t.Errorf("%q flags = %v, want none", title, got)
		}
	}
}

func TestRescheduleShiftsPlannedDateWithoutChangingRolloverCount(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("写周报")
	deadline := "2027-01-10"
	f.setTask(task.ID, core.TaskPatch{Deadline: &deadline})

	shifted, err := f.svc.Reschedule(t.Context(), task.ID, 1)
	if err != nil {
		t.Fatalf("reschedule +1 from no planned date: %v", err)
	}
	if shifted.PlannedDate != "2026-12-30" {
		t.Errorf("planned_date = %q, want 2026-12-30 (today + 1)", shifted.PlannedDate)
	}
	if shifted.RolloverCount != 0 {
		t.Errorf("rollover_count = %d, want 0", shifted.RolloverCount)
	}
	if shifted.Deadline != deadline {
		t.Errorf("deadline = %q, want unchanged %q", shifted.Deadline, deadline)
	}
	if !shifted.UpdatedAt.Equal(f.now) {
		t.Errorf("updated_at = %v, want %v", shifted.UpdatedAt, f.now)
	}
	if shifted.UpdatedByDeviceID != f.store.DeviceID() {
		t.Errorf("updated_by_device_id = %q, want %q", shifted.UpdatedByDeviceID, f.store.DeviceID())
	}

	f.advance(time.Hour)
	shifted, err = f.svc.Reschedule(t.Context(), task.ID, -1)
	if err != nil {
		t.Fatalf("reschedule -1: %v", err)
	}
	if shifted.PlannedDate != "2026-12-29" || shifted.RolloverCount != 0 {
		t.Errorf("after -1 = planned %q rollover %d, want 2026-12-29 and 0", shifted.PlannedDate, shifted.RolloverCount)
	}

	f.setTask(task.ID, core.TaskPatch{PlannedDate: datePtr("2026-12-31")})
	shifted, err = f.svc.Reschedule(t.Context(), task.ID, 1)
	if err != nil {
		t.Fatalf("reschedule across year: %v", err)
	}
	if shifted.PlannedDate != "2027-01-01" || shifted.RolloverCount != 0 {
		t.Errorf("across year = planned %q rollover %d, want 2027-01-01 and 0", shifted.PlannedDate, shifted.RolloverCount)
	}

	dateless := f.createTask("没有日期")
	shifted, err = f.svc.Reschedule(t.Context(), dateless.ID, -1)
	if err != nil {
		t.Fatalf("reschedule -1 from no planned date: %v", err)
	}
	if shifted.PlannedDate != "2026-12-28" {
		t.Errorf("dateless task planned_date = %q, want 2026-12-28 (today - 1)", shifted.PlannedDate)
	}
	if shifted.RolloverCount != 0 {
		t.Errorf("dateless task rollover_count = %d, want 0", shifted.RolloverCount)
	}
}

func TestRescheduleOverdueToTodayKeepsRolloverCount(t *testing.T) {
	f := newFixture(t)
	overdue := f.createTask("昨天")
	overdueTwo := f.createTask("前天")
	today := f.createTask("今天")
	future := f.createTask("明天")
	futureDeadlineOverdue := f.createTask("明天但截止日已过")
	deadlineOverdueToday := f.createTask("今天截止日已过")
	dateless := f.createTask("没有计划日")
	completedOverdue := f.createTask("已完成逾期")

	f.setTask(overdue.ID, core.TaskPatch{PlannedDate: datePtr("2026-12-28")})
	f.setTask(overdueTwo.ID, core.TaskPatch{PlannedDate: datePtr("2026-12-27")})
	f.setTask(today.ID, core.TaskPatch{PlannedDate: datePtr("2026-12-29")})
	f.setTask(future.ID, core.TaskPatch{PlannedDate: datePtr("2026-12-30")})
	f.setTask(futureDeadlineOverdue.ID, core.TaskPatch{
		PlannedDate: datePtr("2026-12-30"),
		Deadline:    datePtr("2026-12-28"),
	})
	f.setTask(deadlineOverdueToday.ID, core.TaskPatch{
		PlannedDate: datePtr("2026-12-29"),
		Deadline:    datePtr("2026-12-28"),
	})
	f.setTask(dateless.ID, core.TaskPatch{Deadline: datePtr("2026-12-28")})
	f.setTask(completedOverdue.ID, core.TaskPatch{PlannedDate: datePtr("2026-12-28")})
	if _, err := f.svc.CompleteTask(t.Context(), completedOverdue.ID); err != nil {
		t.Fatalf("complete overdue task: %v", err)
	}

	task, err := f.store.GetTask(t.Context(), overdue.ID)
	if err != nil {
		t.Fatalf("get overdue task: %v", err)
	}
	task.RolloverCount = 3
	if err := f.store.UpdateTask(t.Context(), task, core.OpUpdate); err != nil {
		t.Fatalf("seed rollover count: %v", err)
	}

	updated, err := f.svc.RescheduleOverdueToToday(t.Context())
	if err != nil {
		t.Fatalf("reschedule overdue to today: %v", err)
	}
	wantUpdated := map[string]bool{
		overdue.ID:               true,
		overdueTwo.ID:            true,
		futureDeadlineOverdue.ID: true,
		dateless.ID:              true,
	}
	if len(updated) != len(wantUpdated) {
		t.Fatalf("updated %d tasks, want %d", len(updated), len(wantUpdated))
	}
	for _, task := range updated {
		if !wantUpdated[task.ID] {
			t.Errorf("unexpected task %q updated", task.Title)
		}
		if task.PlannedDate != "2026-12-29" {
			t.Errorf("%q planned_date after reschedule = %q, want 2026-12-29", task.Title, task.PlannedDate)
		}
		if task.UpdatedByDeviceID != f.store.DeviceID() {
			t.Errorf("%q updated_by_device_id = %q, want %q", task.Title, task.UpdatedByDeviceID, f.store.DeviceID())
		}
	}
	if task, err := f.store.GetTask(t.Context(), overdue.ID); err != nil {
		t.Fatalf("reload overdue task: %v", err)
	} else if task.RolloverCount != 3 {
		t.Errorf("rollover_count = %d, want unchanged 3", task.RolloverCount)
	}
	if task, err := f.store.GetTask(t.Context(), overdueTwo.ID); err != nil {
		t.Fatalf("reload second overdue task: %v", err)
	} else if task.RolloverCount != 0 {
		t.Errorf("second rollover_count = %d, want unchanged 0", task.RolloverCount)
	}
	if task, err := f.store.GetTask(t.Context(), dateless.ID); err != nil {
		t.Fatalf("reload dateless task: %v", err)
	} else if task.PlannedDate != "2026-12-29" || task.Deadline != "2026-12-28" {
		t.Errorf("dateless overdue task = planned %q deadline %q, want 2026-12-29 and 2026-12-28", task.PlannedDate, task.Deadline)
	}
	if task, err := f.store.GetTask(t.Context(), futureDeadlineOverdue.ID); err != nil {
		t.Fatalf("reload future deadline-overdue task: %v", err)
	} else if task.PlannedDate != "2026-12-29" || task.Deadline != "2026-12-28" {
		t.Errorf("future deadline-overdue task = planned %q deadline %q, want 2026-12-29 and 2026-12-28", task.PlannedDate, task.Deadline)
	}

	todayTasks, err := f.svc.Today(t.Context())
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	got := taskIDs(todayTasks)
	for _, want := range []string{overdue.ID, overdueTwo.ID, today.ID, futureDeadlineOverdue.ID, deadlineOverdueToday.ID, dateless.ID} {
		if !slices.Contains(got, want) {
			t.Errorf("today ids = %v, missing %s", got, want)
		}
	}
	for _, unwanted := range []string{future.ID, completedOverdue.ID} {
		if slices.Contains(got, unwanted) {
			t.Errorf("today ids = %v, unexpectedly contains %s", got, unwanted)
		}
	}
	if inbox := mustInbox(t, f); len(inbox) != 0 {
		t.Errorf("inbox has %d tasks after moving overdue dateless task, want 0", len(inbox))
	}
}

func TestDateChangesSurviveReopen(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("持久化日期")
	f.setTask(task.ID, core.TaskPatch{
		PlannedDate: datePtr("2026-12-29"),
		Deadline:    datePtr("2027-01-05"),
	})
	if err := f.store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	reopened, err := store.Open(f.dbPath)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	svc, err := core.New(core.Deps{
		Store: reopened,
		Now:   func() time.Time { return f.now },
	})
	if err != nil {
		t.Fatalf("new core service: %v", err)
	}
	today, err := svc.Today(t.Context())
	if err != nil {
		t.Fatalf("today after reopen: %v", err)
	}
	if len(today) != 1 {
		t.Fatalf("today has %d tasks after reopen, want 1", len(today))
	}
	if today[0].PlannedDate != "2026-12-29" || today[0].Deadline != "2027-01-05" {
		t.Errorf("dates after reopen = planned %q deadline %q", today[0].PlannedDate, today[0].Deadline)
	}
}

func (f *fixture) setTask(id string, patch core.TaskPatch) core.Task {
	f.t.Helper()
	task, err := f.svc.UpdateTask(f.t.Context(), id, patch)
	if err != nil {
		f.t.Fatalf("update task %s: %v", id, err)
	}
	return task
}

func datePtr(s string) *string { return &s }
