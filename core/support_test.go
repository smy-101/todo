package core_test

import (
	"path/filepath"
	"regexp"
	"slices"
	"testing"
	"time"

	"todo/core"
	"todo/store"
)

type fixture struct {
	t              *testing.T
	svc            *core.Service
	store          *store.Store
	dbPath         string
	attachmentsDir string
	now            time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "todo.db")
	attachmentsDir := filepath.Join(dir, "attachments")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	f := &fixture{
		t:              t,
		store:          st,
		dbPath:         dbPath,
		attachmentsDir: attachmentsDir,
		now:            time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC),
	}
	svc, err := core.New(core.Deps{
		Store:          st,
		Now:            func() time.Time { return f.now },
		AttachmentsDir: attachmentsDir,
	})
	if err != nil {
		t.Fatalf("new core service: %v", err)
	}
	f.svc = svc
	return f
}

func (f *fixture) advance(d time.Duration) {
	f.now = f.now.Add(d)
}

func (f *fixture) createTask(title string) core.Task {
	f.t.Helper()
	task, err := f.svc.CreateTask(f.t.Context(), core.NewTask{Title: title})
	if err != nil {
		f.t.Fatalf("create task %q: %v", title, err)
	}
	return task
}

func taskIDs(tasks []core.Task) []string {
	ids := make([]string, len(tasks))
	for i, task := range tasks {
		ids[i] = task.ID
	}
	return ids
}

func sortedTaskIDs(tasks []core.Task) []string {
	ids := taskIDs(tasks)
	slices.Sort(ids)
	return ids
}

var uuidV4Pattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func isUUID(s string) bool {
	return uuidV4Pattern.MatchString(s)
}

func strPtr(s string) *string { return &s }

func (f *fixture) addLinkedAttachment(taskID, path string) core.Attachment {
	f.t.Helper()
	attachment, err := f.svc.AddAttachment(f.t.Context(), taskID, core.NewAttachment{Path: path, Mode: core.AttachmentLinked})
	if err != nil {
		f.t.Fatalf("add linked attachment %s: %v", path, err)
	}
	return attachment
}
