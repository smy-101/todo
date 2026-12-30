package core_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"todo/core"
	"todo/store"
)

func (f *fixture) createDated(title, planned, deadline string) core.Task {
	f.t.Helper()
	task := f.createTask(title)
	patch := core.TaskPatch{}
	if planned != "" {
		patch.PlannedDate = &planned
	}
	if deadline != "" {
		patch.Deadline = &deadline
	}
	return f.setTask(task.ID, patch)
}

func sectionIDs(section core.TaskSection) []string {
	return taskIDs(section.Tasks)
}

func assertSection(t *testing.T, got core.TaskSection, start, end string, overdue bool, want []string) {
	t.Helper()
	if got.Start != start || got.End != end || got.Overdue != overdue {
		t.Errorf("section = start %q end %q overdue %v, want start %q end %q overdue %v",
			got.Start, got.End, got.Overdue, start, end, overdue)
	}
	if ids := sectionIDs(got); !slices.Equal(ids, want) {
		t.Errorf("section %q..%q ids = %v, want %v", start, end, ids, want)
	}
}

func TestThisWeekMembershipOverdueSectionAndDaySegments(t *testing.T) {
	// 2026-12-29 is a Tuesday; with Monday as the week start this week runs
	// Mon 2026-12-28 through Sun 2027-01-03, crossing the year boundary.
	f := newFixture(t)

	prevSunday := f.createDated("上周日", "2026-12-27", "")
	overdueMonday := f.createDated("周一逾期", "2026-12-28", "")
	deadlineOverdue := f.createDated("截止逾期", "2026-12-31", "2026-12-28")
	today := f.createDated("今天", "2026-12-29", "")
	wednesday := f.createDated("周三", "2026-12-30", "")
	nextSunday := f.createDated("下周日", "2027-01-03", "")
	nextMonday := f.createDated("下周一", "2027-01-04", "")
	completed := f.createDated("已完成", "2026-12-29", "")
	if _, err := f.svc.CompleteTask(t.Context(), completed.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	deleted := f.createDated("已删除", "2026-12-29", "")
	if _, err := f.svc.DeleteTask(t.Context(), deleted.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	dateless := f.createTask("无日期")

	sections, err := f.svc.ThisWeek(t.Context())
	if err != nil {
		t.Fatalf("this week: %v", err)
	}
	if len(sections) != 4 {
		t.Fatalf("sections = %d, want overdue + 3 day sections", len(sections))
	}
	assertSection(t, sections[0], "", "", true, []string{overdueMonday.ID, deadlineOverdue.ID})
	assertSection(t, sections[1], "2026-12-29", "2026-12-29", false, []string{today.ID})
	assertSection(t, sections[2], "2026-12-30", "2026-12-30", false, []string{wednesday.ID})
	assertSection(t, sections[3], "2027-01-03", "2027-01-03", false, []string{nextSunday.ID})

	seen := map[string]bool{}
	for _, section := range sections {
		for _, task := range section.Tasks {
			seen[task.ID] = true
		}
	}
	for _, id := range []string{prevSunday.ID, nextMonday.ID, completed.ID, deleted.ID, dateless.ID} {
		if seen[id] {
			t.Errorf("task %s should not be in This Week", id)
		}
	}
}

func TestThisWeekAroundNewYearCrossesYearBoundary(t *testing.T) {
	// Friday 2027-01-01: the Monday-started week is 2026-12-28..2027-01-03.
	f := newFixture(t)
	f.now = time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)

	dec31 := f.createDated("跨年之前", "2026-12-31", "")
	jan1 := f.createDated("新年", "2027-01-01", "")
	jan3 := f.createDated("周日", "2027-01-03", "")
	jan4 := f.createDated("下周一", "2027-01-04", "")
	dec27 := f.createDated("上周日", "2026-12-27", "")

	sections, err := f.svc.ThisWeek(t.Context())
	if err != nil {
		t.Fatalf("this week: %v", err)
	}
	if len(sections) != 3 {
		t.Fatalf("sections = %d, want overdue + 2 day sections; sections %+v", len(sections), sections)
	}
	// Dec 31 is before today (Jan 1), so it is pinned in the overdue section.
	assertSection(t, sections[0], "", "", true, []string{dec31.ID})
	assertSection(t, sections[1], "2027-01-01", "2027-01-01", false, []string{jan1.ID})
	assertSection(t, sections[2], "2027-01-03", "2027-01-03", false, []string{jan3.ID})
	for _, section := range sections {
		for _, task := range section.Tasks {
			if task.ID == jan4.ID || task.ID == dec27.ID {
				t.Errorf("task %q leaked into This Week", task.Title)
			}
		}
	}
}

func TestThisMonthMembershipOverdueSectionAndWeekSegments(t *testing.T) {
	// Tuesday 2026-12-15; December 2026 starts on a Tuesday, so Monday-started
	// week segments are Dec 1-6, Dec 7-13, Dec 14-20, Dec 21-27, Dec 28-31.
	f := newFixture(t)
	f.now = time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)

	overdueFirst := f.createDated("月初逾期", "2026-12-01", "")
	overdueYesterday := f.createDated("昨天逾期", "2026-12-14", "")
	dec16 := f.createDated("十六号", "2026-12-16", "")
	dec20 := f.createDated("二十号", "2026-12-20", "")
	dec21 := f.createDated("二十一号", "2026-12-21", "")
	dec31 := f.createDated("三十一号", "2026-12-31", "")
	prevMonth := f.createDated("上个月", "2026-11-30", "")
	nextMonth := f.createDated("下个月", "2027-01-01", "")
	completed := f.createDated("已完成", "2026-12-16", "")
	if _, err := f.svc.CompleteTask(t.Context(), completed.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	deleted := f.createDated("已删除", "2026-12-16", "")
	if _, err := f.svc.DeleteTask(t.Context(), deleted.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}

	sections, err := f.svc.ThisMonth(t.Context())
	if err != nil {
		t.Fatalf("this month: %v", err)
	}
	if len(sections) != 4 {
		t.Fatalf("sections = %d, want overdue + 3 week sections; sections %+v", len(sections), sections)
	}
	assertSection(t, sections[0], "", "", true, []string{overdueFirst.ID, overdueYesterday.ID})
	assertSection(t, sections[1], "2026-12-14", "2026-12-20", false, []string{dec16.ID, dec20.ID})
	assertSection(t, sections[2], "2026-12-21", "2026-12-27", false, []string{dec21.ID})
	assertSection(t, sections[3], "2026-12-28", "2026-12-31", false, []string{dec31.ID})

	for _, section := range sections[1:] {
		for _, task := range section.Tasks {
			if task.ID == prevMonth.ID || task.ID == nextMonth.ID || task.ID == completed.ID || task.ID == deleted.ID {
				t.Errorf("task %q should not be in This Month", task.Title)
			}
		}
	}
}

func TestThisMonthClipsWeeksAtMonthBoundaryAcrossYears(t *testing.T) {
	// Friday 2027-01-01: January 2027 starts inside the week that began
	// Mon 2026-12-28, and ends inside the week of Jan 25-31.
	f := newFixture(t)
	f.now = time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)

	dec31 := f.createDated("去年", "2026-12-31", "")
	jan1 := f.createDated("一月一日", "2027-01-01", "")
	jan31 := f.createDated("一月三十一日", "2027-01-31", "")
	feb1 := f.createDated("二月", "2027-02-01", "")

	sections, err := f.svc.ThisMonth(t.Context())
	if err != nil {
		t.Fatalf("this month: %v", err)
	}
	if len(sections) != 2 {
		t.Fatalf("sections = %d, want 2 week sections; sections %+v", len(sections), sections)
	}
	assertSection(t, sections[0], "2027-01-01", "2027-01-03", false, []string{jan1.ID})
	assertSection(t, sections[1], "2027-01-25", "2027-01-31", false, []string{jan31.ID})
	for _, section := range sections {
		for _, task := range section.Tasks {
			if task.ID == dec31.ID || task.ID == feb1.ID {
				t.Errorf("task %q should not be in January This Month", task.Title)
			}
		}
	}
}

func TestWeekStartChangesThisWeekMembershipAndSegmentation(t *testing.T) {
	// Tuesday 2026-12-29.
	f := newFixture(t)

	prevSunday := f.createDated("周日", "2026-12-27", "")
	today := f.createDated("周二", "2026-12-29", "")
	jan1 := f.createDated("元旦", "2027-01-01", "")
	saturday := f.createDated("周六", "2027-01-02", "")
	nextSunday := f.createDated("下周日", "2027-01-03", "")
	nextMonday := f.createDated("下周一", "2027-01-04", "")

	settings, err := f.svc.Settings(t.Context())
	if err != nil {
		t.Fatalf("default settings: %v", err)
	}
	if settings.WeekStart != core.WeekStartMonday {
		t.Fatalf("default week start = %q, want monday", settings.WeekStart)
	}

	// Monday start: Mon 2026-12-28 .. Sun 2027-01-03.
	sections, err := f.svc.ThisWeek(t.Context())
	if err != nil {
		t.Fatalf("this week (monday): %v", err)
	}
	if len(sections) != 4 {
		t.Fatalf("monday sections = %d, want 4; sections %+v", len(sections), sections)
	}
	assertSection(t, sections[0], "2026-12-29", "2026-12-29", false, []string{today.ID})
	assertSection(t, sections[1], "2027-01-01", "2027-01-01", false, []string{jan1.ID})
	assertSection(t, sections[2], "2027-01-02", "2027-01-02", false, []string{saturday.ID})
	assertSection(t, sections[3], "2027-01-03", "2027-01-03", false, []string{nextSunday.ID})

	// Sunday start: Sun 2026-12-27 .. Sat 2027-01-02.
	if _, err := f.svc.SetWeekStart(t.Context(), core.WeekStartSunday); err != nil {
		t.Fatalf("set week start sunday: %v", err)
	}
	sections, err = f.svc.ThisWeek(t.Context())
	if err != nil {
		t.Fatalf("this week (sunday): %v", err)
	}
	if len(sections) != 4 {
		t.Fatalf("sunday sections = %d, want overdue + 3 day sections; sections %+v", len(sections), sections)
	}
	assertSection(t, sections[0], "", "", true, []string{prevSunday.ID})
	assertSection(t, sections[1], "2026-12-29", "2026-12-29", false, []string{today.ID})
	assertSection(t, sections[2], "2027-01-01", "2027-01-01", false, []string{jan1.ID})
	assertSection(t, sections[3], "2027-01-02", "2027-01-02", false, []string{saturday.ID})
	for _, section := range sections {
		for _, task := range section.Tasks {
			if task.ID == nextSunday.ID || task.ID == nextMonday.ID {
				t.Errorf("task %q should not be in a Sunday-started week ending Saturday", task.Title)
			}
		}
	}

	// Saturday start: Sat 2026-12-26 .. Fri 2027-01-01.
	if _, err := f.svc.SetWeekStart(t.Context(), core.WeekStartSaturday); err != nil {
		t.Fatalf("set week start saturday: %v", err)
	}
	sections, err = f.svc.ThisWeek(t.Context())
	if err != nil {
		t.Fatalf("this week (saturday): %v", err)
	}
	if len(sections) != 3 {
		t.Fatalf("saturday sections = %d, want overdue + 2 day sections; sections %+v", len(sections), sections)
	}
	assertSection(t, sections[0], "", "", true, []string{prevSunday.ID})
	assertSection(t, sections[1], "2026-12-29", "2026-12-29", false, []string{today.ID})
	assertSection(t, sections[2], "2027-01-01", "2027-01-01", false, []string{jan1.ID})
	for _, section := range sections {
		for _, task := range section.Tasks {
			if task.ID == saturday.ID || task.ID == nextSunday.ID || task.ID == nextMonday.ID {
				t.Errorf("task %q should not be in a Saturday-started week ending Friday", task.Title)
			}
		}
	}

	if _, err := f.svc.SetWeekStart(t.Context(), core.WeekStart("friday")); !errors.Is(err, core.ErrInvalidWeekStart) {
		t.Errorf("set invalid week start err = %v, want ErrInvalidWeekStart", err)
	}
}

func TestWeekStartSettingPersistsAcrossReopen(t *testing.T) {
	f := newFixture(t)
	if _, err := f.svc.SetWeekStart(t.Context(), core.WeekStartSunday); err != nil {
		t.Fatalf("set week start sunday: %v", err)
	}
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
	settings, err := svc.Settings(t.Context())
	if err != nil {
		t.Fatalf("settings after reopen: %v", err)
	}
	if settings.WeekStart != core.WeekStartSunday {
		t.Errorf("week start after reopen = %q, want sunday", settings.WeekStart)
	}
}

func TestAnytimeListsClassifiedDatelessUnfinishedTasksOnly(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("项目")

	projectDateless := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "项目无日期")
	projectPlanned := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "项目有计划日")
	f.setTask(projectPlanned.ID, core.TaskPatch{PlannedDate: datePtr("2026-12-30")})
	projectDeadlineOnly := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "项目只有截止日")
	f.setTask(projectDeadlineOnly.ID, core.TaskPatch{Deadline: datePtr("2026-12-30")})
	subtask := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: projectDateless.ID}, "子任务无日期")
	subtaskPlanned := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: projectDateless.ID}, "子任务有计划日")
	f.setTask(subtaskPlanned.ID, core.TaskPatch{PlannedDate: datePtr("2026-12-29")})
	inbox := f.createTask("收件箱无日期")
	inboxDeadline := f.createTask("收件箱只有截止日")
	f.setTask(inboxDeadline.ID, core.TaskPatch{Deadline: datePtr("2026-12-30")})
	completed := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "项目已完成")
	if _, err := f.svc.CompleteTask(t.Context(), completed.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	deleted := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "项目已删除")
	if _, err := f.svc.DeleteTask(t.Context(), deleted.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}

	got, err := f.svc.Anytime(t.Context())
	if err != nil {
		t.Fatalf("anytime: %v", err)
	}
	want := sortedTaskIDs([]core.Task{projectDateless, projectDeadlineOnly, subtask})
	if ids := sortedTaskIDs(got); !slices.Equal(ids, want) {
		t.Errorf("anytime ids = %v, want %v (titles %v)", ids, want, titlesOf(got))
	}
	excluded := []core.Task{projectPlanned, subtaskPlanned, inbox, inboxDeadline, completed, deleted}
	for _, task := range excluded {
		if slices.Contains(taskIDs(got), task.ID) {
			t.Errorf("task %q should not be in Anytime", task.Title)
		}
	}
}

func titlesOf(tasks []core.Task) []string {
	out := make([]string, len(tasks))
	for i, task := range tasks {
		out[i] = task.Title
	}
	return out
}

func TestRolloverSetsTargetDatesIncrementsCountAndCrossesYear(t *testing.T) {
	f := newFixture(t) // Tuesday 2026-12-29

	weekTask := f.createDated("周逾期", "2026-12-28", "2026-12-30")
	monthTask := f.createDated("月逾期", "2026-12-27", "")

	moved, err := f.svc.Rollover(t.Context(), weekTask.ID, core.RolloverWeek)
	if err != nil {
		t.Fatalf("rollover week: %v", err)
	}
	if moved.PlannedDate != "2027-01-04" {
		t.Errorf("week rollover planned_date = %q, want next Monday 2027-01-04", moved.PlannedDate)
	}
	if moved.RolloverCount != 1 {
		t.Errorf("week rollover count = %d, want 1", moved.RolloverCount)
	}
	if moved.Deadline != "2026-12-30" {
		t.Errorf("deadline = %q, want unchanged 2026-12-30", moved.Deadline)
	}
	if !moved.UpdatedAt.Equal(f.now) {
		t.Errorf("updated_at = %v, want %v", moved.UpdatedAt, f.now)
	}
	if moved.UpdatedByDeviceID != f.store.DeviceID() {
		t.Errorf("updated_by_device_id = %q, want %q", moved.UpdatedByDeviceID, f.store.DeviceID())
	}
	stored := f.storedTask(weekTask.ID)
	if stored.PlannedDate != "2027-01-04" || stored.RolloverCount != 1 {
		t.Errorf("stored week task = planned %q count %d, want 2027-01-04 and 1", stored.PlannedDate, stored.RolloverCount)
	}

	// Every rollover counts, even when it lands on the same target.
	moved, err = f.svc.Rollover(t.Context(), weekTask.ID, core.RolloverWeek)
	if err != nil {
		t.Fatalf("second rollover week: %v", err)
	}
	if moved.PlannedDate != "2027-01-04" || moved.RolloverCount != 2 {
		t.Errorf("second rollover = planned %q count %d, want 2027-01-04 and 2", moved.PlannedDate, moved.RolloverCount)
	}

	moved, err = f.svc.Rollover(t.Context(), monthTask.ID, core.RolloverMonth)
	if err != nil {
		t.Fatalf("rollover month: %v", err)
	}
	if moved.PlannedDate != "2027-01-01" {
		t.Errorf("month rollover planned_date = %q, want next month 1st 2027-01-01", moved.PlannedDate)
	}
	if moved.RolloverCount != 1 {
		t.Errorf("month rollover count = %d, want 1", moved.RolloverCount)
	}

	if _, err := f.svc.Rollover(t.Context(), weekTask.ID, core.RolloverPeriod("year")); !errors.Is(err, core.ErrInvalidRolloverPeriod) {
		t.Errorf("invalid rollover period err = %v, want ErrInvalidRolloverPeriod", err)
	}

	// Week Rollover always lands on the next Monday, even when the week
	// start setting is Sunday or Saturday.
	for _, weekStart := range []core.WeekStart{core.WeekStartSunday, core.WeekStartSaturday} {
		if _, err := f.svc.SetWeekStart(t.Context(), weekStart); err != nil {
			t.Fatalf("set week start %s: %v", weekStart, err)
		}
		task := f.createDated("周起始日 "+string(weekStart), "2026-12-28", "")
		moved, err = f.svc.Rollover(t.Context(), task.ID, core.RolloverWeek)
		if err != nil {
			t.Fatalf("rollover week with %s start: %v", weekStart, err)
		}
		if moved.PlannedDate != "2027-01-04" {
			t.Errorf("%s-start week rollover planned_date = %q, want next Monday 2027-01-04", weekStart, moved.PlannedDate)
		}
		if moved.RolloverCount != 1 {
			t.Errorf("%s-start rollover count = %d, want 1", weekStart, moved.RolloverCount)
		}
	}
}

func TestRolloverOverdueMovesOnlyOverdueTasksInThePeriodView(t *testing.T) {
	f := newFixture(t) // Tuesday 2026-12-29, Monday-started week Dec 28..Jan 3

	weekOverdue := f.createDated("本周逾期", "2026-12-28", "")
	weekDeadlineOverdue := f.createDated("本周截止逾期", "2026-12-31", "2026-12-28")
	weekToday := f.createDated("今天", "2026-12-29", "")
	weekFuture := f.createDated("本周未来", "2026-12-30", "")
	lastWeekOverdue := f.createDated("上周逾期", "2026-12-27", "")
	monthOverdue := f.createDated("本月早期逾期", "2026-12-01", "")
	nextWeek := f.createDated("下周", "2027-01-04", "")
	completed := f.createDated("本周已完成", "2026-12-28", "")
	if _, err := f.svc.CompleteTask(t.Context(), completed.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}

	updated, err := f.svc.RolloverOverdue(t.Context(), core.RolloverWeek)
	if err != nil {
		t.Fatalf("rollover overdue week: %v", err)
	}
	wantWeek := sortedTaskIDs([]core.Task{weekOverdue, weekDeadlineOverdue})
	if ids := sortedTaskIDs(updated); !slices.Equal(ids, wantWeek) {
		t.Fatalf("week overdue rolled ids = %v, want %v", ids, wantWeek)
	}
	for _, task := range updated {
		if task.PlannedDate != "2027-01-04" || task.RolloverCount != 1 {
			t.Errorf("%q after week rollover = planned %q count %d, want 2027-01-04 and 1",
				task.Title, task.PlannedDate, task.RolloverCount)
		}
	}
	for _, untouched := range []core.Task{weekToday, weekFuture, lastWeekOverdue, monthOverdue, nextWeek, completed} {
		got := f.storedTask(untouched.ID)
		if got.RolloverCount != 0 {
			t.Errorf("%q rollover_count = %d, want untouched 0", untouched.Title, got.RolloverCount)
		}
	}
	if got := f.storedTask(lastWeekOverdue.ID); got.PlannedDate != "2026-12-27" {
		t.Errorf("last week overdue task planned_date = %q, want untouched 2026-12-27", got.PlannedDate)
	}

	updated, err = f.svc.RolloverOverdue(t.Context(), core.RolloverMonth)
	if err != nil {
		t.Fatalf("rollover overdue month: %v", err)
	}
	wantMonth := sortedTaskIDs([]core.Task{lastWeekOverdue, monthOverdue})
	if ids := sortedTaskIDs(updated); !slices.Equal(ids, wantMonth) {
		t.Fatalf("month overdue rolled ids = %v, want %v", ids, wantMonth)
	}
	for _, task := range updated {
		if task.PlannedDate != "2027-01-01" || task.RolloverCount != 1 {
			t.Errorf("%q after month rollover = planned %q count %d, want 2027-01-01 and 1",
				task.Title, task.PlannedDate, task.RolloverCount)
		}
	}
	for _, untouched := range []core.Task{weekToday, weekFuture, nextWeek, completed} {
		got := f.storedTask(untouched.ID)
		if got.PlannedDate != untouched.PlannedDate {
			t.Errorf("%q planned_date = %q, want untouched %q", untouched.Title, got.PlannedDate, untouched.PlannedDate)
		}
		if got.RolloverCount != 0 {
			t.Errorf("%q rollover_count = %d, want 0", untouched.Title, got.RolloverCount)
		}
	}
}

func TestUpcomingListsTasksAfterTodayByMonth(t *testing.T) {
	// Tuesday 2026-12-29: 下周三 is 2027-01-06, in another month than
	// today's, which no other View lists.
	f := newFixture(t)

	today := f.createDated("今天", "2026-12-29", "")
	tomorrow := f.createDated("明天", "2026-12-30", "")
	nextWednesday := f.createDated("下周三去西湖", "2027-01-06", "")
	janLater := f.createDated("一月十五", "2027-01-15", "")
	feb := f.createDated("二月三日", "2027-02-03", "")
	overdue := f.createDated("昨天", "2026-12-28", "")
	dateless := f.createTask("无日期")
	completed := f.createDated("已完成", "2026-12-30", "")
	if _, err := f.svc.CompleteTask(t.Context(), completed.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	deleted := f.createDated("已删除", "2027-01-06", "")
	if _, err := f.svc.DeleteTask(t.Context(), deleted.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}

	sections, err := f.svc.Upcoming(t.Context())
	if err != nil {
		t.Fatalf("upcoming: %v", err)
	}
	if len(sections) != 3 {
		t.Fatalf("sections = %d, want one per month with Tasks (December, January, February); sections %+v", len(sections), sections)
	}
	assertSection(t, sections[0], "2026-12-01", "2026-12-31", false, []string{tomorrow.ID})
	// Within a month, by Planned Date and then in Order.
	assertSection(t, sections[1], "2027-01-01", "2027-01-31", false, []string{nextWednesday.ID, janLater.ID})
	assertSection(t, sections[2], "2027-02-01", "2027-02-28", false, []string{feb.ID})

	for _, section := range sections {
		for _, task := range section.Tasks {
			if task.ID == today.ID || task.ID == overdue.ID || task.ID == dateless.ID || task.ID == completed.ID || task.ID == deleted.ID {
				t.Errorf("task %q should not be in Upcoming", task.Title)
			}
		}
	}
}
