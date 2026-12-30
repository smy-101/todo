package core_test

import (
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"todo/core"
	"todo/store"
)

func floatPtr(v float64) *float64 { return &v }

const goalEpsilon = 1e-9

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < goalEpsilon
}

func (f *fixture) createGoal(in core.NewGoal) core.Goal {
	f.t.Helper()
	if in.Title == "" {
		in.Title = "目标"
	}
	if in.TargetMonth == "" {
		in.TargetMonth = "2026-12"
	}
	goal, err := f.svc.CreateGoal(f.t.Context(), in)
	if err != nil {
		f.t.Fatalf("create goal %q: %v", in.Title, err)
	}
	return goal
}

func (f *fixture) createProjectInGoal(title, goalID string) core.Project {
	f.t.Helper()
	project, err := f.svc.CreateProject(f.t.Context(), core.NewProject{Title: title, GoalID: goalID})
	if err != nil {
		f.t.Fatalf("create project %q in goal %s: %v", title, goalID, err)
	}
	return project
}

func TestCreateUpdateGoalFieldsAndPersistence(t *testing.T) {
	f := newFixture(t)
	goal := f.createGoal(core.NewGoal{
		Title:          "  今年跑 500 公里  ",
		Notes:          "每周三次",
		TargetMonth:    "2026-12",
		TargetValue:    floatPtr(500),
		Unit:           " km ",
		CheckinCadence: core.CheckinMonthly,
	})
	if !isUUID(goal.ID) {
		t.Errorf("goal id %q is not a UUID", goal.ID)
	}
	if goal.Title != "今年跑 500 公里" {
		t.Errorf("title = %q, want trimmed", goal.Title)
	}
	if goal.TargetMonth != "2026-12" || goal.Unit != "km" || goal.TargetValue == nil || *goal.TargetValue != 500 {
		t.Errorf("goal = %+v, want target 500 km in 2026-12", goal)
	}
	if goal.CheckinCadence != core.CheckinMonthly {
		t.Errorf("cadence = %q, want monthly", goal.CheckinCadence)
	}
	if goal.LastCheckinAt != nil || goal.ArchivedAt != nil || goal.Deleted {
		t.Errorf("fresh goal has unexpected state: %+v", goal)
	}
	if !goal.Equal(goal) {
		t.Error("goal not Equal to itself")
	}

	// Empty cadence defaults to monthly.
	f.advance(time.Minute)
	other := f.createGoal(core.NewGoal{Title: "默认节奏", TargetMonth: "2027-01"})
	if other.CheckinCadence != core.CheckinMonthly {
		t.Errorf("default cadence = %q, want monthly", other.CheckinCadence)
	}
	if other.TargetValue != nil {
		t.Errorf("unquantified goal target = %v, want nil", *other.TargetValue)
	}

	goals, err := f.svc.Goals(t.Context())
	if err != nil {
		t.Fatalf("list goals: %v", err)
	}
	if len(goals) != 2 || goals[0].ID != goal.ID || goals[1].ID != other.ID {
		t.Fatalf("goals = %+v, want oldest first", goals)
	}
	if archived, err := f.svc.ArchivedGoals(t.Context()); err != nil || len(archived) != 0 {
		t.Errorf("archived goals = %+v, err %v, want none", archived, err)
	}

	// Update every editable field.
	newTitle := "今年跑 600 公里"
	newMonth := "2027-03"
	newValue := 600.0
	newUnit := "公里"
	newCadence := core.CheckinQuarterly
	updated, err := f.svc.UpdateGoal(t.Context(), goal.ID, core.GoalPatch{
		Title:          &newTitle,
		TargetMonth:    &newMonth,
		TargetValue:    &newValue,
		Unit:           &newUnit,
		CheckinCadence: &newCadence,
	})
	if err != nil {
		t.Fatalf("update goal: %v", err)
	}
	if updated.Title != newTitle || updated.TargetMonth != newMonth ||
		updated.TargetValue == nil || *updated.TargetValue != newValue ||
		updated.Unit != newUnit || updated.CheckinCadence != newCadence {
		t.Errorf("updated goal = %+v", updated)
	}

	// Clear the target value and unit.
	empty := ""
	cleared, err := f.svc.UpdateGoal(t.Context(), goal.ID, core.GoalPatch{
		ClearTargetValue: true,
		Unit:             &empty,
	})
	if err != nil {
		t.Fatalf("clear target value: %v", err)
	}
	if cleared.TargetValue != nil || cleared.Quantified() || cleared.Unit != "" {
		t.Errorf("cleared goal = %+v, want no target value or unit", cleared)
	}

	// Set it back so persistence checks all fields.
	back := 750.5
	stored, err := f.svc.UpdateGoal(t.Context(), goal.ID, core.GoalPatch{TargetValue: &back})
	if err != nil {
		t.Fatalf("restore target value: %v", err)
	}
	if stored.TargetValue == nil || *stored.TargetValue != back {
		t.Fatalf("target value = %v, want %v", stored.TargetValue, back)
	}

	// Archive removes it from the active list and keeps it in archived.
	if _, err := f.svc.ArchiveGoal(t.Context(), goal.ID); err != nil {
		t.Fatalf("archive goal: %v", err)
	}
	active, err := f.svc.Goals(t.Context())
	if err != nil {
		t.Fatalf("list goals after archive: %v", err)
	}
	if got := []string{active[0].ID}; len(active) != 1 || got[0] != other.ID {
		t.Errorf("active goals after archive = %+v, want only %s", active, other.ID)
	}
	archived, err := f.svc.ArchivedGoals(t.Context())
	if err != nil {
		t.Fatalf("list archived goals: %v", err)
	}
	if len(archived) != 1 || archived[0].ID != goal.ID || archived[0].ArchivedAt == nil {
		t.Fatalf("archived goals = %+v, want %s with archived_at", archived, goal.ID)
	}
	if f.svc.GoalExpired(archived[0]) {
		t.Error("archived goal reported expired, want false")
	}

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
	loaded, err := svc.ArchivedGoals(t.Context())
	if err != nil {
		t.Fatalf("archived goals after reopen: %v", err)
	}
	if len(loaded) != 1 || loaded[0].ID != goal.ID {
		t.Fatalf("archived goals after reopen = %+v", loaded)
	}
	got := loaded[0]
	if got.Title != newTitle || got.TargetMonth != newMonth || got.Unit != "" ||
		got.CheckinCadence != newCadence || got.TargetValue == nil || *got.TargetValue != back {
		t.Errorf("goal after reopen = %+v, want persisted edits", got)
	}

	// Unarchive returns it to the active list.
	if _, err := svc.UnarchiveGoal(t.Context(), goal.ID); err != nil {
		t.Fatalf("unarchive goal: %v", err)
	}
	active, err = svc.Goals(t.Context())
	if err != nil {
		t.Fatalf("active goals after unarchive: %v", err)
	}
	if len(active) != 2 {
		t.Errorf("active goals after unarchive = %d, want 2", len(active))
	}
}

func TestGoalValidation(t *testing.T) {
	f := newFixture(t)

	if _, err := f.svc.CreateGoal(t.Context(), core.NewGoal{Title: "  ", TargetMonth: "2026-12"}); !errors.Is(err, core.ErrEmptyTitle) {
		t.Errorf("empty title err = %v, want ErrEmptyTitle", err)
	}
	for _, month := range []string{"", "2026-13", "2026-1", "2026/12", "2026-12-01", "abcd-ef"} {
		if _, err := f.svc.CreateGoal(t.Context(), core.NewGoal{Title: "目标", TargetMonth: month}); !errors.Is(err, core.ErrInvalidTargetMonth) {
			t.Errorf("target month %q err = %v, want ErrInvalidTargetMonth", month, err)
		}
	}
	if _, err := f.svc.CreateGoal(t.Context(), core.NewGoal{Title: "目标", TargetMonth: "2026-12", TargetValue: floatPtr(0)}); !errors.Is(err, core.ErrInvalidTargetValue) {
		t.Errorf("zero target err = %v, want ErrInvalidTargetValue", err)
	}
	if _, err := f.svc.CreateGoal(t.Context(), core.NewGoal{Title: "目标", TargetMonth: "2026-12", TargetValue: floatPtr(math.NaN())}); !errors.Is(err, core.ErrInvalidTargetValue) {
		t.Errorf("NaN target err = %v, want ErrInvalidTargetValue", err)
	}
	if _, err := f.svc.CreateGoal(t.Context(), core.NewGoal{Title: "目标", TargetMonth: "2026-12", CheckinCadence: "weekly"}); !errors.Is(err, core.ErrInvalidCheckinCadence) {
		t.Errorf("bad cadence err = %v, want ErrInvalidCheckinCadence", err)
	}

	goal := f.createGoal(core.NewGoal{Title: "有效目标", TargetMonth: "2026-12", TargetValue: floatPtr(10)})
	empty := " "
	if _, err := f.svc.UpdateGoal(t.Context(), goal.ID, core.GoalPatch{Title: &empty}); !errors.Is(err, core.ErrEmptyTitle) {
		t.Errorf("update empty title err = %v, want ErrEmptyTitle", err)
	}
	badMonth := "2026-99"
	if _, err := f.svc.UpdateGoal(t.Context(), goal.ID, core.GoalPatch{TargetMonth: &badMonth}); !errors.Is(err, core.ErrInvalidTargetMonth) {
		t.Errorf("update bad month err = %v, want ErrInvalidTargetMonth", err)
	}
	zero := 0.0
	if _, err := f.svc.UpdateGoal(t.Context(), goal.ID, core.GoalPatch{TargetValue: &zero}); !errors.Is(err, core.ErrInvalidTargetValue) {
		t.Errorf("update zero target err = %v, want ErrInvalidTargetValue", err)
	}
	badCadence := core.CheckinCadence("daily")
	if _, err := f.svc.UpdateGoal(t.Context(), goal.ID, core.GoalPatch{CheckinCadence: &badCadence}); !errors.Is(err, core.ErrInvalidCheckinCadence) {
		t.Errorf("update bad cadence err = %v, want ErrInvalidCheckinCadence", err)
	}
	if _, err := f.svc.UpdateGoal(t.Context(), "missing", core.GoalPatch{}); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("update missing goal err = %v, want ErrNotFound", err)
	}
	if _, err := f.svc.AddGoalLog(t.Context(), "missing", 1, ""); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("log missing goal err = %v, want ErrNotFound", err)
	}
	if _, err := f.svc.AddGoalLog(t.Context(), goal.ID, math.Inf(1), ""); !errors.Is(err, core.ErrInvalidGoalValue) {
		t.Errorf("non-finite goal log err = %v, want ErrInvalidGoalValue", err)
	}

	if core.CheckinMonthly.Label() != "每月" || core.CheckinQuarterly.Label() != "每季" {
		t.Errorf("cadence labels = %q / %q, want 每月 / 每季", core.CheckinMonthly.Label(), core.CheckinQuarterly.Label())
	}
	if parsed, err := core.ParseCheckinCadence("quarterly"); err != nil || parsed != core.CheckinQuarterly {
		t.Errorf("ParseCheckinCadence(quarterly) = %q, %v", parsed, err)
	}
	if _, err := core.ParseCheckinCadence("weekly"); !errors.Is(err, core.ErrInvalidCheckinCadence) {
		t.Errorf("ParseCheckinCadence(weekly) err = %v, want ErrInvalidCheckinCadence", err)
	}
}

func TestGoalProgressSumsLogsAllowsNegativeAndTracksTargetChanges(t *testing.T) {
	f := newFixture(t)
	goal := f.createGoal(core.NewGoal{
		Title:       "今年跑 10 公里",
		TargetMonth: "2026-12",
		TargetValue: floatPtr(10),
		Unit:        "km",
	})

	first, err := f.svc.AddGoalLog(t.Context(), goal.ID, 5, "跑了 5 km")
	if err != nil {
		t.Fatalf("add first log: %v", err)
	}
	f.advance(time.Minute)
	second, err := f.svc.AddGoalLog(t.Context(), goal.ID, -2, "减量")
	if err != nil {
		t.Fatalf("add negative log: %v", err)
	}
	f.advance(time.Minute)
	third, err := f.svc.AddGoalLog(t.Context(), goal.ID, 3.5, "")
	if err != nil {
		t.Fatalf("add third log: %v", err)
	}

	logs, err := f.svc.GoalLogs(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("list logs: %v", err)
	}
	if len(logs) != 3 {
		t.Fatalf("logs = %d, want 3", len(logs))
	}
	if got, want := []string{logs[0].ID, logs[1].ID, logs[2].ID}, []string{third.ID, second.ID, first.ID}; !slices.Equal(got, want) {
		t.Errorf("logs order = %v, want newest first %v", got, want)
	}
	if logs[0].Notes != "" || logs[2].Notes != "跑了 5 km" || logs[1].Value != -2 || !logs[2].LoggedAt.Equal(f.now.Add(-2*time.Minute)) {
		t.Errorf("stored logs = %+v", logs)
	}

	progress, err := f.svc.GoalProgress(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("goal progress: %v", err)
	}
	if !almostEqual(progress.Sum, 6.5) {
		t.Errorf("sum = %v, want 6.5", progress.Sum)
	}
	if progress.LogCount != 3 {
		t.Errorf("log count = %d, want 3", progress.LogCount)
	}
	if progress.Target == nil || *progress.Target != 10 || !almostEqual(progress.Fraction, 0.65) {
		t.Errorf("progress target/fraction = %v/%v, want 10/0.65", progress.Target, progress.Fraction)
	}
	if !progress.Equal(progress) {
		t.Error("progress not Equal to itself")
	}

	// Deleting one log removes its value from the sum.
	if _, err := f.svc.DeleteGoalLog(t.Context(), second.ID); err != nil {
		t.Fatalf("delete log: %v", err)
	}
	progress, err = f.svc.GoalProgress(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("goal progress after delete: %v", err)
	}
	if !almostEqual(progress.Sum, 8.5) || progress.LogCount != 2 || !almostEqual(progress.Fraction, 0.85) {
		t.Errorf("progress after delete = sum %v count %d fraction %v, want 8.5/2/0.85", progress.Sum, progress.LogCount, progress.Fraction)
	}
	// Deleting an already deleted log is a no-op.
	if _, err := f.svc.DeleteGoalLog(t.Context(), second.ID); err != nil {
		t.Fatalf("delete log twice: %v", err)
	}
	liveLogs, err := f.svc.GoalLogs(t.Context(), goal.ID)
	if err != nil || len(liveLogs) != 2 {
		t.Errorf("live logs after duplicate delete = %d, err %v, want 2", len(liveLogs), err)
	}

	// Changing the target value immediately changes the ratio.
	target := 20.0
	if _, err := f.svc.UpdateGoal(t.Context(), goal.ID, core.GoalPatch{TargetValue: &target}); err != nil {
		t.Fatalf("change target: %v", err)
	}
	progress, err = f.svc.GoalProgress(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("goal progress after target change: %v", err)
	}
	if progress.Target == nil || *progress.Target != 20 || !almostEqual(progress.Fraction, 0.425) {
		t.Errorf("progress after target change = %+v, want target 20 fraction 0.425", progress)
	}

	// Clearing the target value leaves only the sum.
	if _, err := f.svc.UpdateGoal(t.Context(), goal.ID, core.GoalPatch{ClearTargetValue: true}); err != nil {
		t.Fatalf("clear target: %v", err)
	}
	progress, err = f.svc.GoalProgress(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("goal progress after clear target: %v", err)
	}
	if progress.Target != nil || progress.Fraction != 0 || !almostEqual(progress.Sum, 8.5) {
		t.Errorf("progress after clear target = %+v, want sum 8.5 with no target", progress)
	}

	// Negative totals are kept as negative ratios (weight-style goals).
	weight := f.createGoal(core.NewGoal{
		Title:       "减重",
		TargetMonth: "2026-12",
		TargetValue: floatPtr(5),
		Unit:        "kg",
	})
	if _, err := f.svc.AddGoalLog(t.Context(), weight.ID, -2, ""); err != nil {
		t.Fatalf("add negative log to weight goal: %v", err)
	}
	progress, err = f.svc.GoalProgress(t.Context(), weight.ID)
	if err != nil {
		t.Fatalf("weight progress: %v", err)
	}
	if !almostEqual(progress.Sum, -2) || !almostEqual(progress.Fraction, -0.4) {
		t.Errorf("weight progress sum/fraction = %v/%v, want -2/-0.4", progress.Sum, progress.Fraction)
	}
}

func TestParseGoalLogAndLogGoalText(t *testing.T) {
	cases := []struct {
		in    string
		value float64
		notes string
		bad   bool
	}{
		{in: "+5", value: 5},
		{in: "-0.5", value: -0.5},
		{in: " 10 ", value: 10},
		{in: "跑了 5 km", value: 5, notes: "跑了 5 km"},
		{in: "-0.5 kg", value: -0.5, notes: "-0.5 kg"},
		{in: "今天跑了5km", value: 5, notes: "今天跑了5km"},
		{in: "", bad: true},
		{in: "跑了", bad: true},
	}
	for _, tc := range cases {
		draft, err := core.ParseGoalLog(tc.in)
		if tc.bad {
			if !errors.Is(err, core.ErrInvalidGoalLogInput) {
				t.Errorf("ParseGoalLog(%q) err = %v, want ErrInvalidGoalLogInput", tc.in, err)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseGoalLog(%q) err = %v", tc.in, err)
			continue
		}
		if !almostEqual(draft.Value, tc.value) || draft.Notes != tc.notes {
			t.Errorf("ParseGoalLog(%q) = %+v, want value %v notes %q", tc.in, draft, tc.value, tc.notes)
		}
	}

	f := newFixture(t)
	goal := f.createGoal(core.NewGoal{Title: "跑步", TargetMonth: "2026-12", TargetValue: floatPtr(100), Unit: "km"})
	log, err := f.svc.LogGoalText(t.Context(), goal.ID, "跑了 5 km")
	if err != nil {
		t.Fatalf("log goal text: %v", err)
	}
	if log.Value != 5 || log.Notes != "跑了 5 km" || log.GoalID != goal.ID {
		t.Errorf("logged = %+v", log)
	}
	if !log.LoggedAt.Equal(f.now) {
		t.Errorf("logged_at = %v, want %v", log.LoggedAt, f.now)
	}
	if _, err := f.svc.LogGoalText(t.Context(), goal.ID, "没有数字"); !errors.Is(err, core.ErrInvalidGoalLogInput) {
		t.Errorf("log goal text without number err = %v, want ErrInvalidGoalLogInput", err)
	}
}

func TestGoalExpiredAndArchiveWithFixedClock(t *testing.T) {
	f := newFixture(t) // 2026-12-29
	past := f.createGoal(core.NewGoal{Title: "上个月", TargetMonth: "2026-11"})
	current := f.createGoal(core.NewGoal{Title: "这个月", TargetMonth: "2026-12"})
	future := f.createGoal(core.NewGoal{Title: "明年", TargetMonth: "2027-01"})

	if !f.svc.GoalExpired(past) {
		t.Error("goal targeting last month should be expired")
	}
	if f.svc.GoalExpired(current) {
		t.Error("goal targeting the current month should not be expired")
	}
	if f.svc.GoalExpired(future) {
		t.Error("goal targeting a future month should not be expired")
	}

	// An expired Goal stays active and is never completed or deleted on its
	// own.
	goals, err := f.svc.Goals(t.Context())
	if err != nil {
		t.Fatalf("list goals: %v", err)
	}
	if len(goals) != 3 {
		t.Errorf("goals = %d, want all 3 still active", len(goals))
	}

	// Next month the current goal becomes expired too, across the year.
	f.now = time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC)
	if !f.svc.GoalExpired(current) {
		t.Error("goal targeting 2026-12 should be expired in 2027-01")
	}
	if f.svc.GoalExpired(future) {
		t.Error("goal targeting 2027-01 should not be expired in 2027-01")
	}

	// Archiving removes a Goal from the active list and keeps it archived.
	if _, err := f.svc.ArchiveGoal(t.Context(), past.ID); err != nil {
		t.Fatalf("archive past goal: %v", err)
	}
	active, err := f.svc.Goals(t.Context())
	if err != nil {
		t.Fatalf("list goals after archive: %v", err)
	}
	for _, goal := range active {
		if goal.ID == past.ID {
			t.Error("archived goal still in active list")
		}
	}
	archived, err := f.svc.ArchivedGoals(t.Context())
	if err != nil {
		t.Fatalf("list archived goals: %v", err)
	}
	if len(archived) != 1 || archived[0].ID != past.ID {
		t.Errorf("archived goals = %+v, want only past goal", archived)
	}
	if f.svc.GoalExpired(archived[0]) {
		t.Error("archived goal should not be marked expired")
	}
}

func TestGoalCheckInMonthlyAndQuarterlyAcrossMonthsAndYears(t *testing.T) {
	f := newFixture(t) // 2026-12-29 09:00 UTC
	monthly := f.createGoal(core.NewGoal{Title: "月度回顾", TargetMonth: "2027-12", CheckinCadence: core.CheckinMonthly})
	quarterly := f.createGoal(core.NewGoal{Title: "季度回顾", TargetMonth: "2027-12", CheckinCadence: core.CheckinQuarterly})

	if f.svc.GoalCheckInDue(monthly) || f.svc.GoalCheckInDue(quarterly) {
		t.Fatal("fresh goals should not be due for Check-in")
	}
	if due, err := f.svc.DueCheckIns(t.Context()); err != nil || len(due) != 0 {
		t.Fatalf("due check-ins = %+v, err %v, want none", due, err)
	}

	// One month after creation: monthly is due, quarterly is not.
	f.now = time.Date(2027, 1, 29, 8, 59, 0, 0, time.UTC)
	if f.svc.GoalCheckInDue(monthly) {
		t.Error("monthly goal due one minute early")
	}
	f.now = time.Date(2027, 1, 29, 9, 0, 0, 0, time.UTC)
	if !f.svc.GoalCheckInDue(monthly) {
		t.Error("monthly goal not due one month after creation")
	}
	if f.svc.GoalCheckInDue(quarterly) {
		t.Error("quarterly goal due after only one month")
	}
	due, err := f.svc.DueCheckIns(t.Context())
	if err != nil {
		t.Fatalf("due check-ins: %v", err)
	}
	if len(due) != 1 || due[0].ID != monthly.ID {
		t.Fatalf("due check-ins = %+v, want only monthly goal", due)
	}

	// Recording an explicit Check-in clears the due state and restarts the
	// cadence; the next month-end clamps (Jan 29 + 1 month = Feb 28).
	checked, err := f.svc.CheckInGoal(t.Context(), monthly.ID)
	if err != nil {
		t.Fatalf("check in goal: %v", err)
	}
	if checked.LastCheckinAt == nil || !checked.LastCheckinAt.Equal(f.now) {
		t.Fatalf("last_checkin_at = %v, want %v", checked.LastCheckinAt, f.now)
	}
	if f.svc.GoalCheckInDue(checked) {
		t.Error("goal still due right after Check-in")
	}
	f.now = time.Date(2027, 2, 28, 8, 59, 0, 0, time.UTC)
	if f.svc.GoalCheckInDue(checked) {
		t.Error("monthly goal due one minute before the clamped month anniversary")
	}
	f.now = time.Date(2027, 2, 28, 9, 0, 0, 0, time.UTC)
	if !f.svc.GoalCheckInDue(checked) {
		t.Error("monthly goal not due a month after its last Check-in")
	}

	// Logging a Goal Log counts as a Check-in.
	if _, err := f.svc.AddGoalLog(t.Context(), monthly.ID, 1, "记一笔也算 Check-in"); err != nil {
		t.Fatalf("add goal log: %v", err)
	}
	due, err = f.svc.DueCheckIns(t.Context())
	if err != nil {
		t.Fatalf("due check-ins after log: %v", err)
	}
	if len(due) != 0 {
		t.Errorf("due check-ins after log = %+v, want none", due)
	}
	f.now = time.Date(2027, 3, 28, 9, 0, 0, 0, time.UTC)
	due, err = f.svc.DueCheckIns(t.Context())
	if err != nil {
		t.Fatalf("due check-ins after a month: %v", err)
	}
	if len(due) != 1 || due[0].ID != monthly.ID {
		t.Errorf("due check-ins one month after a Goal Log = %+v, want monthly goal", due)
	}

	// Quarterly is due three months after creation: Dec 29 -> Mar 29.
	f.now = time.Date(2027, 3, 29, 8, 59, 0, 0, time.UTC)
	if f.svc.GoalCheckInDue(quarterly) {
		t.Error("quarterly goal due one minute early")
	}
	f.now = time.Date(2027, 3, 29, 9, 0, 0, 0, time.UTC)
	if !f.svc.GoalCheckInDue(quarterly) {
		t.Error("quarterly goal not due three months after creation")
	}
	checkedQuarterly, err := f.svc.CheckInGoal(t.Context(), quarterly.ID)
	if err != nil {
		t.Fatalf("check in quarterly goal: %v", err)
	}
	f.now = time.Date(2027, 6, 28, 9, 0, 0, 0, time.UTC)
	if f.svc.GoalCheckInDue(checkedQuarterly) {
		t.Error("quarterly goal due before three months passed")
	}
	f.now = time.Date(2027, 6, 29, 9, 0, 0, 0, time.UTC)
	if !f.svc.GoalCheckInDue(checkedQuarterly) {
		t.Error("quarterly goal not due three months after Check-in")
	}

	// Year-end crossing: Nov 30 + 1 month = Dec 30; Dec 30 + 1 month = Jan 30.
	f.now = time.Date(2026, 11, 30, 9, 0, 0, 0, time.UTC)
	crossYear := f.createGoal(core.NewGoal{Title: "跨年", TargetMonth: "2027-06", CheckinCadence: core.CheckinMonthly})
	f.now = time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	if !f.svc.GoalCheckInDue(crossYear) {
		t.Error("monthly goal not due crossing into December")
	}
	checkedCrossYear, err := f.svc.CheckInGoal(t.Context(), crossYear.ID)
	if err != nil {
		t.Fatalf("check in cross-year goal: %v", err)
	}
	f.now = time.Date(2027, 1, 30, 9, 0, 0, 0, time.UTC)
	if !f.svc.GoalCheckInDue(checkedCrossYear) {
		t.Error("monthly goal not due crossing into the next year")
	}

	// The anchor day clamps to the end of a short month: Jan 31 -> Feb 28.
	f.now = time.Date(2027, 1, 31, 9, 0, 0, 0, time.UTC)
	clamped := f.createGoal(core.NewGoal{Title: "月末", TargetMonth: "2027-12", CheckinCadence: core.CheckinMonthly})
	f.now = time.Date(2027, 2, 28, 9, 0, 0, 0, time.UTC)
	if !f.svc.GoalCheckInDue(clamped) {
		t.Error("month-end goal not due on the last day of February")
	}

	// Archived and deleted Goals are never due.
	if _, err := f.svc.ArchiveGoal(t.Context(), monthly.ID); err != nil {
		t.Fatalf("archive monthly: %v", err)
	}
	due, err = f.svc.DueCheckIns(t.Context())
	if err != nil {
		t.Fatalf("due check-ins after archive: %v", err)
	}
	for _, goal := range due {
		if goal.ID == monthly.ID {
			t.Error("archived goal appeared in DueCheckIns")
		}
	}
}

func TestGoalChildProgressProjectsTasksAndMovingOut(t *testing.T) {
	f := newFixture(t)
	goal := f.createGoal(core.NewGoal{Title: "今年读书", TargetMonth: "2026-12", TargetValue: floatPtr(12), Unit: "本"})
	otherGoal := f.createGoal(core.NewGoal{Title: "另一个目标", TargetMonth: "2026-12"})

	direct := f.createTaskIn(core.TaskParent{Type: core.ParentGoal, ID: goal.ID}, "读第一本")
	subtask := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: direct.ID}, "写读书笔记")
	project := f.createProjectInGoal("读书计划", goal.ID)
	inProject := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "项目里的任务")

	// A Task under a Goal leaves Inbox and is classified (Anytime when
	// dateless).
	inbox, err := f.svc.Inbox(t.Context())
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	if len(inbox) != 0 {
		t.Errorf("inbox = %v, want empty (goal tasks are classified)", taskIDs(inbox))
	}
	anytime, err := f.svc.Anytime(t.Context())
	if err != nil {
		t.Fatalf("anytime: %v", err)
	}
	if !slices.Contains(taskIDs(anytime), direct.ID) {
		t.Errorf("anytime = %v, want goal task %s", taskIDs(anytime), direct.ID)
	}

	if got, ok, err := f.svc.GoalForTask(t.Context(), direct.ID); err != nil || !ok || got.ID != goal.ID {
		t.Errorf("GoalForTask(direct) = %+v, %v, %v, want %s", got, ok, err, goal.ID)
	}
	if got, ok, err := f.svc.GoalForTask(t.Context(), subtask.ID); err != nil || !ok || got.ID != goal.ID {
		t.Errorf("GoalForTask(subtask) = %+v, %v, %v, want %s", got, ok, err, goal.ID)
	}
	if got, ok, err := f.svc.GoalForTask(t.Context(), inProject.ID); err != nil || !ok || got.ID != goal.ID {
		t.Errorf("GoalForTask(project task) = %+v, %v, %v, want %s", got, ok, err, goal.ID)
	}

	progress, err := f.svc.GoalProgress(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("goal progress: %v", err)
	}
	if progress.TaskTotal != 2 || progress.TaskCompleted != 0 {
		t.Errorf("task totals = %d/%d, want 0/2 completed", progress.TaskCompleted, progress.TaskTotal)
	}
	if progress.ProjectTotal != 1 || progress.ProjectCompleted != 0 {
		t.Errorf("project totals = %d/%d, want 0/1 completed", progress.ProjectCompleted, progress.ProjectTotal)
	}
	if progress.TotalChildren != 3 || progress.CompletedChildren != 0 || progress.ChildFraction != 0 {
		t.Errorf("child progress = %d/%d (%v), want 0/3", progress.CompletedChildren, progress.TotalChildren, progress.ChildFraction)
	}

	// Completing a Goal child Task updates the ratio.
	if _, err := f.svc.CompleteTask(t.Context(), direct.ID); err != nil {
		t.Fatalf("complete direct task: %v", err)
	}
	progress, err = f.svc.GoalProgress(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("goal progress after task complete: %v", err)
	}
	if progress.TaskCompleted != 1 || progress.CompletedChildren != 1 || !almostEqual(progress.ChildFraction, 1.0/3.0) {
		t.Errorf("child progress after task complete = %d/%d (%v), want 1/3", progress.CompletedChildren, progress.TotalChildren, progress.ChildFraction)
	}

	// Completing the assigned Project updates the ratio.
	if _, err := f.svc.CompleteProject(t.Context(), project.ID); err != nil {
		t.Fatalf("complete project: %v", err)
	}
	progress, err = f.svc.GoalProgress(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("goal progress after project complete: %v", err)
	}
	if progress.ProjectCompleted != 1 || progress.CompletedChildren != 2 || !almostEqual(progress.ChildFraction, 2.0/3.0) {
		t.Errorf("child progress after project complete = %d/%d (%v), want 2/3", progress.CompletedChildren, progress.TotalChildren, progress.ChildFraction)
	}

	// Moving the completed direct Task (and with it its Subtask) out of the
	// Goal removes both from the child ratio.
	if _, err := f.svc.MoveTask(t.Context(), direct.ID, core.TaskParent{}); err != nil {
		t.Fatalf("move task out of goal: %v", err)
	}
	progress, err = f.svc.GoalProgress(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("goal progress after move out: %v", err)
	}
	if progress.TaskTotal != 0 || progress.TaskCompleted != 0 || progress.ProjectTotal != 1 || progress.ProjectCompleted != 1 || progress.TotalChildren != 1 {
		t.Errorf("progress after moving task out = %+v, want only the completed project", progress)
	}
	if progress.ChildFraction != 1 {
		t.Errorf("child fraction after move out = %v, want 1", progress.ChildFraction)
	}
	tasks, err := f.svc.GoalTasks(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("goal tasks after move out: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("goal tasks after move out = %v, want none", taskIDs(tasks))
	}
	// The Task is back in the Inbox, and its Subtask with it: the Inbox
	// lists a Task's Subtasks under it, as a Project does.
	inbox, err = f.svc.InboxWithCompleted(t.Context())
	if err != nil {
		t.Fatalf("inbox after move out: %v", err)
	}
	if got, want := taskIDs(inbox), []string{direct.ID, subtask.ID}; !slices.Equal(got, want) {
		t.Errorf("inbox after moving goal task out = %v, want %s back in Inbox with its subtask %s", got, direct.ID, subtask.ID)
	}

	// Creating the Project with the other Goal puts it there and not here.
	otherProject := f.createProjectInGoal("另一个项目", otherGoal.ID)
	if _, err := f.svc.UpdateProject(t.Context(), otherProject.ID, core.ProjectPatch{}); err != nil {
		t.Fatalf("no-op update project: %v", err)
	}
	otherProgress, err := f.svc.GoalProgress(t.Context(), otherGoal.ID)
	if err != nil {
		t.Fatalf("other goal progress: %v", err)
	}
	if otherProgress.ProjectTotal != 1 || otherProgress.ProjectCompleted != 0 {
		t.Errorf("other goal project progress = %+v, want 0/1", otherProgress)
	}

	// Reassigning the first Project to the other Goal updates both Goals.
	moveGoal := otherGoal.ID
	if _, err := f.svc.UpdateProject(t.Context(), project.ID, core.ProjectPatch{GoalID: &moveGoal}); err != nil {
		t.Fatalf("move project to other goal: %v", err)
	}
	progress, err = f.svc.GoalProgress(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("goal progress after project moved away: %v", err)
	}
	if progress.ProjectTotal != 0 || progress.TotalChildren != 0 || progress.ChildFraction != 0 {
		t.Errorf("progress after project moved away = %+v, want no children", progress)
	}
	otherProgress, err = f.svc.GoalProgress(t.Context(), otherGoal.ID)
	if err != nil {
		t.Fatalf("other goal progress after project moved in: %v", err)
	}
	if otherProgress.ProjectTotal != 2 || otherProgress.ProjectCompleted != 1 {
		t.Errorf("other goal progress after move = %+v, want 1/2 projects completed", otherProgress)
	}

	// Clearing the Project's Goal removes it.
	clear := ""
	if _, err := f.svc.UpdateProject(t.Context(), project.ID, core.ProjectPatch{GoalID: &clear}); err != nil {
		t.Fatalf("clear project goal: %v", err)
	}
	otherProgress, err = f.svc.GoalProgress(t.Context(), otherGoal.ID)
	if err != nil {
		t.Fatalf("other goal progress after clearing: %v", err)
	}
	if otherProgress.ProjectTotal != 1 {
		t.Errorf("other goal projects after clear = %d, want 1", otherProgress.ProjectTotal)
	}
	if _, ok, err := f.svc.GoalForTask(t.Context(), inProject.ID); err != nil || ok {
		t.Errorf("GoalForTask(project task after clear) = ok %v, err %v, want none", ok, err)
	}

	// Validation: missing Goal for Task parent and Project GoalID.
	if _, err := f.svc.CreateTask(t.Context(), core.NewTask{Title: "坏父级", ParentType: core.ParentGoal, ParentID: "missing"}); !errors.Is(err, core.ErrInvalidParent) {
		t.Errorf("create task under missing goal err = %v, want ErrInvalidParent", err)
	}
	if _, err := f.svc.CreateProject(t.Context(), core.NewProject{Title: "坏项目", GoalID: "missing"}); !errors.Is(err, core.ErrInvalidGoal) {
		t.Errorf("create project with missing goal err = %v, want ErrInvalidGoal", err)
	}
	if _, err := f.svc.UpdateProject(t.Context(), project.ID, core.ProjectPatch{GoalID: &moveGoal}); err != nil {
		t.Fatalf("move project back: %v", err)
	}
	if _, err := f.svc.UpdateProject(t.Context(), project.ID, core.ProjectPatch{GoalID: &moveGoal}); err != nil {
		t.Fatalf("no-op move project: %v", err)
	}
	missing := "missing"
	if _, err := f.svc.UpdateProject(t.Context(), project.ID, core.ProjectPatch{GoalID: &missing}); !errors.Is(err, core.ErrInvalidGoal) {
		t.Errorf("update project with missing goal err = %v, want ErrInvalidGoal", err)
	}
}

func TestGoalSoftDeleteRestoreAndPurge(t *testing.T) {
	f := newFixture(t)
	goal := f.createGoal(core.NewGoal{Title: "会被删除", TargetMonth: "2026-12", TargetValue: floatPtr(10)})
	log, err := f.svc.AddGoalLog(t.Context(), goal.ID, 4, "记一笔")
	if err != nil {
		t.Fatalf("add log: %v", err)
	}

	deleted, err := f.svc.DeleteGoal(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("delete goal: %v", err)
	}
	if !deleted.Deleted || deleted.DeletedAt == nil {
		t.Fatalf("deleted goal = %+v, want deleted_at", deleted)
	}
	if goals, err := f.svc.Goals(t.Context()); err != nil || len(goals) != 0 {
		t.Errorf("active goals after delete = %+v, err %v, want none", goals, err)
	}
	if logs, err := f.svc.GoalLogs(t.Context(), goal.ID); err != nil || len(logs) != 0 {
		t.Errorf("live logs after goal delete = %+v, err %v, want none", logs, err)
	}
	// Deleting again keeps the original deletion time.
	f.advance(time.Minute)
	again, err := f.svc.DeleteGoal(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("delete goal again: %v", err)
	}
	if again.DeletedAt == nil || !again.DeletedAt.Equal(*deleted.DeletedAt) {
		t.Errorf("deleted_at after second delete = %v, want %v", again.DeletedAt, deleted.DeletedAt)
	}
	if err := f.svc.PurgeGoal(t.Context(), goal.ID); !errors.Is(err, core.ErrPurgeTooEarly) {
		t.Errorf("purge before 30 days err = %v, want ErrPurgeTooEarly", err)
	}

	restored, err := f.svc.RestoreGoal(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("restore goal: %v", err)
	}
	if restored.Deleted || restored.DeletedAt != nil {
		t.Errorf("restored goal = %+v, want live", restored)
	}
	logs, err := f.svc.GoalLogs(t.Context(), goal.ID)
	if err != nil || len(logs) != 1 || logs[0].ID != log.ID {
		t.Fatalf("logs after restore = %+v, err %v, want original log", logs, err)
	}
	progress, err := f.svc.GoalProgress(t.Context(), goal.ID)
	if err != nil || !almostEqual(progress.Sum, 4) {
		t.Errorf("progress after restore = %+v, err %v, want sum 4", progress, err)
	}

	if _, err := f.svc.DeleteGoal(t.Context(), goal.ID); err != nil {
		t.Fatalf("delete goal again: %v", err)
	}
	f.advance(trashRetentionTest)
	if err := f.svc.PurgeGoal(t.Context(), goal.ID); err != nil {
		t.Fatalf("purge goal after 30 days: %v", err)
	}
	if logs, err := f.svc.GoalLogs(t.Context(), goal.ID); err != nil || len(logs) != 0 {
		t.Errorf("logs after purge = %+v, err %v, want none", logs, err)
	}
	if _, err := f.store.GetGoal(t.Context(), goal.ID); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("get purged goal err = %v, want ErrNotFound", err)
	}
	if err := f.svc.PurgeGoal(t.Context(), "missing"); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("purge missing goal err = %v, want ErrNotFound", err)
	}
	if err := f.svc.PurgeGoal(t.Context(), goal.ID); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("purge purged goal err = %v, want ErrNotFound", err)
	}
}

// trashRetentionTest mirrors core's 30 day Trash retention for Goal purges.
const trashRetentionTest = 30 * 24 * time.Hour

func TestGoalWritesLeaveOutboxRows(t *testing.T) {
	f := newFixture(t)
	goal := f.createGoal(core.NewGoal{Title: "审计目标", TargetMonth: "2026-12", TargetValue: floatPtr(10)})
	log, err := f.svc.AddGoalLog(t.Context(), goal.ID, 2, "")
	if err != nil {
		t.Fatalf("add log: %v", err)
	}
	if _, err := f.svc.DeleteGoalLog(t.Context(), log.ID); err != nil {
		t.Fatalf("delete log: %v", err)
	}

	db := openInspect(t, f.dbPath)
	rows, err := db.Query(`SELECT entity_type, entity_id, op FROM outbox ORDER BY seq`)
	if err != nil {
		t.Fatalf("query outbox: %v", err)
	}
	defer rows.Close()
	type entry struct{ entityType, entityID, op string }
	var got []entry
	for rows.Next() {
		var e entry
		if err := rows.Scan(&e.entityType, &e.entityID, &e.op); err != nil {
			t.Fatalf("scan outbox: %v", err)
		}
		got = append(got, e)
	}
	want := []entry{
		{"goal", goal.ID, "create"},
		{"goal_log", log.ID, "create"},
		{"goal", goal.ID, "update"},
		{"goal_log", log.ID, "delete"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("outbox = %+v, want %+v", got, want)
	}
}
