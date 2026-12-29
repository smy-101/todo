package core_test

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"todo/core"
	"todo/internal/seed"
	"todo/store"
)

// BenchmarkQueriesWithTenThousandTasks times the view queries over the
// 10,000 Tasks `todo -seed 10000` makes, the data set of ticket 14's
// performance check. It sets no threshold; the numbers are the record:
//
//	go test -run '^$' -bench BenchmarkQueriesWithTenThousandTasks -benchmem ./core
func BenchmarkQueriesWithTenThousandTasks(b *testing.B) {
	const tasks = 10000
	// Tuesday Dec 29th 2026, the fixtures' day: the week ends in January, so
	// the month bucket falls back to overdue days in December.
	now := time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	dir := b.TempDir()
	summary, err := seed.Run(context.Background(), seed.Options{N: tasks, Dir: dir, Now: clock})
	if err != nil {
		b.Fatalf("seed %d tasks: %v", tasks, err)
	}
	st, err := store.Open(filepath.Join(dir, "todo.db"))
	if err != nil {
		b.Fatalf("open seeded store: %v", err)
	}
	b.Cleanup(func() { _ = st.Close() })
	svc, err := core.New(core.Deps{Store: st, Now: clock, AttachmentsDir: filepath.Join(dir, "attachments")})
	if err != nil {
		b.Fatalf("new core service: %v", err)
	}
	ctx := context.Background()

	projects, err := svc.Projects(ctx)
	if err != nil || len(projects) == 0 {
		b.Fatalf("projects: %v (%d)", err, len(projects))
	}
	// everyTask is one list holding all 10,000 Tasks, the worst case
	// SearchTasks can be handed: the Inbox with completed rows, Today,
	// Anytime and This Week's Tasks, deduplicated.
	var everyTask []core.Task
	seen := map[string]bool{}
	add := func(tasks []core.Task) {
		for _, task := range tasks {
			if !seen[task.ID] {
				seen[task.ID] = true
				everyTask = append(everyTask, task)
			}
		}
	}
	inbox, err := svc.InboxWithCompleted(ctx)
	if err != nil {
		b.Fatal(err)
	}
	add(inbox)
	today, err := svc.Today(ctx)
	if err != nil {
		b.Fatal(err)
	}
	add(today)
	anytime, err := svc.Anytime(ctx)
	if err != nil {
		b.Fatal(err)
	}
	add(anytime)
	week, err := svc.ThisWeek(ctx)
	if err != nil {
		b.Fatal(err)
	}
	for _, section := range week {
		add(section.Tasks)
	}
	if len(everyTask) != summary.Tasks {
		b.Fatalf("gathered %d distinct Tasks from the views, want all %d", len(everyTask), summary.Tasks)
	}

	queries := []struct {
		name  string
		query func() error
	}{
		{"Today", func() error { _, err := svc.Today(ctx); return err }},
		{"ThisWeek", func() error { _, err := svc.ThisWeek(ctx); return err }},
		{"ThisMonth", func() error { _, err := svc.ThisMonth(ctx); return err }},
		{"ProjectTasks", func() error { _, err := svc.ProjectTasks(ctx, projects[0].ID); return err }},
		{"CompletedByWeek", func() error { _, err := svc.CompletedByWeek(ctx); return err }},
		{"SearchTasks", func() error { _, err := svc.SearchTasks(ctx, everyTask, "周报"); return err }},
	}
	for _, q := range queries {
		b.Run(q.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if err := q.query(); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
