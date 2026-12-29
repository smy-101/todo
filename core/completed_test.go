package core_test

import (
	"slices"
	"testing"
	"time"

	"todo/core"
)

func (f *fixture) completeAt(at time.Time, title string) core.Task {
	f.t.Helper()
	f.now = at
	task := f.createTask(title)
	completed, err := f.svc.CompleteTask(f.t.Context(), task.ID)
	if err != nil {
		f.t.Fatalf("complete task %q: %v", title, err)
	}
	return completed
}

func sectionTasks(t *testing.T, sections []core.TaskSection) map[string][]string {
	t.Helper()
	out := make(map[string][]string, len(sections))
	for _, section := range sections {
		out[section.Start] = taskIDs(section.Tasks)
	}
	return out
}

func TestCompletedByWeekGroupsByCompletionWeekAcrossYear(t *testing.T) {
	f := newFixture(t)

	dec22 := f.completeAt(time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC), "十二月二十二")
	dec30 := f.completeAt(time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC), "十二月三十")
	jan1 := f.completeAt(time.Date(2027, 1, 1, 8, 0, 0, 0, time.UTC), "一月一日")
	jan5 := f.completeAt(time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC), "一月五日")
	f.now = time.Date(2027, 1, 6, 9, 0, 0, 0, time.UTC)

	sections, err := f.svc.CompletedByWeek(t.Context())
	if err != nil {
		t.Fatalf("completed by week: %v", err)
	}
	if len(sections) != 3 {
		t.Fatalf("sections = %+v, want 3 weeks (empty weeks omitted)", sections)
	}
	// Most recent week first.
	if sections[0].Start != "2027-01-04" || sections[0].End != "2027-01-10" {
		t.Errorf("first section = %s–%s, want 2027-01-04–2027-01-10", sections[0].Start, sections[0].End)
	}
	if sections[1].Start != "2026-12-28" || sections[1].End != "2027-01-03" {
		t.Errorf("cross-year section = %s–%s, want 2026-12-28–2027-01-03", sections[1].Start, sections[1].End)
	}
	if sections[2].Start != "2026-12-21" || sections[2].End != "2026-12-27" {
		t.Errorf("third section = %s–%s, want 2026-12-21–2026-12-27", sections[2].Start, sections[2].End)
	}
	want := map[string][]string{
		"2027-01-04": {jan5.ID},
		"2026-12-28": {jan1.ID, dec30.ID}, // most recently completed first within the week
		"2026-12-21": {dec22.ID},
	}
	if got := sectionTasks(t, sections); !equalSectionTasks(got, want) {
		t.Errorf("sections = %v, want %v", got, want)
	}
}

func TestCompletedByWeekFollowsWeekStartAndExcludesDeleted(t *testing.T) {
	f := newFixture(t)
	sunday := f.completeAt(time.Date(2027, 1, 3, 10, 0, 0, 0, time.UTC), "周日完成")
	monday := f.completeAt(time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC), "周一完成")
	deleted := f.completeAt(time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC), "已删完成")
	if _, err := f.svc.DeleteTask(t.Context(), deleted.ID); err != nil {
		t.Fatalf("delete completed task: %v", err)
	}
	f.now = time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC)

	// Monday start: both 2026-12-28 and 2027-01-03 fall in the Dec 28–Jan 3 week.
	sections, err := f.svc.CompletedByWeek(t.Context())
	if err != nil {
		t.Fatalf("completed by week: %v", err)
	}
	if len(sections) != 1 || sections[0].Start != "2026-12-28" || sections[0].End != "2027-01-03" {
		t.Fatalf("monday-start sections = %+v, want one 2026-12-28–2027-01-03", sections)
	}
	if got := taskIDs(sections[0].Tasks); !slices.Equal(got, []string{sunday.ID, monday.ID}) {
		t.Errorf("monday-start tasks = %v, want [%s %s]; deleted excluded", got, sunday.ID, monday.ID)
	}

	// Sunday start splits Jan 3 into its own week and keeps Dec 28 in Dec 27–Jan 2.
	if _, err := f.svc.SetWeekStart(t.Context(), core.WeekStartSunday); err != nil {
		t.Fatalf("set week start: %v", err)
	}
	sections, err = f.svc.CompletedByWeek(t.Context())
	if err != nil {
		t.Fatalf("completed by week after week start: %v", err)
	}
	if len(sections) != 2 {
		t.Fatalf("sunday-start sections = %+v, want 2 weeks", sections)
	}
	if sections[0].Start != "2027-01-03" || sections[0].End != "2027-01-09" {
		t.Errorf("first sunday-start section = %s–%s, want 2027-01-03–2027-01-09", sections[0].Start, sections[0].End)
	}
	if sections[1].Start != "2026-12-27" || sections[1].End != "2027-01-02" {
		t.Errorf("second sunday-start section = %s–%s, want 2026-12-27–2027-01-02", sections[1].Start, sections[1].End)
	}
	want := map[string][]string{
		"2027-01-03": {sunday.ID},
		"2026-12-27": {monday.ID},
	}
	if got := sectionTasks(t, sections); !equalSectionTasks(got, want) {
		t.Errorf("sunday-start sections = %v, want %v", got, want)
	}
}

func equalSectionTasks(a, b map[string][]string) bool {
	if len(a) != len(b) {
		return false
	}
	for key, av := range a {
		if !slices.Equal(av, b[key]) {
			return false
		}
	}
	return true
}
