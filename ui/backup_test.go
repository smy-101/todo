package ui_test

import (
	"archive/zip"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// waitUntil runs frames until cond holds, so that a result the Backup posts
// from its goroutine (it runs off the main thread) is handled.
func waitUntil(t *testing.T, tt *mui.Tester, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for the Backup; texts %q", tt.Texts())
		}
		tt.Frame()
		time.Sleep(time.Millisecond)
	}
}

func TestCtrlShiftBBacksUpSnapshotAndAttachmentsToTheChosenZip(t *testing.T) {
	h := newHarness(t)
	task := h.addTask("要备份的任务")
	src := writeTestFile(t, t.TempDir(), "附件.txt", "attachment body")
	attachment, err := h.svc.AddAttachment(context.Background(), task.ID, core.NewAttachment{Path: src})
	if err != nil {
		t.Fatalf("add attachment: %v", err)
	}
	// The save dialog's path without an extension gets .zip.
	h.sys.savePath = filepath.Join(t.TempDir(), "我的备份")
	wantPath := h.sys.savePath + ".zip"

	h.tt.Key(mui.Cmd|mui.Alt, mui.KeyB)
	waitUntil(t, h.tt, func() bool { return h.tt.HasText("备份完成") })
	if want := []string{"todo-backup-2026-12-29.zip"}; !slices.Equal(h.sys.savedNames(), want) {
		t.Errorf("save dialog asked for %v, want %v", h.sys.savedNames(), want)
	}
	if !h.tt.HasExactText(wantPath) {
		t.Errorf("notice does not name the backup %s; texts %q", wantPath, h.tt.Texts())
	}

	f, err := os.Open(wantPath)
	if err != nil {
		t.Fatalf("open backup: %v", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		t.Fatalf("stat backup: %v", err)
	}
	reader, err := zip.NewReader(f, info.Size())
	if err != nil {
		t.Fatalf("backup is not a zip: %v", err)
	}
	var names []string
	for _, file := range reader.File {
		names = append(names, file.Name)
	}
	slices.Sort(names)
	want := []string{core.BackupAttachmentsDir + "/" + attachment.SHA256[:2] + "/" + attachment.SHA256, core.BackupDatabaseName}
	if !slices.Equal(names, want) {
		t.Errorf("zip entries = %v, want %v", names, want)
	}

	if err := h.tt.Click("知道了"); err != nil {
		t.Fatalf("dismiss notice: %v", err)
	}
	if h.tt.HasText("备份完成") {
		t.Errorf("notice still shown; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestBackupCancelWritesNothingAndSaysNothing(t *testing.T) {
	h := newHarness(t)
	h.addTask("要备份的任务")

	h.tt.Key(mui.Cmd|mui.Alt, mui.KeyB)
	waitUntil(t, h.tt, func() bool { return len(h.sys.savedNames()) == 1 })
	// A cancelled Backup posts nothing but its own end: a frame later there
	// is no notice and no file.
	h.tt.Frame()
	h.tt.Frame()
	if h.tt.HasText("备份完成") || h.tt.HasText("备份失败") || h.tt.HasText("无法备份") {
		t.Errorf("a cancelled backup showed a notice; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestBackupReportsAFailingDialogWithoutWriting(t *testing.T) {
	h := newHarness(t)
	h.addTask("要备份的任务")
	h.sys.savePath = filepath.Join(t.TempDir(), "backup.zip")
	h.sys.saveErr = errors.New("dialog failed")

	h.tt.Key(mui.Cmd|mui.Alt, mui.KeyB)
	waitUntil(t, h.tt, func() bool { return h.tt.HasText("无法备份") })
	if !h.tt.HasText("dialog failed") {
		t.Errorf("notice does not say why; texts %q", h.tt.Texts())
	}
	if _, err := os.Stat(h.sys.savePath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a backup whose dialog failed wrote %s (err %v)", h.sys.savePath, err)
	}
	h.noUntracked()
}

func TestBackupReportsAFailedWriteAndLeavesNoPartialFile(t *testing.T) {
	h := newHarness(t)
	h.addTask("要备份的任务")
	h.sys.savePath = filepath.Join(t.TempDir(), "missing", "backup.zip")

	h.tt.Key(mui.Cmd|mui.Alt, mui.KeyB)
	waitUntil(t, h.tt, func() bool { return h.tt.HasText("备份失败") })
	if _, err := os.Stat(h.sys.savePath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a failed backup left %s behind (err %v)", h.sys.savePath, err)
	}
	h.noUntracked()
}

func TestBackupIgnoresASecondRequestWhileOneRuns(t *testing.T) {
	h := newHarness(t)
	h.addTask("要备份的任务")
	// The dialog blocks until the test lets it go, keeping the first Backup
	// busy while the shortcut fires again.
	release := make(chan struct{})
	h.sys.saveBlock = release
	h.sys.savePath = filepath.Join(t.TempDir(), "backup.zip")

	h.tt.Key(mui.Cmd|mui.Alt, mui.KeyB)
	waitUntil(t, h.tt, func() bool { return len(h.sys.savedNames()) == 1 })
	h.tt.Key(mui.Cmd|mui.Alt, mui.KeyB)
	h.tt.Frame()
	if got := len(h.sys.savedNames()); got != 1 {
		t.Errorf("save dialog asked %d times while a backup was running, want 1", got)
	}
	close(release)
	waitUntil(t, h.tt, func() bool { return h.tt.HasText("备份完成") })

	// Once it is over, the next request runs again.
	if err := h.tt.Click("知道了"); err != nil {
		t.Fatalf("dismiss notice: %v", err)
	}
	h.tt.Key(mui.Cmd|mui.Alt, mui.KeyB)
	waitUntil(t, h.tt, func() bool { return len(h.sys.savedNames()) == 2 })
	waitUntil(t, h.tt, func() bool { return h.tt.HasText("备份完成") })
	h.noUntracked()
}
