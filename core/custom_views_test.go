package core_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"todo/core"
	"todo/store"
)

// TestCustomRangeFiltersByFreeDatesInclusiveAndGroupsByDay: a custom view's
// date range is free, both ends are included, Tasks outside are left out and
// Overdue Tasks come first, matching This Week's filtering.
func TestCustomRangeFiltersByFreeDatesInclusiveAndGroupsByDay(t *testing.T) {
	f := newFixture(t)
	before := f.createDated("范围前", "2026-12-19", "")
	overdue := f.createDated("范围内逾期", "2026-12-28", "")
	start := f.createDated("范围首日", "2026-12-29", "")
	middle := f.createDated("范围中段", "2027-01-02", "")
	end := f.createDated("范围末日", "2027-01-05", "")
	after := f.createDated("范围后", "2027-01-06", "")
	completed := f.createDated("范围内已完成", "2027-01-02", "")
	if _, err := f.svc.CompleteTask(t.Context(), completed.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}

	sections, err := f.svc.CustomRange(t.Context(), "2026-12-20", "2027-01-05")
	if err != nil {
		t.Fatalf("custom range: %v", err)
	}
	if len(sections) != 4 {
		t.Fatalf("sections = %d, want overdue + 3 day sections: %+v", len(sections), sections)
	}
	assertSection(t, sections[0], "", "", true, []string{overdue.ID})
	assertSection(t, sections[1], "2026-12-29", "2026-12-29", false, []string{start.ID})
	assertSection(t, sections[2], "2027-01-02", "2027-01-02", false, []string{middle.ID})
	assertSection(t, sections[3], "2027-01-05", "2027-01-05", false, []string{end.ID})
	all := flattenTestSections(sections)
	if slices.Contains(taskIDs(all), before.ID) || slices.Contains(taskIDs(all), after.ID) {
		t.Errorf("out-of-range Tasks listed: %v", taskIDs(all))
	}
	if slices.Contains(taskIDs(all), completed.ID) {
		t.Errorf("CustomRange included a completed Task: %v", taskIDs(all))
	}

	withCompleted, err := f.svc.CustomRangeWithCompleted(t.Context(), "2026-12-20", "2027-01-05")
	if err != nil {
		t.Fatalf("custom range with completed: %v", err)
	}
	var middleSection *core.TaskSection
	for i := range withCompleted {
		if withCompleted[i].Start == "2027-01-02" {
			middleSection = &withCompleted[i]
		}
	}
	if middleSection == nil {
		t.Fatalf("with-completed sections missing 2027-01-02: %+v", withCompleted)
	}
	if got, want := sortedTaskIDs(middleSection.Tasks), sortedTaskIDs([]core.Task{middle, completed}); !slices.Equal(got, want) {
		t.Errorf("2027-01-02 with completed = %v, want %v", got, want)
	}

	// A completed Task is never Overdue and returns to its day on reopen.
	if _, err := f.svc.ReopenTask(t.Context(), completed.ID); err != nil {
		t.Fatalf("reopen: %v", err)
	}
	sections, err = f.svc.CustomRange(t.Context(), "2026-12-20", "2027-01-05")
	if err != nil {
		t.Fatalf("custom range after reopen: %v", err)
	}
	if got := len(flattenTestSections(sections)); got != 5 {
		t.Errorf("listed Tasks after reopen = %d, want 5", got)
	}

	// An invalid or reversed range is refused.
	if _, err := f.svc.CustomRange(t.Context(), "2027-01-06", "2027-01-05"); !errors.Is(err, core.ErrInvalidDate) {
		t.Errorf("reversed range err = %v, want ErrInvalidDate", err)
	}
	if _, err := f.svc.CustomRange(t.Context(), "bogus", "2027-01-05"); !errors.Is(err, core.ErrInvalidDate) {
		t.Errorf("invalid range err = %v, want ErrInvalidDate", err)
	}
}

func flattenTestSections(sections []core.TaskSection) []core.Task {
	var out []core.Task
	for _, section := range sections {
		out = append(out, section.Tasks...)
	}
	return out
}

// TestCustomViewsSettingAddsUpdatesDeletesAndPersists: the custom dated
// Views are validated, kept in order, stored in the settings and survive a
// reopen.
func TestCustomViewsSettingAddsUpdatesDeletesAndPersists(t *testing.T) {
	f := newFixture(t)
	settings, err := f.svc.Settings(t.Context())
	if err != nil {
		t.Fatalf("settings: %v", err)
	}
	if len(settings.CustomViews) != 0 {
		t.Fatalf("default custom views = %+v, want none", settings.CustomViews)
	}

	settings, err = f.svc.AddCustomView(t.Context(), core.NewCustomView{
		Name:  " 年底冲刺 ",
		Start: "2026-12-20",
		End:   "2027-01-05",
	})
	if err != nil {
		t.Fatalf("add custom view: %v", err)
	}
	if len(settings.CustomViews) != 1 {
		t.Fatalf("custom views = %+v, want 1", settings.CustomViews)
	}
	first := settings.CustomViews[0]
	if !isUUID(first.ID) {
		t.Errorf("custom view id = %q, want a UUID v4", first.ID)
	}
	if first.Name != "年底冲刺" || first.Start != "2026-12-20" || first.End != "2027-01-05" {
		t.Errorf("stored custom view = %+v", first)
	}

	// Duplicate names (case-insensitive), empty names and bad or reversed
	// dates are refused.
	for _, invalid := range []core.NewCustomView{
		{Name: "", Start: "2026-12-20", End: "2027-01-05"},
		{Name: "年底冲刺", Start: "2026-12-20", End: "2027-01-05"},
		{Name: "坏日期", Start: "2026-12-32", End: "2027-01-05"},
		{Name: "反向", Start: "2027-01-05", End: "2026-12-20"},
	} {
		if _, err := f.svc.AddCustomView(t.Context(), invalid); !errors.Is(err, core.ErrInvalidCustomView) {
			t.Errorf("AddCustomView(%+v) err = %v, want ErrInvalidCustomView", invalid, err)
		}
	}

	// A second View keeps the order they were added in.
	settings, err = f.svc.AddCustomView(t.Context(), core.NewCustomView{
		Name:  "下周",
		Start: "2026-12-29",
		End:   "2027-01-04",
	})
	if err != nil {
		t.Fatalf("add second custom view: %v", err)
	}
	if len(settings.CustomViews) != 2 || settings.CustomViews[0].ID != first.ID || settings.CustomViews[1].Name != "下周" {
		t.Fatalf("custom views after second add = %+v", settings.CustomViews)
	}

	// Update changes the name and range in place.
	second := settings.CustomViews[1]
	settings, err = f.svc.UpdateCustomView(t.Context(), core.CustomView{
		ID:    second.ID,
		Name:  "下两周",
		Start: "2026-12-29",
		End:   "2027-01-11",
	})
	if err != nil {
		t.Fatalf("update custom view: %v", err)
	}
	if got := settings.CustomViews[1]; got.Name != "下两周" || got.End != "2027-01-11" {
		t.Errorf("updated custom view = %+v", got)
	}
	if _, err := f.svc.UpdateCustomView(t.Context(), core.CustomView{
		ID: "missing", Name: "无", Start: "2026-12-29", End: "2027-01-11",
	}); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("update missing custom view err = %v, want ErrNotFound", err)
	}
	if _, err := f.svc.UpdateCustomView(t.Context(), core.CustomView{
		ID: second.ID, Name: "年底冲刺", Start: "2026-12-29", End: "2027-01-11",
	}); !errors.Is(err, core.ErrInvalidCustomView) {
		t.Errorf("update to duplicate name err = %v, want ErrInvalidCustomView", err)
	}

	// Persistence across a reopen.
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
		t.Fatalf("new service: %v", err)
	}
	settings, err = svc.Settings(t.Context())
	if err != nil {
		t.Fatalf("settings after reopen: %v", err)
	}
	if len(settings.CustomViews) != 2 || settings.CustomViews[0].Name != "年底冲刺" || settings.CustomViews[1].Name != "下两周" {
		t.Errorf("custom views after reopen = %+v", settings.CustomViews)
	}

	// Delete removes one and leaves the rest; an unknown id is a no-op.
	settings, err = svc.DeleteCustomView(t.Context(), first.ID)
	if err != nil {
		t.Fatalf("delete custom view: %v", err)
	}
	if len(settings.CustomViews) != 1 || settings.CustomViews[0].ID != second.ID {
		t.Errorf("custom views after delete = %+v", settings.CustomViews)
	}
	settings, err = svc.DeleteCustomView(t.Context(), "missing")
	if err != nil || len(settings.CustomViews) != 1 {
		t.Errorf("delete missing custom view = %+v, %v", settings.CustomViews, err)
	}
}

// TestCustomViewsSettingFallsBackFromCorruptValue: a stored value the app
// cannot read yields no custom Views, as every other setting does.
func TestCustomViewsSettingFallsBackFromCorruptValue(t *testing.T) {
	f := newFixture(t)
	for _, bad := range []string{"not json", `[{"id":"a","name":"","start":"2026-12-20","end":"2027-01-05"}]`} {
		if err := f.store.SetSetting(t.Context(), "custom_views", bad); err != nil {
			t.Fatalf("store bad custom views: %v", err)
		}
		settings, err := f.svc.Settings(t.Context())
		if err != nil {
			t.Fatalf("settings with bad custom views: %v", err)
		}
		if len(settings.CustomViews) != 0 {
			t.Errorf("custom views with stored %q = %+v, want none", bad, settings.CustomViews)
		}
	}
}
