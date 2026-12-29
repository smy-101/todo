package core_test

import (
	"errors"
	"testing"
	"time"

	"todo/core"
	"todo/store"
)

func (f *fixture) setRepeat(id, rrule string) core.Task {
	f.t.Helper()
	return f.setTask(id, core.TaskPatch{RepeatRule: &rrule})
}

func (f *fixture) complete(id string) core.Task {
	f.t.Helper()
	task, err := f.svc.CompleteTask(f.t.Context(), id)
	if err != nil {
		f.t.Fatalf("complete task %s: %v", id, err)
	}
	return task
}

func repeatRuleText(t *testing.T, rule core.RepeatRule) string {
	t.Helper()
	rrule, err := rule.RRULE()
	if err != nil {
		t.Fatalf("format repeat rule %+v: %v", rule, err)
	}
	return rrule
}

func taskPlannedOn(t *testing.T, tasks []core.Task, planned string) core.Task {
	t.Helper()
	for _, task := range tasks {
		if task.PlannedDate == planned {
			return task
		}
	}
	t.Fatalf("no task planned on %s among %v", planned, taskDates(tasks))
	return core.Task{}
}

func taskDates(tasks []core.Task) []string {
	dates := make([]string, len(tasks))
	for i, task := range tasks {
		dates[i] = task.PlannedDate
	}
	return dates
}

func TestRepeatRuleRRULEAndChineseDescription(t *testing.T) {
	cases := []struct {
		name  string
		rule  core.RepeatRule
		rrule string
		desc  string
	}{
		{
			name:  "no rule",
			rule:  core.RepeatRule{},
			rrule: "",
			desc:  "不重复",
		},
		{
			name:  "daily",
			rule:  core.RepeatRule{Kind: core.RepeatDaily},
			rrule: "FREQ=DAILY",
			desc:  "每天",
		},
		{
			name:  "every three days",
			rule:  core.RepeatRule{Kind: core.RepeatEveryNDays, Interval: 3},
			rrule: "FREQ=DAILY;INTERVAL=3",
			desc:  "每隔 3 天",
		},
		{
			name:  "every one day",
			rule:  core.RepeatRule{Kind: core.RepeatEveryNDays, Interval: 1},
			rrule: "FREQ=DAILY;INTERVAL=1",
			desc:  "每隔 1 天",
		},
		{
			name:  "weekly monday wednesday friday",
			rule:  core.RepeatRule{Kind: core.RepeatWeekly, Weekdays: []time.Weekday{time.Monday, time.Wednesday, time.Friday}},
			rrule: "FREQ=WEEKLY;BYDAY=MO,WE,FR",
			desc:  "每周一、三、五",
		},
		{
			name:  "weekly sunday only",
			rule:  core.RepeatRule{Kind: core.RepeatWeekly, Weekdays: []time.Weekday{time.Sunday}},
			rrule: "FREQ=WEEKLY;BYDAY=SU",
			desc:  "每周日",
		},
		{
			name:  "monthly day 15",
			rule:  core.RepeatRule{Kind: core.RepeatMonthly, DayOfMonth: 15},
			rrule: "FREQ=MONTHLY;BYMONTHDAY=15",
			desc:  "每月 15 号",
		},
		{
			name:  "monthly day 31",
			rule:  core.RepeatRule{Kind: core.RepeatMonthly, DayOfMonth: 31},
			rrule: "FREQ=MONTHLY;BYMONTHDAY=31",
			desc:  "每月 31 号",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := repeatRuleText(t, tc.rule); got != tc.rrule {
				t.Errorf("RRULE() = %q, want %q", got, tc.rrule)
			}
			if got := tc.rule.Description(); got != tc.desc {
				t.Errorf("Description() = %q, want %q", got, tc.desc)
			}
			parsed, err := core.ParseRepeatRule(tc.rrule)
			if err != nil {
				t.Fatalf("ParseRepeatRule(%q): %v", tc.rrule, err)
			}
			if !parsed.Equal(tc.rule) {
				t.Errorf("ParseRepeatRule(%q) = %+v, want %+v", tc.rrule, parsed, tc.rule)
			}
			if got := parsed.Description(); got != tc.desc {
				t.Errorf("parsed Description() = %q, want %q", got, tc.desc)
			}
		})
	}
}

func TestRepeatRuleCanonicalisesWeekdayOrder(t *testing.T) {
	unsorted := core.RepeatRule{Kind: core.RepeatWeekly, Weekdays: []time.Weekday{time.Friday, time.Monday, time.Wednesday}}
	if got := repeatRuleText(t, unsorted); got != "FREQ=WEEKLY;BYDAY=MO,WE,FR" {
		t.Errorf("unsorted rule RRULE() = %q, want MO,WE,FR", got)
	}
	if got := unsorted.Description(); got != "每周一、三、五" {
		t.Errorf("unsorted rule Description() = %q, want 每周一、三、五", got)
	}
	parsed, err := core.ParseRepeatRule("FREQ=WEEKLY;BYDAY=FR,MO,WE")
	if err != nil {
		t.Fatalf("parse weekly rule: %v", err)
	}
	want := core.RepeatRule{Kind: core.RepeatWeekly, Weekdays: []time.Weekday{time.Monday, time.Wednesday, time.Friday}}
	if !parsed.Equal(want) {
		t.Errorf("parsed weekly rule = %+v, want %+v", parsed, want)
	}
	if got := repeatRuleText(t, parsed); got != "FREQ=WEEKLY;BYDAY=MO,WE,FR" {
		t.Errorf("canonical rule = %q, want MO,WE,FR", got)
	}
	if got := parsed.Description(); got != "每周一、三、五" {
		t.Errorf("description = %q, want 每周一、三、五", got)
	}
}

func TestRepeatRuleRejectsInvalidRules(t *testing.T) {
	for _, bad := range []string{
		"FREQ=YEARLY",
		"FREQ=DAILY;INTERVAL=0",
		"FREQ=DAILY;INTERVAL=-2",
		"FREQ=DAILY;INTERVAL=x",
		"FREQ=DAILY;COUNT=3",
		"FREQ=WEEKLY",
		"FREQ=WEEKLY;BYDAY=",
		"FREQ=WEEKLY;BYDAY=XX",
		"FREQ=WEEKLY;BYDAY=MO,MO",
		"FREQ=WEEKLY;BYDAY=MO;INTERVAL=2",
		"FREQ=MONTHLY",
		"FREQ=MONTHLY;BYMONTHDAY=0",
		"FREQ=MONTHLY;BYMONTHDAY=32",
		"FREQ=MONTHLY;BYMONTHDAY=15;BYDAY=MO",
		"garbage",
		" FREQ=DAILY",
		"FREQ=DAILY;",
		"FREQ=DAILY;FREQ=WEEKLY",
		"=DAILY",
	} {
		if _, err := core.ParseRepeatRule(bad); !errors.Is(err, core.ErrInvalidRepeatRule) {
			t.Errorf("ParseRepeatRule(%q): err = %v, want ErrInvalidRepeatRule", bad, err)
		}
	}

	for name, rule := range map[string]core.RepeatRule{
		"weekly without weekdays": {Kind: core.RepeatWeekly},
		"weekly duplicate day":    {Kind: core.RepeatWeekly, Weekdays: []time.Weekday{time.Monday, time.Monday}},
		"every n days zero":       {Kind: core.RepeatEveryNDays},
		"monthly day zero":        {Kind: core.RepeatMonthly},
		"monthly day 32":          {Kind: core.RepeatMonthly, DayOfMonth: 32},
		"unknown kind":            {Kind: core.RepeatRuleKind("hourly")},
	} {
		if _, err := rule.RRULE(); !errors.Is(err, core.ErrInvalidRepeatRule) {
			t.Errorf("%s: RRULE() err = %v, want ErrInvalidRepeatRule", name, err)
		}
		if _, err := rule.NextDate("2026-12-29"); !errors.Is(err, core.ErrInvalidRepeatRule) {
			t.Errorf("%s: NextDate() err = %v, want ErrInvalidRepeatRule", name, err)
		}
	}

	if _, err := (core.RepeatRule{Kind: core.RepeatDaily}).NextDate("2026-02-30"); !errors.Is(err, core.ErrInvalidDate) {
		t.Errorf("NextDate with invalid base: err = %v, want ErrInvalidDate", err)
	}
	if _, err := (core.RepeatRule{}).NextDate("2026-12-29"); !errors.Is(err, core.ErrInvalidRepeatRule) {
		t.Errorf("NextDate with no rule: err = %v, want ErrInvalidRepeatRule", err)
	}
}

func TestSetModifyAndCancelRepeatRule(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("写周报")

	daily := f.setRepeat(task.ID, "FREQ=DAILY")
	if daily.RepeatRule != "FREQ=DAILY" {
		t.Errorf("repeat_rule = %q, want FREQ=DAILY", daily.RepeatRule)
	}
	if !isUUID(daily.SeriesID) {
		t.Errorf("series_id = %q, want a UUID", daily.SeriesID)
	}
	if !daily.UpdatedAt.Equal(f.now) || daily.UpdatedByDeviceID != f.store.DeviceID() {
		t.Errorf("daily rule was not stamped with the clock and device")
	}
	seriesID := daily.SeriesID

	f.advance(time.Minute)
	weeklyRule := repeatRuleText(t, core.RepeatRule{
		Kind:     core.RepeatWeekly,
		Weekdays: []time.Weekday{time.Friday, time.Monday, time.Wednesday},
	})
	weekly := f.setRepeat(task.ID, weeklyRule)
	if weekly.RepeatRule != "FREQ=WEEKLY;BYDAY=MO,WE,FR" {
		t.Errorf("modified repeat_rule = %q, want canonical FREQ=WEEKLY;BYDAY=MO,WE,FR", weekly.RepeatRule)
	}
	if weekly.SeriesID != seriesID {
		t.Errorf("series_id after modifying the rule = %q, want unchanged %q", weekly.SeriesID, seriesID)
	}

	f.advance(time.Minute)
	before := f.storedTask(task.ID)
	if _, err := f.svc.UpdateTask(t.Context(), task.ID, core.TaskPatch{RepeatRule: projectPtr("FREQ=YEARLY")}); !errors.Is(err, core.ErrInvalidRepeatRule) {
		t.Fatalf("invalid repeat rule: err = %v, want ErrInvalidRepeatRule", err)
	}
	if after := f.storedTask(task.ID); !after.Equal(before) {
		t.Errorf("invalid repeat rule changed the task: before %+v, after %+v", before, after)
	}

	f.advance(time.Minute)
	everyTwoDays := f.setRepeat(task.ID, "FREQ=DAILY;INTERVAL=2")
	if everyTwoDays.RepeatRule != "FREQ=DAILY;INTERVAL=2" {
		t.Errorf("every-n-days repeat_rule = %q, want FREQ=DAILY;INTERVAL=2", everyTwoDays.RepeatRule)
	}
	if everyTwoDays.SeriesID != seriesID {
		t.Errorf("series_id after changing to every-n-days = %q, want %q", everyTwoDays.SeriesID, seriesID)
	}

	f.advance(time.Minute)
	cancelled := f.setRepeat(task.ID, "")
	if cancelled.RepeatRule != "" {
		t.Errorf("cancelled repeat_rule = %q, want empty", cancelled.RepeatRule)
	}
	if cancelled.SeriesID != "" {
		t.Errorf("cancelled series_id = %q, want empty", cancelled.SeriesID)
	}

	readded := f.setRepeat(task.ID, "FREQ=DAILY")
	if !isUUID(readded.SeriesID) || readded.SeriesID == seriesID {
		t.Errorf("series_id after re-adding a rule = %q, want a fresh UUID (old %q)", readded.SeriesID, seriesID)
	}
}

func TestCompletingRecurringTaskGeneratesNextInstanceByRule(t *testing.T) {
	cases := []struct {
		name     string
		rule     string
		planned  string
		wantNext string
	}{
		{name: "daily", rule: "FREQ=DAILY", planned: "2026-12-29", wantNext: "2026-12-30"},
		{name: "every n days across year", rule: "FREQ=DAILY;INTERVAL=3", planned: "2026-12-30", wantNext: "2027-01-02"},
		{name: "weekly next allowed weekday", rule: "FREQ=WEEKLY;BYDAY=MO,WE,FR", planned: "2026-12-29", wantNext: "2026-12-30"},
		{name: "weekly skips same weekday", rule: "FREQ=WEEKLY;BYDAY=MO,WE,FR", planned: "2026-12-28", wantNext: "2026-12-30"},
		{name: "weekly across year", rule: "FREQ=WEEKLY;BYDAY=MO,WE,FR", planned: "2026-12-30", wantNext: "2027-01-01"},
		{name: "weekly sunday across year", rule: "FREQ=WEEKLY;BYDAY=SU", planned: "2026-12-29", wantNext: "2027-01-03"},
		{name: "monthly mid month", rule: "FREQ=MONTHLY;BYMONTHDAY=15", planned: "2027-01-15", wantNext: "2027-02-15"},
		{name: "monthly 31 to short february", rule: "FREQ=MONTHLY;BYMONTHDAY=31", planned: "2027-01-31", wantNext: "2027-02-28"},
		{name: "monthly 31 to leap february", rule: "FREQ=MONTHLY;BYMONTHDAY=31", planned: "2028-01-31", wantNext: "2028-02-29"},
		{name: "monthly 30 to short february", rule: "FREQ=MONTHLY;BYMONTHDAY=30", planned: "2027-01-30", wantNext: "2027-02-28"},
		{name: "monthly across year", rule: "FREQ=MONTHLY;BYMONTHDAY=10", planned: "2026-12-10", wantNext: "2027-01-10"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t)
			project := f.createProject("重复项目")
			parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
			task := f.createTaskIn(parent, "重复任务")
			f.setTask(task.ID, core.TaskPatch{PlannedDate: &tc.planned})
			first := f.setRepeat(task.ID, tc.rule)

			f.advance(time.Hour)
			completed := f.complete(first.ID)
			if completed.CompletedAt == nil || !completed.CompletedAt.Equal(f.now) {
				t.Errorf("completed_at = %v, want %v", completed.CompletedAt, f.now)
			}
			if completed.PlannedDate != tc.planned {
				t.Errorf("completed instance planned_date = %q, want unchanged %q", completed.PlannedDate, tc.planned)
			}

			tasks := f.projectTasks(project.ID)
			if len(tasks) != 2 {
				t.Fatalf("project has %d tasks after completing, want the completed instance and the next one", len(tasks))
			}
			next := taskPlannedOn(t, tasks, tc.wantNext)
			if next.ID == completed.ID || !isUUID(next.ID) {
				t.Errorf("next instance id = %q, want a fresh UUID", next.ID)
			}
			if next.SeriesID != completed.SeriesID || !isUUID(next.SeriesID) {
				t.Errorf("next series_id = %q, want the completed instance's %q", next.SeriesID, completed.SeriesID)
			}
			if next.RepeatRule != tc.rule {
				t.Errorf("next repeat_rule = %q, want %q", next.RepeatRule, tc.rule)
			}
			if next.Title != "重复任务" || next.ParentType != core.ParentProject || next.ParentID != project.ID {
				t.Errorf("next instance = %+v, want same title and parent", next)
			}
			if next.CompletedAt != nil || next.Deleted || next.RolloverCount != 0 {
				t.Errorf("next instance should start unfinished and clean: %+v", next)
			}
			if !next.CreatedAt.Equal(f.now) || !next.UpdatedAt.Equal(f.now) {
				t.Errorf("next timestamps = %v / %v, want %v", next.CreatedAt, next.UpdatedAt, f.now)
			}
			if next.UpdatedByDeviceID != f.store.DeviceID() {
				t.Errorf("next updated_by_device_id = %q, want %q", next.UpdatedByDeviceID, f.store.DeviceID())
			}
		})
	}
}

func TestRecurringTaskWithoutPlannedDateUsesTodayAndCopiesFields(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("重复项目")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	task, err := f.svc.CreateTask(t.Context(), core.NewTask{Title: "交报告", Notes: "记得附数据", ParentType: parent.Type, ParentID: parent.ID})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	deadline := "2026-12-31"
	f.setTask(task.ID, core.TaskPatch{Deadline: &deadline})
	first := f.setRepeat(task.ID, "FREQ=DAILY")

	f.advance(time.Hour)
	completed := f.complete(first.ID)
	next := taskPlannedOn(t, f.projectTasks(project.ID), "2026-12-30")
	if next.ID == completed.ID {
		t.Fatal("next instance reused the completed id")
	}
	if next.Title != "交报告" || next.Notes != "记得附数据" {
		t.Errorf("next title/notes = %q / %q, want copied", next.Title, next.Notes)
	}
	if next.Deadline != "" {
		t.Errorf("next deadline = %q, want each instance to own its dates", next.Deadline)
	}
	if completed.Deadline != deadline {
		t.Errorf("completed deadline = %q, want unchanged %q", completed.Deadline, deadline)
	}
}

func TestMonthlyDay31SequenceClampsToEachMonthsLastDay(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("月末项目")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	task := f.createTaskIn(parent, "月底对账")
	planned := "2027-01-31"
	f.setTask(task.ID, core.TaskPatch{PlannedDate: &planned})
	f.setRepeat(task.ID, "FREQ=MONTHLY;BYMONTHDAY=31")

	for _, want := range []struct {
		current string
		next    string
	}{
		{current: "2027-01-31", next: "2027-02-28"},
		{current: "2027-02-28", next: "2027-03-31"},
		{current: "2027-03-31", next: "2027-04-30"},
		{current: "2027-04-30", next: "2027-05-31"},
	} {
		tasks := f.projectTasks(project.ID)
		instance := taskPlannedOn(t, tasks, want.current)
		f.advance(time.Hour)
		f.complete(instance.ID)
		next := taskPlannedOn(t, f.projectTasks(project.ID), want.next)
		if next.SeriesID != instance.SeriesID {
			t.Errorf("instance planned %s series = %q, want shared %q", want.next, next.SeriesID, instance.SeriesID)
		}
		if next.RepeatRule != "FREQ=MONTHLY;BYMONTHDAY=31" {
			t.Errorf("instance planned %s rule = %q, want monthly 31 kept", want.next, next.RepeatRule)
		}
	}
}

func TestRootRecurringTaskNextInstanceAppearsInToday(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("每天跑步")
	yesterday := "2026-12-28"
	f.setTask(task.ID, core.TaskPatch{PlannedDate: &yesterday})
	first := f.setRepeat(task.ID, "FREQ=DAILY")

	f.advance(time.Hour)
	f.complete(first.ID)

	today, err := f.svc.Today(t.Context())
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	if len(today) != 1 {
		t.Fatalf("today has %d tasks, want only the next instance", len(today))
	}
	next := today[0]
	if next.ID == first.ID {
		t.Fatal("next instance reused the completed id")
	}
	if next.PlannedDate != "2026-12-29" {
		t.Errorf("next planned_date = %q, want today 2026-12-29", next.PlannedDate)
	}
	if next.SeriesID != first.SeriesID || next.RepeatRule != "FREQ=DAILY" {
		t.Errorf("next series/rule = %q / %q, want shared %q and FREQ=DAILY", next.SeriesID, next.RepeatRule, first.SeriesID)
	}
	if next.CompletedAt != nil {
		t.Error("next instance starts completed")
	}
	if inbox := mustInbox(t, f); len(inbox) != 0 {
		t.Errorf("inbox has %d tasks, want the next instance to stay out of Inbox", len(inbox))
	}
}

func TestReschedulingOneInstanceLeavesRuleAndOtherInstancesUnchanged(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("重复项目")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	task := f.createTaskIn(parent, "倒垃圾")
	planned := "2026-12-29"
	f.setTask(task.ID, core.TaskPatch{PlannedDate: &planned})
	first := f.setRepeat(task.ID, "FREQ=DAILY")

	f.advance(time.Hour)
	completedFirst := f.complete(first.ID)
	tasks := f.projectTasks(project.ID)
	second := taskPlannedOn(t, tasks, "2026-12-30")

	f.advance(time.Hour)
	rescheduled, err := f.svc.Reschedule(t.Context(), second.ID, 2)
	if err != nil {
		t.Fatalf("reschedule next instance: %v", err)
	}
	if rescheduled.PlannedDate != "2027-01-01" {
		t.Errorf("rescheduled planned_date = %q, want 2027-01-01", rescheduled.PlannedDate)
	}
	if rescheduled.RepeatRule != "FREQ=DAILY" || rescheduled.SeriesID != first.SeriesID {
		t.Errorf("reschedule changed rule/series to %q / %q", rescheduled.RepeatRule, rescheduled.SeriesID)
	}
	if rescheduled.RolloverCount != 0 {
		t.Errorf("reschedule changed rollover_count to %d, want 0", rescheduled.RolloverCount)
	}
	storedFirst := f.storedTask(completedFirst.ID)
	if !storedFirst.Equal(completedFirst) {
		t.Errorf("rescheduling the next instance changed the completed one: %+v", storedFirst)
	}
	if got := f.projectTasks(project.ID); len(got) != 2 {
		t.Fatalf("project has %d tasks after rescheduling one instance, want 2", len(got))
	}

	// Editing the Planned Date directly also only touches this instance.
	newDate := "2026-12-31"
	edited := f.setTask(second.ID, core.TaskPatch{PlannedDate: &newDate})
	if edited.PlannedDate != newDate || edited.RepeatRule != "FREQ=DAILY" || edited.SeriesID != first.SeriesID {
		t.Errorf("editing planned date = %+v, want only the date changed", edited)
	}
	if got := f.storedTask(completedFirst.ID); !got.Equal(completedFirst) {
		t.Errorf("editing the next instance's date changed the completed one: %+v", got)
	}

	// Completing the rescheduled instance continues from its new date.
	f.advance(time.Hour)
	f.complete(second.ID)
	third := taskPlannedOn(t, f.projectTasks(project.ID), "2027-01-01")
	if third.SeriesID != first.SeriesID || third.RepeatRule != "FREQ=DAILY" {
		t.Errorf("third instance series/rule = %q / %q, want shared %q and FREQ=DAILY", third.SeriesID, third.RepeatRule, first.SeriesID)
	}
	if got := f.storedTask(completedFirst.ID); !got.Equal(completedFirst) {
		t.Errorf("completing a later instance changed the first one: %+v", got)
	}
	if got := f.storedTask(second.ID); got.PlannedDate != newDate || got.CompletedAt == nil {
		t.Errorf("completed rescheduled instance = planned %q completed %v, want %q completed", got.PlannedDate, got.CompletedAt, newDate)
	}
}

func TestChangingRuleOnOneInstanceLeavesOtherInstancesAlone(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("重复项目")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	task := f.createTaskIn(parent, "浇水")
	planned := "2026-12-29"
	f.setTask(task.ID, core.TaskPatch{PlannedDate: &planned})
	first := f.setRepeat(task.ID, "FREQ=DAILY")
	f.complete(first.ID)
	second := taskPlannedOn(t, f.projectTasks(project.ID), "2026-12-30")

	f.setRepeat(second.ID, "FREQ=WEEKLY;BYDAY=MO")
	if got := f.storedTask(first.ID); got.RepeatRule != "FREQ=DAILY" {
		t.Errorf("first instance rule = %q, want unchanged FREQ=DAILY", got.RepeatRule)
	}
	storedSecond := f.storedTask(second.ID)
	if storedSecond.RepeatRule != "FREQ=WEEKLY;BYDAY=MO" {
		t.Errorf("second instance rule = %q, want FREQ=WEEKLY;BYDAY=MO", storedSecond.RepeatRule)
	}
	if storedSecond.SeriesID != first.SeriesID {
		t.Errorf("modifying one instance's rule changed its series to %q, want %q", storedSecond.SeriesID, first.SeriesID)
	}
}

func TestCompletingPlainTaskDoesNotGenerateNextInstance(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("普通项目")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	task := f.createTaskIn(parent, "一次性任务")
	planned := "2026-12-29"
	f.setTask(task.ID, core.TaskPatch{PlannedDate: &planned})

	f.complete(task.ID)
	if got := f.projectTasks(project.ID); len(got) != 1 {
		t.Fatalf("project has %d tasks after completing a plain task, want only the completed one", len(got))
	}
	if got := f.storedTask(task.ID); got.RepeatRule != "" || got.SeriesID != "" {
		t.Errorf("plain task gained repeat rule %q / series %q", got.RepeatRule, got.SeriesID)
	}
}

func TestCompletingRecurringTaskTwiceGeneratesOnlyOneNextInstance(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("重复项目")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	task := f.createTaskIn(parent, "吃药")
	planned := "2026-12-29"
	f.setTask(task.ID, core.TaskPatch{PlannedDate: &planned})
	f.setRepeat(task.ID, "FREQ=DAILY")

	first := f.complete(task.ID)
	f.advance(time.Hour)
	again := f.complete(task.ID)
	if again.CompletedAt == nil || !again.CompletedAt.Equal(*first.CompletedAt) {
		t.Errorf("completed_at after repeat = %v, want unchanged %v", again.CompletedAt, first.CompletedAt)
	}
	if !again.UpdatedAt.Equal(first.UpdatedAt) {
		t.Errorf("updated_at after repeat = %v, want unchanged %v", again.UpdatedAt, first.UpdatedAt)
	}
	if got := f.projectTasks(project.ID); len(got) != 2 {
		t.Fatalf("project has %d tasks after completing twice, want 2", len(got))
	}
}

func TestRepeatRuleAndSeriesSurviveReopen(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("重复项目")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	task := f.createTaskIn(parent, "读书")
	planned := "2026-12-29"
	f.setTask(task.ID, core.TaskPatch{PlannedDate: &planned})
	first := f.setRepeat(task.ID, "FREQ=DAILY;INTERVAL=2")
	f.complete(first.ID)
	if err := f.store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}

	reopened, err := store.Open(f.dbPath)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	svc, err := core.New(core.Deps{Store: reopened, Now: func() time.Time { return f.now }})
	if err != nil {
		t.Fatalf("new core service: %v", err)
	}
	tasks, err := svc.ProjectTasks(t.Context(), project.ID)
	if err != nil {
		t.Fatalf("project tasks after reopen: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("project has %d tasks after reopen, want 2", len(tasks))
	}
	completed := taskPlannedOn(t, tasks, "2026-12-29")
	next := taskPlannedOn(t, tasks, "2026-12-31")
	if completed.CompletedAt == nil || next.CompletedAt != nil {
		t.Errorf("statuses after reopen = %v / %v, want first completed, next unfinished", completed.CompletedAt, next.CompletedAt)
	}
	for _, task := range tasks {
		if task.RepeatRule != "FREQ=DAILY;INTERVAL=2" {
			t.Errorf("task planned %s repeat_rule = %q after reopen", task.PlannedDate, task.RepeatRule)
		}
		if task.SeriesID != first.SeriesID {
			t.Errorf("task planned %s series_id = %q after reopen, want %q", task.PlannedDate, task.SeriesID, first.SeriesID)
		}
	}
}

func (f *fixture) storedTask(id string) core.Task {
	f.t.Helper()
	task, err := f.store.GetTask(f.t.Context(), id)
	if err != nil {
		f.t.Fatalf("get task %s: %v", id, err)
	}
	return task
}
