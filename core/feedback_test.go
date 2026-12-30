package core_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"todo/core"
	"todo/store"
)

func TestDatedViewsWithCompletedIncludeCompletedTasks(t *testing.T) {
	f := newFixture(t)
	todayDone := f.createDated("今天完成", "2026-12-29", "")
	overdueDone := f.createDated("昨天完成", "2026-12-28", "")
	upcomingDone := f.createDated("明天完成", "2026-12-30", "")
	for _, task := range []core.Task{todayDone, overdueDone, upcomingDone} {
		if _, err := f.svc.CompleteTask(t.Context(), task.ID); err != nil {
			t.Fatalf("complete %q: %v", task.Title, err)
		}
	}

	// The plain Views keep their contract: unfinished Tasks only.
	today, err := f.svc.Today(t.Context())
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	if len(today) != 0 {
		t.Errorf("Today = %v, want none (completed Tasks only)", taskIDs(today))
	}
	week, err := f.svc.ThisWeek(t.Context())
	if err != nil {
		t.Fatalf("this week: %v", err)
	}
	if len(week) != 0 {
		t.Errorf("ThisWeek = %+v, want no sections (completed Tasks only)", week)
	}
	upcoming, err := f.svc.Upcoming(t.Context())
	if err != nil {
		t.Fatalf("upcoming: %v", err)
	}
	if len(upcoming) != 0 {
		t.Errorf("Upcoming = %+v, want no sections (completed Tasks only)", upcoming)
	}

	// The With Completed Views keep the completed Tasks in place.
	todayAll, err := f.svc.TodayWithCompleted(t.Context())
	if err != nil {
		t.Fatalf("today with completed: %v", err)
	}
	if got := sortedTaskIDs(todayAll); !slices.Equal(got, sortedTaskIDs([]core.Task{todayDone, overdueDone})) {
		t.Errorf("TodayWithCompleted = %v, want the two completed Tasks planned today or before", got)
	}
	weekAll, err := f.svc.ThisWeekWithCompleted(t.Context())
	if err != nil {
		t.Fatalf("this week with completed: %v", err)
	}
	if len(weekAll) != 3 {
		t.Fatalf("ThisWeekWithCompleted sections = %d, want 3 day sections (completed Tasks are never Overdue)", len(weekAll))
	}
	assertSection(t, weekAll[0], "2026-12-28", "2026-12-28", false, []string{overdueDone.ID})
	assertSection(t, weekAll[1], "2026-12-29", "2026-12-29", false, []string{todayDone.ID})
	assertSection(t, weekAll[2], "2026-12-30", "2026-12-30", false, []string{upcomingDone.ID})
	upcomingAll, err := f.svc.UpcomingWithCompleted(t.Context())
	if err != nil {
		t.Fatalf("upcoming with completed: %v", err)
	}
	if len(upcomingAll) != 1 {
		t.Fatalf("UpcomingWithCompleted sections = %d, want 1", len(upcomingAll))
	}
	assertSection(t, upcomingAll[0], "2026-12-01", "2026-12-31", false, []string{upcomingDone.ID})

	// A completed classified dateless Task shows in AnytimeWithCompleted.
	project := f.createProject("项目甲")
	anytimeDone := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "随时完成")
	if _, err := f.svc.CompleteTask(t.Context(), anytimeDone.ID); err != nil {
		t.Fatalf("complete anytime task: %v", err)
	}
	anytimeAll, err := f.svc.AnytimeWithCompleted(t.Context())
	if err != nil {
		t.Fatalf("anytime with completed: %v", err)
	}
	if got := taskIDs(anytimeAll); !slices.Equal(got, []string{anytimeDone.ID}) {
		t.Errorf("AnytimeWithCompleted = %v, want the completed classified Task", got)
	}
}

func TestReopenTaskClearsCompletionAndPersists(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("买牛奶")
	completed, err := f.svc.CompleteTask(t.Context(), task.ID)
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	f.advance(time.Minute)
	reopened, err := f.svc.ReopenTask(t.Context(), task.ID)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if reopened.CompletedAt != nil {
		t.Errorf("reopened completed_at = %v, want nil", reopened.CompletedAt)
	}
	if !reopened.UpdatedAt.After(completed.UpdatedAt) {
		t.Errorf("reopened updated_at = %v, want after %v", reopened.UpdatedAt, completed.UpdatedAt)
	}
	// Reopening an unfinished Task changes nothing.
	f.advance(time.Minute)
	again, err := f.svc.ReopenTask(t.Context(), task.ID)
	if err != nil {
		t.Fatalf("reopen again: %v", err)
	}
	if !again.Equal(reopened) {
		t.Errorf("reopening an unfinished Task changed it: %+v, want %+v", again, reopened)
	}
	// It is back in the Inbox and out of Completed, and persists.
	inbox, err := f.svc.Inbox(t.Context())
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	if got := taskIDs(inbox); len(got) != 1 || got[0] != task.ID {
		t.Errorf("inbox after reopen = %v, want the Task", got)
	}
	if err := f.store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}
	reopenedStore, err := store.Open(f.dbPath)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	t.Cleanup(func() { _ = reopenedStore.Close() })
	svc, err := core.New(core.Deps{Store: reopenedStore, Now: func() time.Time { return f.now }})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	stored, err := reopenedStore.GetTask(t.Context(), task.ID)
	if err != nil {
		t.Fatalf("get task: %v", err)
	}
	if stored.CompletedAt != nil {
		t.Errorf("stored completed_at after reopen = %v, want nil", stored.CompletedAt)
	}
	completedList, err := svc.Completed(t.Context())
	if err != nil {
		t.Fatalf("completed: %v", err)
	}
	if len(completedList) != 0 {
		t.Errorf("completed after reopen = %v, want empty", taskIDs(completedList))
	}
}

func TestSidebarViewsSettingDefaultsPersistsAndValidates(t *testing.T) {
	f := newFixture(t)
	settings, err := f.svc.Settings(t.Context())
	if err != nil {
		t.Fatalf("settings: %v", err)
	}
	if want := []string{"inbox", "today", "upcoming"}; !slices.Equal(settings.SidebarViews, want) {
		t.Errorf("default sidebar views = %v, want %v", settings.SidebarViews, want)
	}
	// The setter dedupes and puts the Views in sidebar order.
	settings, err = f.svc.SetSidebarViews(t.Context(), []string{"trash", "today", "week", "inbox", "week"})
	if err != nil {
		t.Fatalf("set sidebar views: %v", err)
	}
	if want := []string{"inbox", "today", "week", "trash"}; !slices.Equal(settings.SidebarViews, want) {
		t.Errorf("sidebar views = %v, want %v", settings.SidebarViews, want)
	}
	for _, invalid := range [][]string{{}, {"inbox", "bogus"}} {
		if _, err := f.svc.SetSidebarViews(t.Context(), invalid); !errors.Is(err, core.ErrInvalidSidebarViews) {
			t.Errorf("SetSidebarViews(%v) err = %v, want ErrInvalidSidebarViews", invalid, err)
		}
	}
	// Other settings keep their values and the choice survives a reopen.
	if settings.WeekStart != core.WeekStartMonday || settings.GlobalHotkey != "Alt+Space" {
		t.Errorf("sidebar views changed other settings: %+v", settings)
	}
	if err := f.store.SetSetting(t.Context(), "sidebar_views", "bogus"); err != nil {
		t.Fatalf("store bad sidebar views: %v", err)
	}
	settings, err = f.svc.Settings(t.Context())
	if err != nil {
		t.Fatalf("settings with bad sidebar views: %v", err)
	}
	if want := []string{"inbox", "today", "upcoming"}; !slices.Equal(settings.SidebarViews, want) {
		t.Errorf("sidebar views with bad stored value = %v, want default %v", settings.SidebarViews, want)
	}
	if _, err := f.svc.SetSidebarViews(t.Context(), []string{"week", "completed"}); err != nil {
		t.Fatalf("set sidebar views again: %v", err)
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
		t.Fatalf("new service: %v", err)
	}
	settings, err = svc.Settings(t.Context())
	if err != nil {
		t.Fatalf("settings after reopen: %v", err)
	}
	if want := []string{"week", "completed"}; !slices.Equal(settings.SidebarViews, want) {
		t.Errorf("sidebar views after reopen = %v, want %v", settings.SidebarViews, want)
	}
}
