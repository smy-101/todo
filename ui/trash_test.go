package ui_test

import (
	"context"
	"errors"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

func TestTrashViewListsRestoresAndGatesPurgeButtons(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()
	task := h.addTask("旧任务")
	project := h.createProject("旧项目")
	projectTask := h.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "项目子任务")
	goal := h.createGoal(core.NewGoal{Title: "旧目标", TargetMonth: "2026-12"})

	if _, err := h.svc.DeleteTask(context.Background(), task.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	if _, err := h.svc.DeleteProject(context.Background(), project.ID); err != nil {
		t.Fatalf("delete project: %v", err)
	}
	if _, err := h.svc.DeleteGoal(context.Background(), goal.ID); err != nil {
		t.Fatalf("delete goal: %v", err)
	}
	h.restart()

	if err := h.tt.Click("回收站"); err != nil {
		t.Fatalf("open Trash from sidebar: %v", err)
	}
	if got := exactCount(h.tt, "回收站"); got != 2 {
		t.Errorf("回收站 texts = %d, want sidebar item and heading; texts %q", got, h.tt.Texts())
	}
	if !h.tt.HasExactText("4 项") {
		t.Errorf("Trash heading is missing its count; texts %q", h.tt.Texts())
	}
	for _, title := range []string{"旧任务", "旧项目", "项目子任务", "旧目标"} {
		if !h.tt.HasExactText(title) {
			t.Errorf("Trash is missing %q; texts %q", title, h.tt.Texts())
		}
	}
	for _, label := range []string{"彻底清除：旧任务", "彻底清除：旧项目", "彻底清除：旧目标"} {
		info, ok := h.tt.AccessByRole(mui.RoleButton, label)
		if !ok {
			t.Fatalf("purge button %q not found; texts %q", label, h.tt.Texts())
		}
		if !info.Disabled {
			t.Errorf("purge button %q is enabled before 30 days", label)
		}
	}

	// Restore a Task: it leaves the Trash and returns to the Inbox.
	if err := h.tt.Click("恢复：旧任务"); err != nil {
		t.Fatalf("restore task: %v", err)
	}
	if got := titles(h.inbox()); len(got) != 1 || got[0] != "旧任务" {
		t.Errorf("inbox after restoring task = %v, want 旧任务", got)
	}
	if h.tt.HasExactText("旧任务") {
		t.Errorf("restored task still listed in Trash; texts %q", h.tt.Texts())
	}

	// Restore a Project: it and its Task return to the sidebar and project view.
	if err := h.tt.Click("恢复：旧项目"); err != nil {
		t.Fatalf("restore project: %v", err)
	}
	if got := projectNames(h.projects()); len(got) != 1 || got[0] != "旧项目" {
		t.Errorf("projects after restoring project = %v, want 旧项目", got)
	}
	if got := h.projectTasks(project.ID); len(got) != 1 || got[0].ID != projectTask.ID {
		t.Errorf("project tasks after restoring project = %v, want cascaded task", got)
	}
	if !h.tt.HasText("旧项目") {
		t.Errorf("restored project missing from sidebar; texts %q", h.tt.Texts())
	}

	// Restore a Goal: it returns to the sidebar goal list.
	if err := h.tt.Click("恢复：旧目标"); err != nil {
		t.Fatalf("restore goal: %v", err)
	}
	if got := h.goals(); len(got) != 1 || got[0].ID != goal.ID {
		t.Errorf("goals after restoring goal = %+v, want 旧目标", got)
	}
	if !h.tt.HasText("旧目标") {
		t.Errorf("restored goal missing from sidebar; texts %q", h.tt.Texts())
	}
	if !h.tt.HasExactText("回收站是空的") {
		t.Errorf("Trash not empty after restoring everything; texts %q", h.tt.Texts())
	}

	// After 30 days in the Trash the purge button becomes enabled; it asks
	// before purging, with 取消 focused, and purges once confirmed.
	if _, err := h.svc.DeleteTask(context.Background(), task.ID); err != nil {
		t.Fatalf("delete task again: %v", err)
	}
	h.now = h.now.Add(30 * 24 * time.Hour)
	h.restart()
	if err := h.tt.Click("回收站"); err != nil {
		t.Fatalf("reopen Trash: %v", err)
	}
	info, ok := h.tt.AccessByRole(mui.RoleButton, "彻底清除：旧任务")
	if !ok {
		t.Fatalf("purge button for old task not found; texts %q", h.tt.Texts())
	}
	if info.Disabled {
		t.Fatal("purge button still disabled at 30 days")
	}
	if err := h.tt.Click("彻底清除：旧任务"); err != nil {
		t.Fatalf("ask to purge old task: %v", err)
	}
	if !h.tt.HasExactText("彻底清除？") || !h.tt.Focused("取消") {
		t.Fatalf("purge confirmation missing or without the focus on 取消; texts %q", h.tt.Texts())
	}
	// Cancelling keeps the Task.
	if err := h.tt.Click("取消"); err != nil {
		t.Fatalf("cancel purge: %v", err)
	}
	if _, err := h.store.GetTask(context.Background(), task.ID); err != nil {
		t.Fatalf("cancelled purge removed the task: %v", err)
	}
	if !h.tt.HasExactText("旧任务") {
		t.Fatalf("task missing from Trash after cancelling; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("彻底清除：旧任务"); err != nil {
		t.Fatalf("ask to purge old task again: %v", err)
	}
	if err := h.tt.Click("彻底清除"); err != nil {
		t.Fatalf("confirm purge: %v", err)
	}
	if _, err := h.store.GetTask(context.Background(), task.ID); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("purged task err = %v, want ErrNotFound", err)
	}
	if h.tt.HasExactText("旧任务") {
		t.Errorf("purged task still shown; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestTrashRestoreAllButtonRestoresEveryEntity(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()
	task := h.addTask("全部恢复任务")
	project := h.createProject("全部恢复项目")
	projectTask := h.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "全部恢复项目任务")
	goal := h.createGoal(core.NewGoal{Title: "全部恢复目标", TargetMonth: "2026-12"})
	for _, err := range []error{
		func() error {
			_, err := h.svc.DeleteTask(context.Background(), task.ID)
			return err
		}(),
		func() error {
			_, err := h.svc.DeleteProject(context.Background(), project.ID)
			return err
		}(),
		func() error {
			_, err := h.svc.DeleteGoal(context.Background(), goal.ID)
			return err
		}(),
	} {
		if err != nil {
			t.Fatalf("delete entity: %v", err)
		}
	}
	h.restart()
	if err := h.tt.Click("回收站"); err != nil {
		t.Fatalf("open Trash: %v", err)
	}
	// 全部恢复 sits in the header's more menu.
	h.chooseMore("全部恢复")
	if got := titles(h.inbox()); len(got) != 1 || got[0] != "全部恢复任务" {
		t.Errorf("inbox after restore all = %v, want 全部恢复任务", got)
	}
	if got := projectNames(h.projects()); len(got) != 1 || got[0] != "全部恢复项目" {
		t.Errorf("projects after restore all = %v, want 全部恢复项目", got)
	}
	if got := h.projectTasks(project.ID); len(got) != 1 || got[0].ID != projectTask.ID {
		t.Errorf("project tasks after restore all = %v, want cascaded task", got)
	}
	if got := h.goals(); len(got) != 1 || got[0].ID != goal.ID {
		t.Errorf("goals after restore all = %+v, want 全部恢复目标", got)
	}
	if !h.tt.HasExactText("回收站是空的") {
		t.Errorf("Trash not empty after restore all; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}
