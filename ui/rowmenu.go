package ui

import (
	"context"
	"log"

	mui "github.com/egoist/mygo/ui"
)

// taskRowMenu is the context menu of a task row: what the row does without
// dragging or hunting for its buttons. 上移 and 下移 order the Task among
// its siblings where dragging does (WCAG 2.2's Dragging Movements: a
// pointer-free way to reorder); an Overdue Task of a periodic view rolls
// over; the dates take a shortcut; 完成 and 删除 are the row's keys.
func (a *App) taskRowMenu(item taskRowItem, m *mui.Menu) {
	task := item.Task
	view := a.view.Peek()
	if canReorder(view) {
		m.Item("上移").Shortcut(mui.Alt, mui.KeyUp).OnClick(func() { a.nudgeTask(task.ID, -1) })
		m.Item("下移").Shortcut(mui.Alt, mui.KeyDown).OnClick(func() { a.nudgeTask(task.ID, 1) })
		m.Separator()
	}
	if task.CompletedAt == nil {
		if item.Rollover {
			m.Item(a.rolloverTaskLabel()).OnClick(func() { a.rolloverTask(task.ID) })
		} else if view != viewCompleted && a.svc.TaskOverdue(task) {
			m.Item("改到今天").OnClick(func() { a.setDate(task.ID, datePlanned, a.svc.TodayDate()) })
		}
		m.Item("完成").Shortcut(0, mui.KeySpace).OnClick(func() { a.completeTask(task.ID) })
	} else {
		m.Item("取消完成").Shortcut(0, mui.KeySpace).OnClick(func() { a.reopenTask(task.ID) })
	}
	m.Submenu("计划日", func(m *mui.Menu) { a.dateShortcuts(m, task.ID, datePlanned) })
	m.Submenu("截止日", func(m *mui.Menu) { a.dateShortcuts(m, task.ID, dateDeadline) })
	m.Separator()
	m.Item("删除").Danger().Shortcut(0, mui.KeyDelete).OnClick(func() { a.deleteTask(task.ID) })
}

// completeTask completes a Task: the view reloads (a Recurring Task adds
// its next instance), a toast says it is done, and a Project whose subtasks
// are then all done asks to be completed too.
func (a *App) completeTask(id string) {
	if id == "" {
		return
	}
	task, ok := a.taskByID(id)
	if !ok || task.CompletedAt != nil {
		return
	}
	updated, err := a.svc.CompleteTask(context.Background(), id)
	if err != nil {
		log.Printf("ui: complete task: %v", err)
		return
	}
	a.toast("已完成：" + task.Title)
	a.reload()
	a.askCompleteProject(updated.ID)
}

// reopenTask clears a Task's completion, so a checked box can be unchecked
// (Space on a completed Task does the same); the view reloads and a toast
// says it is undone.
func (a *App) reopenTask(id string) {
	if id == "" {
		return
	}
	task, ok := a.taskByID(id)
	if !ok || task.CompletedAt == nil {
		return
	}
	if _, err := a.svc.ReopenTask(context.Background(), id); err != nil {
		log.Printf("ui: reopen task: %v", err)
		return
	}
	a.toast("已取消完成：" + task.Title)
	a.reload()
}

// deleteTask soft-deletes a Task; the toast's 撤销 restores it, as the
// Trash would.
func (a *App) deleteTask(id string) {
	if id == "" {
		return
	}
	task, ok := a.peekTaskByID(id)
	if !ok {
		return
	}
	if _, err := a.svc.DeleteTask(context.Background(), id); err != nil {
		log.Printf("ui: delete task: %v", err)
		return
	}
	if a.selected.Peek() == id {
		a.selected.Set("")
	}
	a.reload()
	a.toastAction("已删除："+task.Title, "撤销", func() { a.restoreDeletedTask(task.ID) })
}

// restoreDeletedTask undoes a soft delete from its toast.
func (a *App) restoreDeletedTask(id string) {
	if _, err := a.svc.RestoreTask(context.Background(), id); err != nil {
		log.Printf("ui: restore task: %v", err)
		a.toast("无法撤销删除")
		return
	}
	a.reload()
}

// rolloverTaskLabel names the Rollover of one Task in the current view,
// for the row's menu and button.
func (a *App) rolloverTaskLabel() string {
	if a.view.Peek() == viewMonth {
		return "顺延到下月 1 号"
	}
	return "顺延到下周一"
}

// rolloverTargetName is where the Rollover of the current periodic view
// moves a Task to, as a toast says it.
func (a *App) rolloverTargetName() string {
	if a.view.Peek() == viewMonth {
		return "下月 1 号"
	}
	return "下周一"
}
