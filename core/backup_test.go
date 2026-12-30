package core_test

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"errors"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"todo/core"
	"todo/store"
)

// backupZip runs a Backup into memory and opens it as a zip.
func (f *fixture) backupZip(t *testing.T) *zip.Reader {
	t.Helper()
	var buf bytes.Buffer
	if err := f.svc.Backup(f.t.Context(), &buf); err != nil {
		t.Fatalf("backup: %v", err)
	}
	reader, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("open backup zip: %v", err)
	}
	return reader
}

func zipEntryNames(reader *zip.Reader) []string {
	names := make([]string, 0, len(reader.File))
	for _, file := range reader.File {
		names = append(names, file.Name)
	}
	slices.Sort(names)
	return names
}

func readZipEntry(t *testing.T, reader *zip.Reader, name string) []byte {
	t.Helper()
	for _, file := range reader.File {
		if file.Name != name {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			t.Fatalf("open zip entry %s: %v", name, err)
		}
		defer rc.Close()
		data, err := io.ReadAll(rc)
		if err != nil {
			t.Fatalf("read zip entry %s: %v", name, err)
		}
		return data
	}
	t.Fatalf("backup zip has no entry %s", name)
	return nil
}

// extractSnapshot writes the zip's database entry to a file and returns the path.
func extractSnapshot(t *testing.T, reader *zip.Reader) string {
	t.Helper()
	snapshot := filepath.Join(t.TempDir(), core.BackupDatabaseName)
	if err := os.WriteFile(snapshot, readZipEntry(t, reader, core.BackupDatabaseName), 0o644); err != nil {
		t.Fatalf("write snapshot: %v", err)
	}
	return snapshot
}

func TestBackupZipHoldsSnapshotAndEveryAttachmentBlob(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("带附件的任务")
	dir := t.TempDir()
	src := writeSourceFile(t, dir, "报告.txt", "hello attachment")
	png := makePNGBytes(t, 4, 4, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	embedded := f.addEmbedded(task.ID, src)
	if _, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{
		Data:         png,
		OriginalName: "粘贴图片.png",
	}); err != nil {
		t.Fatalf("add pasted image: %v", err)
	}
	// A linked Attachment keeps its file outside the app and is not copied.
	linked := writeSourceFile(t, dir, "仅链接.txt", "linked content")
	if _, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{
		Path: linked,
		Mode: core.AttachmentLinked,
	}); err != nil {
		t.Fatalf("add linked attachment: %v", err)
	}
	// A temp file a blob is being written through is left out.
	if err := os.WriteFile(filepath.Join(f.attachmentsDir, embedded.SHA256[:2], ".tmp-partial"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write temp blob: %v", err)
	}
	pngSHA := sha256Hex(png)
	blobEntry := core.BackupAttachmentsDir + "/" + embedded.SHA256[:2] + "/" + embedded.SHA256
	pngEntry := core.BackupAttachmentsDir + "/" + pngSHA[:2] + "/" + pngSHA

	reader := f.backupZip(t)
	if got := zipEntryNames(reader); !slices.Equal(got, []string{blobEntry, pngEntry, core.BackupDatabaseName}) {
		t.Errorf("zip entries = %v, want %v", got, []string{blobEntry, pngEntry, core.BackupDatabaseName})
	}
	if got := readZipEntry(t, reader, blobEntry); string(got) != "hello attachment" {
		t.Errorf("blob in zip = %q, want the source content", got)
	}
	if got := readZipEntry(t, reader, pngEntry); !bytes.Equal(got, png) {
		t.Errorf("pasted image blob in zip differs from the pasted bytes")
	}
}

func TestBackupSnapshotOpensWithEverythingIncludingWalRows(t *testing.T) {
	f := newFixture(t)
	f.createTask("收件箱任务")
	project := f.createProject("项目")
	goal := f.createGoal(core.NewGoal{TargetValue: floatPtr(500), Unit: "km"})
	inProject := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "项目任务")
	f.createProjectInGoal("目标项目", goal.ID)
	f.createTaskIn(core.TaskParent{Type: core.ParentGoal, ID: goal.ID}, "目标任务")
	if _, err := f.svc.LogGoalText(f.t.Context(), goal.ID, "跑了 5 km"); err != nil {
		t.Fatalf("log goal: %v", err)
	}
	f.addEmbedded(inProject.ID, writeSourceFile(t, t.TempDir(), "附件.txt", "attachment body"))
	trashed := f.createTask("回收站里的")
	if _, err := f.svc.DeleteTask(f.t.Context(), trashed.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	if _, err := f.svc.SetWeekStart(f.t.Context(), core.WeekStartSunday); err != nil {
		t.Fatalf("set week start: %v", err)
	}
	if _, err := f.svc.SetGlobalHotkey(f.t.Context(), "Ctrl+Alt+K"); err != nil {
		t.Fatalf("set hotkey: %v", err)
	}

	// Everything above is still in the write-ahead log: the live database
	// file has not been checkpointed, so a plain file copy would miss it.
	wal, err := os.Stat(f.dbPath + "-wal")
	if err != nil {
		t.Fatalf("stat wal: %v", err)
	}
	if wal.Size() == 0 {
		t.Fatal("wal file is empty; the test would no longer prove WAL rows are captured")
	}
	liveDB := openInspect(t, f.dbPath)
	liveCounts := rowCounts(t, liveDB)

	snapshot := extractSnapshot(t, f.backupZip(t))

	// SQLite opens the snapshot on its own and it carries every row of every
	// table, trashed rows and the outbox included.
	snapshotCounts := rowCounts(t, openInspect(t, snapshot))
	if !slices.Equal(snapshotCounts, liveCounts) {
		t.Errorf("snapshot row counts = %v, want live %v", snapshotCounts, liveCounts)
	}
	for _, table := range []struct {
		name  string
		count int
	}{{"task", 4}, {"project", 2}, {"goal", 1}, {"goal_log", 1}, {"attachment", 1}} {
		if got := countOf(snapshotCounts, table.name); got != table.count {
			t.Errorf("snapshot %s rows = %d, want %d", table.name, got, table.count)
		}
	}

	// The core reads the same data through the snapshot as through the live
	// database.
	st, err := store.Open(snapshot)
	if err != nil {
		t.Fatalf("open snapshot store: %v", err)
	}
	defer st.Close()
	svc, err := core.New(core.Deps{Store: st, Now: func() time.Time { return f.now }})
	if err != nil {
		t.Fatalf("new core service over snapshot: %v", err)
	}
	ctx := t.Context()
	for _, listing := range []struct {
		what string
		live func() ([]core.Task, error)
		copy func() ([]core.Task, error)
	}{
		{"inbox", func() ([]core.Task, error) { return f.svc.Inbox(ctx) }, func() ([]core.Task, error) { return svc.Inbox(ctx) }},
		{"project tasks", func() ([]core.Task, error) { return f.svc.ProjectTasks(ctx, project.ID) }, func() ([]core.Task, error) { return svc.ProjectTasks(ctx, project.ID) }},
		{"goal tasks", func() ([]core.Task, error) { return f.svc.GoalTasks(ctx, goal.ID) }, func() ([]core.Task, error) { return svc.GoalTasks(ctx, goal.ID) }},
		{"trash", func() ([]core.Task, error) { return f.svc.Trash(ctx) }, func() ([]core.Task, error) { return svc.Trash(ctx) }},
	} {
		live, err := listing.live()
		if err != nil {
			t.Fatalf("live %s: %v", listing.what, err)
		}
		if len(live) == 0 {
			t.Fatalf("live %s is empty; the comparison would prove nothing", listing.what)
		}
		fromSnapshot, err := listing.copy()
		if err != nil {
			t.Fatalf("snapshot %s: %v", listing.what, err)
		}
		if !sameTasks(fromSnapshot, live) {
			t.Errorf("%s from snapshot = %+v, want %+v", listing.what, fromSnapshot, live)
		}
	}
	if got := st.DeviceID(); got != f.store.DeviceID() {
		t.Errorf("snapshot device id = %q, want %q", got, f.store.DeviceID())
	}
	liveProjects, err := f.svc.Projects(ctx)
	if err != nil {
		t.Fatalf("live projects: %v", err)
	}
	snapshotProjects, err := svc.Projects(ctx)
	if err != nil {
		t.Fatalf("snapshot projects: %v", err)
	}
	if len(snapshotProjects) != 2 || !snapshotProjects[0].Equal(liveProjects[0]) || !snapshotProjects[1].Equal(liveProjects[1]) {
		t.Errorf("snapshot projects = %+v, want %+v", snapshotProjects, liveProjects)
	}
	liveGoals, err := f.svc.Goals(ctx)
	if err != nil {
		t.Fatalf("live goals: %v", err)
	}
	snapshotGoals, err := svc.Goals(ctx)
	if err != nil {
		t.Fatalf("snapshot goals: %v", err)
	}
	if len(snapshotGoals) != 1 || !snapshotGoals[0].Equal(liveGoals[0]) {
		t.Errorf("snapshot goals = %+v, want %+v", snapshotGoals, liveGoals)
	}
	logs, err := svc.GoalLogs(ctx, goal.ID)
	if err != nil || len(logs) != 1 || logs[0].Value != 5 {
		t.Errorf("snapshot goal logs = %+v, err %v, want one log of 5", logs, err)
	}
	progress, err := svc.GoalProgress(ctx, goal.ID)
	if err != nil || progress.Sum != 5 {
		t.Errorf("snapshot goal progress = %+v, err %v, want sum 5", progress, err)
	}
	liveAttachments := f.attachments(inProject.ID)
	attachments, err := svc.Attachments(ctx, inProject.ID)
	if err != nil {
		t.Fatalf("snapshot attachments: %v", err)
	}
	if len(liveAttachments) != 1 || len(attachments) != 1 || !attachments[0].Equal(liveAttachments[0]) {
		t.Errorf("snapshot attachments = %+v, want %+v", attachments, liveAttachments)
	}
	liveSettings, err := f.svc.Settings(ctx)
	if err != nil {
		t.Fatalf("live settings: %v", err)
	}
	settings, err := svc.Settings(ctx)
	if err != nil {
		t.Fatalf("snapshot settings: %v", err)
	}
	if settings.WeekStart != liveSettings.WeekStart || settings.GlobalHotkey != liveSettings.GlobalHotkey ||
		!slices.Equal(settings.SidebarViews, liveSettings.SidebarViews) ||
		settings.WeekStart != core.WeekStartSunday || settings.GlobalHotkey != "Ctrl+Alt+K" {
		t.Errorf("snapshot settings = %+v, want %+v", settings, liveSettings)
	}
}

type tableCount struct {
	name  string
	count int
}

func countOf(counts []tableCount, table string) int {
	for _, c := range counts {
		if c.name == table {
			return c.count
		}
	}
	return -1
}

// sameTasks reports whether two Task lists hold equal Tasks field by field.
func sameTasks(a, b []core.Task) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}

// rowCounts counts the rows of every table of the database, in table name
// order, so a snapshot's counts compare with the live database's.
func rowCounts(t *testing.T, db *sql.DB) []tableCount {
	t.Helper()
	var counts []tableCount
	for _, name := range tables(t, db) {
		counts = append(counts, tableCount{name: name, count: intColumn(t, db, "SELECT COUNT(*) FROM "+name)})
	}
	return counts
}

func TestBackupIsAFreshSnapshotAndNeedsAttachmentsDir(t *testing.T) {
	f := newFixture(t)
	f.createTask("第一次备份前")
	snapshot := extractSnapshot(t, f.backupZip(t))
	if got := intColumn(t, openInspect(t, snapshot), "SELECT COUNT(*) FROM task"); got != 1 {
		t.Errorf("first snapshot task rows = %d, want 1", got)
	}

	// A later Backup is a fresh snapshot, with the rows written since.
	f.createTask("两次备份之间")
	snapshot = extractSnapshot(t, f.backupZip(t))
	if got := intColumn(t, openInspect(t, snapshot), "SELECT COUNT(*) FROM task"); got != 2 {
		t.Errorf("second snapshot task rows = %d, want 2", got)
	}

	// Without an attachments directory there is no Backup to make.
	st, err := store.Open(filepath.Join(t.TempDir(), "todo.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()
	svc, err := core.New(core.Deps{Store: st, Now: func() time.Time { return f.now }})
	if err != nil {
		t.Fatalf("new core service: %v", err)
	}
	if err := svc.Backup(f.t.Context(), &bytes.Buffer{}); !errors.Is(err, core.ErrAttachmentDirMissing) {
		t.Errorf("Backup without attachments dir err = %v, want ErrAttachmentDirMissing", err)
	}

	// A configured directory that does not exist yet backs the database up
	// with no attachments.
	svc, err = core.New(core.Deps{
		Store:          st,
		Now:            func() time.Time { return f.now },
		AttachmentsDir: filepath.Join(t.TempDir(), "attachments"),
	})
	if err != nil {
		t.Fatalf("new core service with a fresh attachments dir: %v", err)
	}
	var buf bytes.Buffer
	if err := svc.Backup(f.t.Context(), &buf); err != nil {
		t.Fatalf("backup with no attachments dir yet: %v", err)
	}
	reader, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	if got := zipEntryNames(reader); !slices.Equal(got, []string{core.BackupDatabaseName}) {
		t.Errorf("zip entries = %v, want only %s", got, core.BackupDatabaseName)
	}
}

func TestCopyDataToLaysOutTheDataSetForTheAppToOpenElsewhere(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("带附件的任务")
	dir := t.TempDir()
	src := writeSourceFile(t, dir, "报告.txt", "hello attachment")
	embedded := f.addEmbedded(task.ID, src)
	linked := f.addLinkedAttachment(task.ID, writeSourceFile(t, dir, "仅链接.txt", "outside"))
	f.completeAt(f.now, "已完成")

	target := filepath.Join(t.TempDir(), "moved", "todo")
	if err := f.svc.CopyDataTo(t.Context(), target); err != nil {
		t.Fatalf("copy data: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, core.BackupDatabaseName)); err != nil {
		t.Errorf("the copy has no %s: %v", core.BackupDatabaseName, err)
	}
	blob := filepath.Join(target, core.BackupAttachmentsDir, embedded.SHA256[:2], embedded.SHA256)
	data, err := os.ReadFile(blob)
	if err != nil || string(data) != "hello attachment" {
		t.Errorf("embedded blob in the copy: %q, %v; want the file's content at its content-addressed path", data, err)
	}
	if _, err := os.Stat(filepath.Join(target, core.BackupAttachmentsDir, "仅链接.txt")); err == nil {
		t.Error("a linked Attachment's file was copied into the attachments directory; it stays where it is")
	}
	// Nothing staging is left behind, and the live files stay where they were.
	entries, err := os.ReadDir(target)
	if err != nil {
		t.Fatalf("list the copy: %v", err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	slices.Sort(names)
	if want := []string{"attachments", "todo.db"}; !slices.Equal(names, want) {
		t.Errorf("the copy holds %v, want %v", names, want)
	}
	if _, err := os.Stat(f.dbPath); err != nil {
		t.Errorf("the live database is gone: %v", err)
	}
	// The copy opens as the app would open it, with everything in it.
	st, err := store.Open(filepath.Join(target, core.BackupDatabaseName))
	if err != nil {
		t.Fatalf("open the copy: %v", err)
	}
	defer st.Close()
	svc, err := core.New(core.Deps{Store: st, Now: func() time.Time { return f.now }, AttachmentsDir: filepath.Join(target, core.BackupAttachmentsDir)})
	if err != nil {
		t.Fatalf("core over the copy: %v", err)
	}
	attachments, err := svc.Attachments(t.Context(), task.ID)
	if err != nil || len(attachments) != 2 {
		t.Errorf("attachments in the copy = %v (err %v), want both", attachments, err)
	}
	if path, err := svc.AttachmentPath(t.Context(), embedded.ID); err != nil || path != blob {
		t.Errorf("embedded Attachment resolves to %q (err %v) in the copy, want %q", path, err, blob)
	}
	if path, err := svc.AttachmentPath(t.Context(), linked.ID); err != nil || path != linked.SourcePath {
		t.Errorf("linked Attachment resolves to %q (err %v) in the copy, want its original %q", path, err, linked.SourcePath)
	}
	inbox, err := svc.Inbox(t.Context())
	if err != nil || len(inbox) != 1 || inbox[0].ID != task.ID {
		t.Errorf("inbox in the copy = %v (err %v), want the Task", taskIDs(inbox), err)
	}

	// A directory that already holds a database is refused, not overwritten.
	if err := f.svc.CopyDataTo(t.Context(), target); !errors.Is(err, core.ErrDirHasDatabase) {
		t.Errorf("copy into a directory holding a database: err = %v, want ErrDirHasDatabase", err)
	}

	// Without the attachments directory there is nothing to copy.
	bare, err := core.New(core.Deps{Store: f.store, Now: func() time.Time { return f.now }})
	if err != nil {
		t.Fatalf("core without attachments dir: %v", err)
	}
	if err := bare.CopyDataTo(t.Context(), filepath.Join(t.TempDir(), "bare")); !errors.Is(err, core.ErrAttachmentDirMissing) {
		t.Errorf("copy without an attachments directory: err = %v, want ErrAttachmentDirMissing", err)
	}
}
