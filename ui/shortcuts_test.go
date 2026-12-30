package ui_test

import (
	"context"
	"testing"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// shortcutDialogShown reports whether the shortcut dialog is open: it is
// the only place that lists Ctrl+Alt+B (the window's footer has a 快捷键
// button of its own).
func shortcutDialogShown(tt *mui.Tester) bool {
	return tt.HasExactText("Ctrl+Alt+B")
}

func TestQuestionMarkOpensShortcutDialogListingEveryShortcut(t *testing.T) {
	h := newHarness(t)

	h.tt.Key(mui.Shift, mui.KeySlash)
	if !shortcutDialogShown(h.tt) {
		t.Fatalf("? did not open the shortcut dialog; texts %q", h.tt.Texts())
	}
	for _, keys := range []string{
		"Enter", "Space", "Ctrl+E", "Delete",
		"Ctrl+1…7", "Ctrl+1", "Ctrl+2", "Ctrl+3", "Ctrl+4", "Ctrl+5", "Ctrl+6", "Ctrl+7",
		"Ctrl+F", "Ctrl+→", "Ctrl+←", "Ctrl+V", "Ctrl+,", "Ctrl+Alt+B", "?", "Esc",
	} {
		if !h.tt.HasExactText(keys) {
			t.Errorf("shortcut dialog missing key %q; texts %q", keys, h.tt.Texts())
		}
	}
	for _, action := range []string{"新建任务", "完成选中任务", "编辑选中任务标题", "软删除选中任务", "搜索当前列表", "打开设置", "备份数据到 zip"} {
		if !h.tt.HasText(action) {
			t.Errorf("shortcut dialog missing action %q; texts %q", action, h.tt.Texts())
		}
	}
	if err := h.tt.Click("关闭"); err != nil {
		t.Fatalf("close shortcuts dialog: %v", err)
	}
	if shortcutDialogShown(h.tt) {
		t.Errorf("shortcut dialog still shown after closing; texts %q", h.tt.Texts())
	}

	// ? toggles it open again, and Escape closes the dialog.
	h.tt.Key(mui.Shift, mui.KeySlash)
	if !shortcutDialogShown(h.tt) {
		t.Fatalf("second ? did not open the shortcut dialog; texts %q", h.tt.Texts())
	}
	h.tt.Key(0, mui.KeyEscape)
	if shortcutDialogShown(h.tt) {
		t.Errorf("Escape did not close the shortcut dialog; texts %q", h.tt.Texts())
	}
	// The footer's button opens it too, and its 关闭 closes it.
	if err := h.tt.Click("快捷键"); err != nil {
		t.Fatalf("open the shortcuts from the footer: %v", err)
	}
	if !shortcutDialogShown(h.tt) {
		t.Fatalf("the footer's 快捷键 did not open the dialog; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("关闭"); err != nil {
		t.Fatalf("close shortcuts dialog: %v", err)
	}
	if shortcutDialogShown(h.tt) {
		t.Errorf("shortcut dialog still shown after closing; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestCtrlEEditsSelectedTaskTitle(t *testing.T) {
	h := newHarness(t)
	task := h.addTask("旧标题")

	if err := h.tt.Click("旧标题"); err != nil {
		t.Fatalf("select task: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyE)
	if active, _ := h.tt.TextInputActive(); !active {
		t.Fatalf("Ctrl+E did not start inline editing; texts %q", h.tt.Texts())
	}
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("新标题")
	h.tt.Key(0, mui.KeyEnter)

	if got := h.stored(task.ID).Title; got != "新标题" {
		t.Errorf("title after Ctrl+E edit = %q, want 新标题", got)
	}
	if !h.tt.HasExactText("新标题") || h.tt.HasExactText("旧标题") {
		t.Errorf("list after Ctrl+E edit texts %q, want 新标题", h.tt.Texts())
	}
	h.noUntracked()

	h.restart()
	if !h.tt.HasExactText("新标题") {
		t.Errorf("edited title missing after restart; texts %q", h.tt.Texts())
	}
}

func TestSidebarDeleteGoalMovesGoalToTrash(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()
	h.createGoal(core.NewGoal{Title: "待删目标", TargetMonth: "2026-12"})
	h.restart()

	if err := h.tt.RightClick("待删目标"); err != nil {
		t.Fatalf("right-click goal: %v", err)
	}
	if err := h.tt.ChooseMenuItem("删除目标"); err != nil {
		t.Fatalf("choose delete goal: %v", err)
	}
	if h.tt.HasExactText("待删目标") {
		t.Errorf("deleted goal still in sidebar; texts %q", h.tt.Texts())
	}
	trash, err := h.svc.TrashGoals(context.Background())
	if err != nil || len(trash) != 1 || trash[0].Title != "待删目标" {
		t.Errorf("trash goals = %+v, err %v, want 待删目标", trash, err)
	}
	if err := h.tt.Click("回收站"); err != nil {
		t.Fatalf("open Trash: %v", err)
	}
	if !h.tt.HasExactText("待删目标") {
		t.Errorf("deleted goal not listed in Trash; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}
