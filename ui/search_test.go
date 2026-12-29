package ui_test

import (
	"context"
	"testing"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

func TestCtrlFSearchFiltersByTitleNotesAttachmentNameAndClearRestores(t *testing.T) {
	h := newHarness(t)
	h.addTask("Buy Milk")
	notesTask, err := h.svc.CreateTask(context.Background(), core.NewTask{
		Title: "写报告",
		Notes: "提到 Apples 的段落",
	})
	if err != nil {
		t.Fatalf("create notes task: %v", err)
	}
	attachTask, err := h.svc.CreateTask(context.Background(), core.NewTask{Title: "预算材料"})
	if err != nil {
		t.Fatalf("create attachment task: %v", err)
	}
	if _, err := h.svc.AddAttachment(context.Background(), attachTask.ID, core.NewAttachment{
		Path: writeTestFile(t, t.TempDir(), "Budget-2027.xlsx", "budget sheet"),
	}); err != nil {
		t.Fatalf("add attachment: %v", err)
	}
	h.addTask("无关任务")

	h.tt.Key(mui.Cmd, mui.KeyF)
	if !h.tt.Focused("搜索") {
		t.Fatalf("Ctrl+F did not focus the search field; texts %q", h.tt.Texts())
	}
	h.tt.Type("milk")
	if !h.tt.HasExactText("Buy Milk") {
		t.Errorf("title match missing; texts %q", h.tt.Texts())
	}
	for _, hidden := range []string{"写报告", "预算材料", "无关任务"} {
		if h.tt.HasExactText(hidden) {
			t.Errorf("search milk still shows %q; texts %q", hidden, h.tt.Texts())
		}
	}

	// Case-insensitive notes match.
	h.tt.Key(mui.Cmd, mui.KeyF)
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("APPLES")
	if !h.tt.HasExactText("写报告") {
		t.Errorf("notes match missing; texts %q", h.tt.Texts())
	}
	if h.tt.HasExactText("Buy Milk") || h.tt.HasExactText("预算材料") {
		t.Errorf("notes search leaked other tasks; texts %q", h.tt.Texts())
	}

	// Attachment name match, ignoring case.
	h.tt.Key(mui.Cmd, mui.KeyF)
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("budget")
	if !h.tt.HasExactText("预算材料") {
		t.Errorf("attachment-name match missing; texts %q", h.tt.Texts())
	}
	if h.tt.HasExactText("Buy Milk") || h.tt.HasExactText("写报告") {
		t.Errorf("attachment search leaked other tasks; texts %q", h.tt.Texts())
	}

	// Clearing the query restores the whole list.
	if err := h.tt.Click("清除搜索"); err != nil {
		t.Fatalf("clear search: %v", err)
	}
	for _, title := range []string{"Buy Milk", "写报告", "预算材料", "无关任务"} {
		if !h.tt.HasExactText(title) {
			t.Errorf("after clear %q missing; texts %q", title, h.tt.Texts())
		}
	}

	// Esc closes the search box and restores the list.
	h.tt.Key(mui.Cmd, mui.KeyF)
	h.tt.Type("nomatch")
	if h.tt.HasExactText("Buy Milk") {
		t.Fatalf("search nomatch still showed tasks; texts %q", h.tt.Texts())
	}
	h.tt.Key(0, mui.KeyEscape)
	if _, ok := h.tt.Find("搜索"); ok {
		t.Errorf("search box still shown after Esc; texts %q", h.tt.Texts())
	}
	if h.tt.HasExactText("清除搜索") {
		t.Errorf("clear-search button still shown after Esc; texts %q", h.tt.Texts())
	}
	for _, title := range []string{"Buy Milk", "写报告", "预算材料", "无关任务"} {
		if !h.tt.HasExactText(title) {
			t.Errorf("after Esc %q missing; texts %q", title, h.tt.Texts())
		}
	}
	_ = notesTask
	h.noUntracked()
}
