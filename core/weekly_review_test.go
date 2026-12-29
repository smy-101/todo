package core_test

import (
	"slices"
	"testing"
	"time"

	"todo/core"
)

func sectionIDsOf(t *testing.T, sections []core.TaskSection) [][]string {
	t.Helper()
	out := make([][]string, len(sections))
	for i, section := range sections {
		out[i] = taskIDs(section.Tasks)
	}
	return out
}

func findSection(t *testing.T, sections []core.TaskSection, start string) core.TaskSection {
	t.Helper()
	for _, section := range sections {
		if section.Start == start {
			return section
		}
	}
	t.Fatalf("section %s not found; sections %+v", start, sections)
	return core.TaskSection{}
}

func TestWeeklyReviewCompletedMembershipUsesWeekStartAndCrossesYear(t *testing.T) {
	f := newFixture(t)

	// Complete one Task on the Sunday before this Monday-started week.
	f.now = time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	prevSunday := f.createTask("上周日完成")
	f.complete(prevSunday.ID)

	// Monday 2026-12-28 starts the week that contains today, Tuesday
	// 2026-12-29, and runs through Sunday 2027-01-03.
	f.now = time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	monday := f.createTask("周一完成")
	f.complete(monday.ID)

	f.now = time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	tuesdayMorning := f.createTask("周二上午完成")
	f.complete(tuesdayMorning.ID)
	deleted := f.createTask("已删除的完成")
	f.complete(deleted.ID)
	if _, err := f.svc.DeleteTask(t.Context(), deleted.ID); err != nil {
		t.Fatalf("delete completed task: %v", err)
	}
	unfinished := f.createDated("未完成任务", "2026-12-28", "")

	f.now = time.Date(2026, 12, 29, 11, 0, 0, 0, time.UTC)
	tuesdayAfternoon := f.createTask("周二下午完成")
	f.complete(tuesdayAfternoon.ID)

	f.now = time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	review, err := f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review: %v", err)
	}
	if len(review.Completed) != 2 {
		t.Fatalf("completed sections = %+v, want Monday and Tuesday", review.Completed)
	}
	assertSection(t, review.Completed[0], "2026-12-28", "2026-12-28", false, []string{monday.ID})
	assertSection(t, review.Completed[1], "2026-12-29", "2026-12-29", false,
		[]string{tuesdayMorning.ID, tuesdayAfternoon.ID})
	for _, section := range review.Completed {
		for _, task := range section.Tasks {
			if task.ID == prevSunday.ID || task.ID == deleted.ID || task.ID == unfinished.ID {
				t.Errorf("task %q (%s) leaked into completed this week", task.Title, task.ID)
			}
		}
	}

	// Completing on Sunday 2027-01-03 stays in the same week, across the year.
	f.now = time.Date(2027, 1, 3, 10, 0, 0, 0, time.UTC)
	nextSunday := f.createTask("下周日完成")
	f.complete(nextSunday.ID)
	f.now = time.Date(2027, 1, 3, 12, 0, 0, 0, time.UTC)
	review, err = f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review on Sunday: %v", err)
	}
	if got, want := len(review.Completed), 3; got != want {
		t.Fatalf("completed sections across the year = %d, want %d (%+v)", got, want, review.Completed)
	}
	assertSection(t, review.Completed[2], "2027-01-03", "2027-01-03", false, []string{nextSunday.ID})

	// On Monday 2027-01-04 the week has moved on; only that day's completion
	// remains.
	f.now = time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC)
	nextMonday := f.createTask("下周一完成")
	f.complete(nextMonday.ID)
	f.now = time.Date(2027, 1, 4, 12, 0, 0, 0, time.UTC)
	review, err = f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review next week: %v", err)
	}
	if len(review.Completed) != 1 {
		t.Fatalf("completed sections next week = %+v, want only Monday", review.Completed)
	}
	assertSection(t, review.Completed[0], "2027-01-04", "2027-01-04", false, []string{nextMonday.ID})
	for _, section := range review.Completed {
		for _, task := range section.Tasks {
			switch task.ID {
			case prevSunday.ID, monday.ID, tuesdayMorning.ID, tuesdayAfternoon.ID, nextSunday.ID:
				t.Errorf("last week's completed task %q leaked into the new week", task.Title)
			}
		}
	}
}

func TestWeeklyReviewCompletedMembershipFollowsSundayAndSaturdayWeekStart(t *testing.T) {
	f := newFixture(t)
	f.now = time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC) // Sunday
	sunday := f.createTask("周日完成")
	f.complete(sunday.ID)

	f.now = time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC) // Monday
	monday := f.createTask("周一完成")
	f.complete(monday.ID)

	f.now = time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC) // Saturday
	saturday := f.createTask("周六完成")
	f.complete(saturday.ID)
	f.now = time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)

	// Monday start: Mon 2026-12-28 .. Sun 2027-01-03.
	review, err := f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review (monday): %v", err)
	}
	if got, want := len(review.Completed), 2; got != want {
		t.Fatalf("monday-start completed sections = %d, want %d (%+v)", got, want, review.Completed)
	}
	assertSection(t, review.Completed[0], "2026-12-28", "2026-12-28", false, []string{monday.ID})
	assertSection(t, review.Completed[1], "2027-01-02", "2027-01-02", false, []string{saturday.ID})

	// Sunday start: Sun 2026-12-27 .. Sat 2027-01-02.
	if _, err := f.svc.SetWeekStart(t.Context(), core.WeekStartSunday); err != nil {
		t.Fatalf("set week start sunday: %v", err)
	}
	review, err = f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review (sunday): %v", err)
	}
	if got, want := len(review.Completed), 3; got != want {
		t.Fatalf("sunday-start completed sections = %d, want %d (%+v)", got, want, review.Completed)
	}
	assertSection(t, review.Completed[0], "2026-12-27", "2026-12-27", false, []string{sunday.ID})
	assertSection(t, review.Completed[1], "2026-12-28", "2026-12-28", false, []string{monday.ID})
	assertSection(t, review.Completed[2], "2027-01-02", "2027-01-02", false, []string{saturday.ID})

	// Saturday start: today is Saturday 2027-01-02, so the current week runs
	// Sat 2027-01-02 .. Fri 2027-01-08 and only Saturday's completion is in it.
	if _, err := f.svc.SetWeekStart(t.Context(), core.WeekStartSaturday); err != nil {
		t.Fatalf("set week start saturday: %v", err)
	}
	review, err = f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review (saturday): %v", err)
	}
	if got, want := len(review.Completed), 1; got != want {
		t.Fatalf("saturday-start completed sections = %d, want %d (%+v)", got, want, review.Completed)
	}
	assertSection(t, review.Completed[0], "2027-01-02", "2027-01-02", false, []string{saturday.ID})
	for _, section := range review.Completed {
		for _, id := range []string{sunday.ID, monday.ID} {
			if slices.Contains(sectionIDs(section), id) {
				t.Errorf("previous Saturday-started week completion leaked into the new week")
			}
		}
	}
}

func TestWeeklyReviewOverdueListsAllOverdueUnfinishedTasks(t *testing.T) {
	f := newFixture(t) // Tuesday 2026-12-29

	inWeek := f.createDated("本周逾期", "2026-12-28", "")
	lastWeek := f.createDated("上周逾期", "2026-12-20", "")
	lastMonth := f.createDated("上月逾期", "2026-11-30", "")
	datelessDeadline := f.createDated("无计划截止逾期", "", "2026-12-28")
	futureDeadline := f.createDated("未来计划截止逾期", "2027-01-10", "2026-12-28")
	today := f.createDated("今天任务", "2026-12-29", "")
	future := f.createDated("未来任务", "2027-01-04", "")
	dateless := f.createTask("无日期任务")
	completed := f.createDated("已完成逾期", "2026-12-20", "")
	f.complete(completed.ID)
	deleted := f.createDated("已删除逾期", "2026-12-20", "")
	if _, err := f.svc.DeleteTask(t.Context(), deleted.ID); err != nil {
		t.Fatalf("delete overdue task: %v", err)
	}

	review, err := f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review: %v", err)
	}
	want := []string{inWeek.ID, lastWeek.ID, lastMonth.ID, datelessDeadline.ID, futureDeadline.ID}
	if ids := taskIDs(review.Overdue); !slices.Equal(ids, want) {
		t.Fatalf("overdue ids = %v, want %v (titles %v)", ids, want, titlesOf(review.Overdue))
	}
	for _, task := range []core.Task{today, future, dateless, completed, deleted} {
		if slices.Contains(taskIDs(review.Overdue), task.ID) {
			t.Errorf("task %q should not be in Overdue", task.Title)
		}
	}
}

func TestWeeklyReviewRolloverAllAndSingleMoveToNextMonday(t *testing.T) {
	f := newFixture(t) // Tuesday 2026-12-29, next Monday is 2027-01-04

	weekOverdue := f.createDated("本周逾期", "2026-12-28", "")
	lastWeekOverdue := f.createDated("上周逾期", "2026-12-20", "")
	deadlineOverdue := f.createDated("截止逾期", "2027-01-10", "2026-12-28")
	today := f.createDated("今天任务", "2026-12-29", "")
	future := f.createDated("未来任务", "2026-12-30", "")
	completed := f.createDated("已完成逾期", "2026-12-20", "")
	f.complete(completed.ID)

	// Per-row Rollover moves one Task to next Monday, counts it, and moves it
	// from Overdue into next week's Monday section.
	moved, err := f.svc.Rollover(t.Context(), weekOverdue.ID, core.RolloverWeek)
	if err != nil {
		t.Fatalf("rollover week task: %v", err)
	}
	if moved.PlannedDate != "2027-01-04" || moved.RolloverCount != 1 {
		t.Fatalf("rolled task = planned %q count %d, want 2027-01-04 and 1", moved.PlannedDate, moved.RolloverCount)
	}
	review, err := f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review after single rollover: %v", err)
	}
	if slices.Contains(taskIDs(review.Overdue), weekOverdue.ID) {
		t.Errorf("rolled task still in Overdue: %v", titlesOf(review.Overdue))
	}
	assertSection(t, findSection(t, review.NextWeek, "2027-01-04"), "2027-01-04", "2027-01-04", false, []string{weekOverdue.ID})

	// Rollover all moves every remaining Overdue Task, whatever its Planned
	// Date, to next Monday and counts each one once.
	rolled, err := f.svc.RolloverAllOverdue(t.Context())
	if err != nil {
		t.Fatalf("rollover all overdue: %v", err)
	}
	wantRolled := []string{lastWeekOverdue.ID, deadlineOverdue.ID}
	if ids := taskIDs(rolled); !slices.Equal(ids, wantRolled) {
		t.Fatalf("rolled all ids = %v, want %v", ids, wantRolled)
	}
	for _, task := range rolled {
		if task.PlannedDate != "2027-01-04" || task.RolloverCount != 1 {
			t.Errorf("%q after rollover all = planned %q count %d, want 2027-01-04 and 1",
				task.Title, task.PlannedDate, task.RolloverCount)
		}
		if !task.UpdatedAt.Equal(f.now) || task.UpdatedByDeviceID != f.store.DeviceID() {
			t.Errorf("%q audit columns not bumped: updated_at %v updated_by %q", task.Title, task.UpdatedAt, task.UpdatedByDeviceID)
		}
		stored := f.storedTask(task.ID)
		if stored.PlannedDate != "2027-01-04" || stored.RolloverCount != 1 {
			t.Errorf("%q stored = planned %q count %d, want 2027-01-04 and 1", task.Title, stored.PlannedDate, stored.RolloverCount)
		}
	}
	if stored := f.storedTask(deadlineOverdue.ID); stored.Deadline != "2026-12-28" {
		t.Errorf("rolled task deadline = %q, want unchanged 2026-12-28", stored.Deadline)
	}
	if stored := f.storedTask(weekOverdue.ID); stored.PlannedDate != "2027-01-04" || stored.RolloverCount != 1 {
		t.Errorf("already rolled task changed = planned %q count %d, want unchanged 2027-01-04 and 1", stored.PlannedDate, stored.RolloverCount)
	}
	for _, untouched := range []core.Task{today, future, completed} {
		stored := f.storedTask(untouched.ID)
		if stored.PlannedDate != untouched.PlannedDate || stored.RolloverCount != 0 {
			t.Errorf("%q changed by rollover all = planned %q count %d, want unchanged %q and 0",
				untouched.Title, stored.PlannedDate, stored.RolloverCount, untouched.PlannedDate)
		}
	}

	review, err = f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review after rollover all: %v", err)
	}
	// The rolled Tasks all appear on next Monday.
	assertSection(t, findSection(t, review.NextWeek, "2027-01-04"), "2027-01-04", "2027-01-04", false,
		[]string{weekOverdue.ID, lastWeekOverdue.ID, deadlineOverdue.ID})
	// Planned-overdue Tasks are no longer Overdue. The Task whose Deadline was
	// already past stays Overdue by that Deadline, since Rollover only moves
	// its Planned Date.
	for _, id := range []string{weekOverdue.ID, lastWeekOverdue.ID, today.ID, future.ID, completed.ID} {
		if slices.Contains(taskIDs(review.Overdue), id) {
			t.Errorf("task %s should not be in Overdue after rollover", id)
		}
	}
	if !slices.Contains(taskIDs(review.Overdue), deadlineOverdue.ID) {
		t.Errorf("deadline-overdue task should remain Overdue while its deadline is past: %v", titlesOf(review.Overdue))
	}
}

func TestWeeklyReviewNextWeekDaysFollowWeekStartAndCarryPlannedTasks(t *testing.T) {
	f := newFixture(t) // Tuesday 2026-12-29

	jan4A := f.createDated("一月四日 A", "2027-01-04", "")
	jan4B := f.createDated("一月四日 B", "2027-01-04", "")
	jan10 := f.createDated("一月十日", "2027-01-10", "")
	jan3 := f.createDated("一月三日", "2027-01-03", "")
	jan11 := f.createDated("一月十一日", "2027-01-11", "")
	completed := f.createDated("已完成", "2027-01-05", "")
	f.complete(completed.ID)
	deleted := f.createDated("已删除", "2027-01-06", "")
	if _, err := f.svc.DeleteTask(t.Context(), deleted.ID); err != nil {
		t.Fatalf("delete next-week task: %v", err)
	}
	f.createTask("无日期任务")

	review, err := f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review: %v", err)
	}
	wantDays := []string{
		"2027-01-04", "2027-01-05", "2027-01-06", "2027-01-07",
		"2027-01-08", "2027-01-09", "2027-01-10",
	}
	if len(review.NextWeek) != len(wantDays) {
		t.Fatalf("next week sections = %d, want 7", len(review.NextWeek))
	}
	for i, date := range wantDays {
		if review.NextWeek[i].Start != date || review.NextWeek[i].End != date || review.NextWeek[i].Overdue {
			t.Errorf("next week section %d = %s..%s overdue %v, want %s",
				i, review.NextWeek[i].Start, review.NextWeek[i].End, review.NextWeek[i].Overdue, date)
		}
	}
	assertSection(t, review.NextWeek[0], "2027-01-04", "2027-01-04", false, []string{jan4A.ID, jan4B.ID})
	for _, i := range []int{1, 2, 3, 4, 5} {
		if len(review.NextWeek[i].Tasks) != 0 {
			t.Errorf("next week section %s = %v, want empty", review.NextWeek[i].Start, titlesOf(review.NextWeek[i].Tasks))
		}
	}
	assertSection(t, review.NextWeek[6], "2027-01-10", "2027-01-10", false, []string{jan10.ID})
	for _, section := range review.NextWeek {
		for _, id := range []string{jan3.ID, jan11.ID, completed.ID, deleted.ID} {
			if slices.Contains(sectionIDs(section), id) {
				t.Errorf("task %s leaked into next week section %s", id, section.Start)
			}
		}
	}

	// With Sunday as the week start, the current week is 2026-12-27..2027-01-02
	// and next week is 2027-01-03..2027-01-09: Jan 3 moves into next week and
	// Jan 10 leaves it.
	if _, err := f.svc.SetWeekStart(t.Context(), core.WeekStartSunday); err != nil {
		t.Fatalf("set week start sunday: %v", err)
	}
	review, err = f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review (sunday): %v", err)
	}
	wantSundayDays := []string{
		"2027-01-03", "2027-01-04", "2027-01-05", "2027-01-06",
		"2027-01-07", "2027-01-08", "2027-01-09",
	}
	if len(review.NextWeek) != len(wantSundayDays) {
		t.Fatalf("sunday next week sections = %d, want 7", len(review.NextWeek))
	}
	for i, date := range wantSundayDays {
		if review.NextWeek[i].Start != date || review.NextWeek[i].End != date {
			t.Errorf("sunday next week section %d = %s..%s, want %s", i, review.NextWeek[i].Start, review.NextWeek[i].End, date)
		}
	}
	assertSection(t, review.NextWeek[0], "2027-01-03", "2027-01-03", false, []string{jan3.ID})
	assertSection(t, review.NextWeek[1], "2027-01-04", "2027-01-04", false, []string{jan4A.ID, jan4B.ID})
	for _, section := range review.NextWeek {
		for _, id := range []string{jan10.ID, jan11.ID, completed.ID, deleted.ID} {
			if slices.Contains(sectionIDs(section), id) {
				t.Errorf("task %s leaked into Sunday-started next week section %s", id, section.Start)
			}
		}
	}

	// With Saturday as the week start, the current week is 2026-12-26..2027-01-01
	// and next week is 2027-01-02..2027-01-08.
	if _, err := f.svc.SetWeekStart(t.Context(), core.WeekStartSaturday); err != nil {
		t.Fatalf("set week start saturday: %v", err)
	}
	review, err = f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review (saturday): %v", err)
	}
	if len(review.NextWeek) != 7 {
		t.Fatalf("saturday next week sections = %d, want 7", len(review.NextWeek))
	}
	assertSection(t, review.NextWeek[0], "2027-01-02", "2027-01-02", false, nil)
	assertSection(t, review.NextWeek[2], "2027-01-04", "2027-01-04", false, []string{jan4A.ID, jan4B.ID})
	assertSection(t, review.NextWeek[6], "2027-01-08", "2027-01-08", false, nil)
	for _, section := range review.NextWeek {
		if slices.Contains(sectionIDs(section), jan10.ID) {
			t.Errorf("task %s leaked into Saturday-started next week section %s", jan10.Title, section.Start)
		}
	}
}

func TestWeeklyReviewPlannableListsRemainingUnfinishedTasks(t *testing.T) {
	f := newFixture(t) // Tuesday 2026-12-29
	project := f.createProject("项目")

	inbox := f.createTask("收件箱任务")
	anytime := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "随时任务")
	today := f.createDated("今天任务", "2026-12-29", "")
	thisWeekFuture := f.createDated("本周未来任务", "2026-12-30", "")
	later := f.createDated("更晚任务", "2027-01-11", "")
	overdue := f.createDated("逾期任务", "2026-12-28", "")
	nextWeek := f.createDated("下周任务", "2027-01-04", "")
	completed := f.createDated("已完成任务", "2026-12-29", "")
	f.complete(completed.ID)
	deleted := f.createDated("已删除任务", "2026-12-29", "")
	if _, err := f.svc.DeleteTask(t.Context(), deleted.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}

	review, err := f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review: %v", err)
	}
	want := sortedTaskIDs([]core.Task{inbox, anytime, today, thisWeekFuture, later})
	if ids := sortedTaskIDs(review.Plannable); !slices.Equal(ids, want) {
		t.Fatalf("plannable ids = %v, want %v (titles %v)", ids, want, titlesOf(review.Plannable))
	}
	for _, task := range []core.Task{overdue, nextWeek, completed, deleted} {
		if slices.Contains(taskIDs(review.Plannable), task.ID) {
			t.Errorf("task %q should not be in Plannable", task.Title)
		}
	}
	if slices.Contains(taskIDs(review.Plannable), overdue.ID) {
		t.Errorf("overdue task should stay in Overdue, not Plannable")
	}
	if slices.Contains(taskIDs(review.Plannable), nextWeek.ID) {
		t.Errorf("next-week task should stay in NextWeek, not Plannable")
	}
	// Every unfinished Task has a drag source on the Weekly Review page:
	// Overdue, NextWeek or Plannable.
	shown := make(map[string]bool)
	for _, task := range review.Overdue {
		shown[task.ID] = true
	}
	for _, section := range review.NextWeek {
		for _, task := range section.Tasks {
			shown[task.ID] = true
		}
	}
	for _, task := range review.Plannable {
		shown[task.ID] = true
	}
	unfinished, err := f.store.UnfinishedTasks(t.Context())
	if err != nil {
		t.Fatalf("unfinished tasks: %v", err)
	}
	for _, task := range unfinished {
		if !shown[task.ID] {
			t.Errorf("unfinished task %q is not shown anywhere on the Weekly Review", task.Title)
		}
	}
}

func TestWeeklyReviewDueCheckInsAppearAndClearAfterLoggingOrCheckIn(t *testing.T) {
	f := newFixture(t) // 2026-12-29 09:00 UTC
	monthly := f.createGoal(core.NewGoal{Title: "月度回顾", TargetMonth: "2027-12", TargetValue: floatPtr(10), Unit: "km", CheckinCadence: core.CheckinMonthly})
	quarterly := f.createGoal(core.NewGoal{Title: "季度回顾", TargetMonth: "2027-12", CheckinCadence: core.CheckinQuarterly})
	archived := f.createGoal(core.NewGoal{Title: "已归档", TargetMonth: "2027-12", CheckinCadence: core.CheckinMonthly})
	deleted := f.createGoal(core.NewGoal{Title: "已删除", TargetMonth: "2027-12", CheckinCadence: core.CheckinMonthly})

	review, err := f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review: %v", err)
	}
	if len(review.DueCheckIns) != 0 {
		t.Fatalf("fresh due check-ins = %+v, want none", review.DueCheckIns)
	}

	// One month later monthly is due; quarterly is not. Archived and deleted
	// Goals never appear.
	f.now = time.Date(2027, 1, 29, 9, 0, 0, 0, time.UTC)
	if _, err := f.svc.ArchiveGoal(t.Context(), archived.ID); err != nil {
		t.Fatalf("archive goal: %v", err)
	}
	if _, err := f.svc.DeleteGoal(t.Context(), deleted.ID); err != nil {
		t.Fatalf("delete goal: %v", err)
	}
	review, err = f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review one month later: %v", err)
	}
	if len(review.DueCheckIns) != 1 || review.DueCheckIns[0].ID != monthly.ID {
		t.Fatalf("due check-ins = %+v, want only monthly goal", review.DueCheckIns)
	}
	dueGoal := review.DueCheckIns[0]
	if dueGoal.Title != "月度回顾" || dueGoal.TargetMonth != "2027-12" || dueGoal.CheckinCadence != core.CheckinMonthly {
		t.Errorf("due goal fields = %+v", dueGoal)
	}

	// Recording a Goal Log counts as a Check-in and clears the due entry.
	if _, err := f.svc.LogGoalText(t.Context(), monthly.ID, "+5 跑了 5 km"); err != nil {
		t.Fatalf("log goal: %v", err)
	}
	review, err = f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review after goal log: %v", err)
	}
	if len(review.DueCheckIns) != 0 {
		t.Fatalf("due check-ins after goal log = %+v, want none", review.DueCheckIns)
	}

	// A month after the log, monthly is due again; CheckInGoal clears it
	// without recording a Goal Log.
	f.now = time.Date(2027, 2, 28, 9, 0, 0, 0, time.UTC)
	review, err = f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review one month after log: %v", err)
	}
	if len(review.DueCheckIns) != 1 || review.DueCheckIns[0].ID != monthly.ID {
		t.Fatalf("due check-ins after log = %+v, want monthly goal", review.DueCheckIns)
	}
	if _, err := f.svc.CheckInGoal(t.Context(), monthly.ID); err != nil {
		t.Fatalf("check in goal: %v", err)
	}
	review, err = f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review after check-in: %v", err)
	}
	if len(review.DueCheckIns) != 0 {
		t.Fatalf("due check-ins after check-in = %+v, want none", review.DueCheckIns)
	}

	// Quarterly becomes due three months after creation: Mar 29. The monthly
	// Goal is due again a month after its Feb 28 Check-in as well.
	f.now = time.Date(2027, 3, 29, 9, 0, 0, 0, time.UTC)
	review, err = f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review in March: %v", err)
	}
	if len(review.DueCheckIns) != 2 {
		t.Fatalf("due check-ins in March = %+v, want monthly and quarterly goals", review.DueCheckIns)
	}
	dueIDs := make([]string, len(review.DueCheckIns))
	for i, goal := range review.DueCheckIns {
		dueIDs[i] = goal.ID
	}
	for _, id := range []string{monthly.ID, quarterly.ID} {
		if !slices.Contains(dueIDs, id) {
			t.Errorf("due check-ins in March = %v, missing goal %s", dueIDs, id)
		}
	}
	if _, err := f.svc.CheckInGoal(t.Context(), quarterly.ID); err != nil {
		t.Fatalf("check in quarterly goal: %v", err)
	}
	review, err = f.svc.WeeklyReview(t.Context())
	if err != nil {
		t.Fatalf("weekly review after quarterly check-in: %v", err)
	}
	for _, goal := range review.DueCheckIns {
		if goal.ID == quarterly.ID {
			t.Errorf("quarterly goal still due after CheckInGoal")
		}
	}
}
