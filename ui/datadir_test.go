package ui_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
	"todo/store"
)

// openSettings opens the settings window with Ctrl+,.
func (h *harness) openSettings(t *testing.T) {
	t.Helper()
	h.tt.Key(mui.Cmd, mui.KeyComma)
	if !h.tt.HasExactText("设置") {
		t.Fatalf("Ctrl+, did not open the settings window; texts %q", h.tt.Texts())
	}
}

// chooseDataDir clicks 更改… in the settings window, lets the picker return
// h.sys.pickPath and waits for what the app makes of it.
func (h *harness) chooseDataDir(t *testing.T, wait func(*harness) bool) {
	t.Helper()
	if err := h.tt.Click("更改…"); err != nil {
		t.Fatalf("click 更改…: %v", err)
	}
	waitUntil(t, h.tt, func() bool { return wait(h) })
}

func TestFooterSettingsGearOpensSettings(t *testing.T) {
	h := newHarness(t)

	footer, ok := h.tt.Find("底部栏")
	if !ok {
		t.Fatalf("no footer bar; texts %q", h.tt.Texts())
	}
	if info, ok := h.tt.AccessByRole(mui.RoleButton, "设置"); !ok {
		t.Fatalf("the footer has no 设置 button; texts %q", h.tt.Texts())
	} else {
		if info.Description != "设置 · Ctrl+," {
			t.Errorf("设置 button description = %q, want its key in the tooltip", info.Description)
		}
		window, ok := h.tt.Find("任务列表")
		if !ok {
			t.Fatal("the task list is not shown")
		}
		if info.Bounds.Y < window.Y+window.H {
			t.Errorf("设置 button Y = %v, want below the list (Y=%v H=%v)", info.Bounds.Y, window.Y, window.H)
		}
	}
	if footer.Y+footer.H < 720-1 {
		t.Errorf("the footer bar is not at the bottom: %v in a 720 tall window", footer)
	}
	if err := h.tt.Click("设置"); err != nil {
		t.Fatalf("click 设置 in the footer: %v", err)
	}
	if !h.tt.HasExactText("设置") || !h.tt.HasText("周起始日") {
		t.Errorf("the footer's 设置 did not open the settings window; texts %q", h.tt.Texts())
	}
	// The settings window holds the Backup now that there is no menu bar.
	if _, ok := h.tt.AccessByRole(mui.RoleButton, "备份数据…"); !ok {
		t.Errorf("the settings window has no 备份数据… button; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("关闭"); err != nil {
		t.Fatalf("close settings: %v", err)
	}
	if h.tt.HasExactText("周起始日") {
		t.Errorf("settings window still shown after closing; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestChangeDataDirectoryCopiesDataAndRelaunches(t *testing.T) {
	h := newHarness(t)
	task := h.addTask("要搬家的任务")
	src := writeTestFile(t, t.TempDir(), "附件.txt", "attachment body")
	attachment, err := h.svc.AddAttachment(context.Background(), task.ID, core.NewAttachment{Path: src})
	if err != nil {
		t.Fatalf("add attachment: %v", err)
	}
	moved := filepath.Join(t.TempDir(), "new home", "todo")
	h.sys.pickPath = moved
	h.openSettings(t)

	h.chooseDataDir(t, func(h *harness) bool { return h.tt.HasText("更改数据目录？") })
	if !h.tt.HasText(moved) {
		t.Errorf("the confirmation does not name %s; texts %q", moved, h.tt.Texts())
	}
	if len(h.sys.dataDirs) != 0 || h.sys.relaunches != 0 {
		t.Fatalf("picking a directory already switched to it (SetDataDir %v, relaunches %d)", h.sys.dataDirs, h.sys.relaunches)
	}
	if err := h.tt.Click("复制并重启"); err != nil {
		t.Fatalf("confirm the change: %v", err)
	}
	waitUntil(t, h.tt, func() bool { return h.sys.relaunches == 1 })
	if want := []string{moved}; !slices.Equal(h.sys.dataDirs, want) {
		t.Errorf("remembered data directories = %v, want %v", h.sys.dataDirs, want)
	}
	// The new directory holds a database the app can open, with the Task
	// and its Attachment in it.
	st, err := store.Open(filepath.Join(moved, "todo.db"))
	if err != nil {
		t.Fatalf("open the database in the new directory: %v", err)
	}
	defer st.Close()
	svc, err := core.New(core.Deps{
		Store:          st,
		Now:            func() time.Time { return h.now },
		AttachmentsDir: filepath.Join(moved, "attachments"),
	})
	if err != nil {
		t.Fatalf("core over the new directory: %v", err)
	}
	inbox, err := svc.Inbox(context.Background())
	if err != nil || len(inbox) != 1 || inbox[0].ID != task.ID {
		t.Errorf("inbox in the new directory = %v (err %v), want the Task", titles(inbox), err)
	}
	blob := filepath.Join(moved, "attachments", attachment.SHA256[:2], attachment.SHA256)
	if data, err := os.ReadFile(blob); err != nil || string(data) != "attachment body" {
		t.Errorf("attachment blob in the new directory = %q, %v; want the content", data, err)
	}
	// The data in the old directory stays put.
	if _, err := os.Stat(filepath.Join(h.attachmentsDir, attachment.SHA256[:2], attachment.SHA256)); err != nil {
		t.Errorf("the old directory's blob is gone: %v", err)
	}
	h.noUntracked()
}

func TestChangeDataDirectoryCanBeCancelledAndRefusesBadTargets(t *testing.T) {
	h := newHarness(t)
	h.addTask("留下的任务")
	h.openSettings(t)

	// Cancelling the picker does nothing.
	h.sys.pickPath = ""
	h.chooseDataDir(t, func(h *harness) bool { return true })
	h.tt.Frame()
	if h.tt.HasText("更改数据目录？") || len(h.sys.dataDirs) != 0 || h.sys.relaunches != 0 {
		t.Errorf("cancelling the picker changed something: prompt %v, SetDataDir %v, relaunches %d",
			h.tt.HasText("更改数据目录？"), h.sys.dataDirs, h.sys.relaunches)
	}

	// A directory that already holds a database is refused, not overwritten.
	occupied := t.TempDir()
	if err := os.WriteFile(filepath.Join(occupied, "todo.db"), []byte("the other data"), 0o644); err != nil {
		t.Fatalf("put a database in the target: %v", err)
	}
	h.sys.pickPath = occupied
	h.chooseDataDir(t, func(h *harness) bool { return h.tt.HasText("已经有 todo.db") })
	if err := h.tt.Click("知道了"); err != nil {
		t.Fatalf("dismiss the notice: %v", err)
	}
	if data, _ := os.ReadFile(filepath.Join(occupied, "todo.db")); string(data) != "the other data" {
		t.Errorf("the other database in %s was overwritten", occupied)
	}
	if h.sys.relaunches != 0 {
		t.Errorf("relaunches = %d, want none", h.sys.relaunches)
	}

	// Picking the current directory is refused with a word.
	h.sys.pickPath = h.sys.dataDir
	h.chooseDataDir(t, func(h *harness) bool { return h.tt.HasText("数据目录未更改") })
	if err := h.tt.Click("知道了"); err != nil {
		t.Fatalf("dismiss the notice: %v", err)
	}

	// A picker that fails says why.
	h.sys.pickErr = errors.New("no dialog here")
	h.chooseDataDir(t, func(h *harness) bool { return h.tt.HasText("无法更改数据目录") })
	if !h.tt.HasText("no dialog here") {
		t.Errorf("the picker's error is not shown; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("知道了"); err != nil {
		t.Fatalf("dismiss the notice: %v", err)
	}
	h.sys.pickErr = nil

	// Cancel on the confirmation: nothing is copied, remembered or restarted.
	target := filepath.Join(t.TempDir(), "target")
	h.sys.pickPath = target
	h.chooseDataDir(t, func(h *harness) bool { return h.tt.HasText("更改数据目录？") })
	if err := h.tt.Click("取消"); err != nil {
		t.Fatalf("cancel the change: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "todo.db")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("cancelling still wrote a database into the target: %v", err)
	}
	if len(h.sys.dataDirs) != 0 || h.sys.relaunches != 0 {
		t.Errorf("cancelling changed something: SetDataDir %v, relaunches %d", h.sys.dataDirs, h.sys.relaunches)
	}

	// A copy that fails says why and switches nothing.
	blocked := filepath.Join(t.TempDir(), "blocked")
	if err := os.MkdirAll(blocked, 0o755); err != nil {
		t.Fatalf("make the blocked target: %v", err)
	}
	if err := os.WriteFile(filepath.Join(blocked, "todo.db"), []byte("x"), 0o644); err != nil {
		t.Fatalf("occupy the blocked target: %v", err)
	}
	h.sys.pickPath = blocked
	h.chooseDataDir(t, func(h *harness) bool { return h.tt.HasText("已经有 todo.db") })
	if err := h.tt.Click("知道了"); err != nil {
		t.Fatalf("dismiss the notice: %v", err)
	}
	if len(h.sys.dataDirs) != 0 || h.sys.relaunches != 0 {
		t.Errorf("a refused target switched something: SetDataDir %v, relaunches %d", h.sys.dataDirs, h.sys.relaunches)
	}
	h.noUntracked()
}

func TestChangeDataDirectoryWarnsAboutACloudFolder(t *testing.T) {
	h := newHarness(t)
	h.openSettings(t)
	h.sys.pickPath = filepath.Join(t.TempDir(), "OneDrive", "todo")
	h.chooseDataDir(t, func(h *harness) bool { return h.tt.HasText("更改数据目录？") })
	if !h.tt.HasText("云盘") {
		t.Errorf("the confirmation does not warn about a cloud-synced folder; texts %q", h.tt.Texts())
	}
	h.tt.Key(0, mui.KeyEscape)
	h.noUntracked()
}
