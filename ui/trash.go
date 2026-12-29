package ui

import (
	"context"
	"log"
	"time"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

var trashRowStyle = s.Of(
	s.Direction(s.Horizontal),
	s.Align(s.Center),
	s.Gap(8),
	s.Padding(4, 8),
	s.Radius(6),
	s.BorderWidth(1),
	s.BorderColor(s.Palette.Border),
)

func (a *App) loadTrash() {
	ctx := context.Background()
	tasks, err := a.svc.Trash(ctx)
	if err != nil {
		log.Printf("ui: load trash tasks: %v", err)
		return
	}
	projects, err := a.svc.TrashProjects(ctx)
	if err != nil {
		log.Printf("ui: load trash projects: %v", err)
		return
	}
	goals, err := a.svc.TrashGoals(ctx)
	if err != nil {
		log.Printf("ui: load trash goals: %v", err)
		return
	}
	a.trashTasks.Set(tasks)
	a.trashProjects.Set(projects)
	a.trashGoals.Set(goals)
}

func trashDeletedLabel(deletedAt *time.Time) string {
	if deletedAt == nil {
		return "删除时间未知"
	}
	return "删除于 " + deletedAt.Local().Format("2006-01-02 15:04")
}

func (a *App) trashPane() {
	tasks := mui.NewMemoFunc(func() []core.Task { return a.trashTasks.Get() }, tasksEqual)
	projects := mui.NewMemoFunc(func() []core.Project { return a.trashProjects.Get() }, projectsEqual)
	goals := mui.NewMemoFunc(func() []core.Goal { return a.trashGoals.Get() }, goalsEqual)
	mui.Column().Style(reviewPaneStyle).Children(func() {
		mui.Show(func() bool {
			return len(tasks.Get()) == 0 && len(projects.Get()) == 0 && len(goals.Get()) == 0
		}, func() {
			mui.Text("回收站是空的").Style(emptyStyle)
		})
		mui.Show(func() bool { return len(tasks.Get()) > 0 }, func() {
			mui.Text("任务").Style(reviewBlockStyle)
			mui.For(tasks, func(task core.Task) string { return task.ID }, a.trashTaskRow)
		})
		mui.Show(func() bool { return len(projects.Get()) > 0 }, func() {
			mui.Text("项目").Style(reviewBlockStyle)
			mui.For(projects, func(project core.Project) string { return project.ID }, a.trashProjectRow)
		})
		mui.Show(func() bool { return len(goals.Get()) > 0 }, func() {
			mui.Text("目标").Style(reviewBlockStyle)
			mui.For(goals, func(goal core.Goal) string { return goal.ID }, a.trashGoalRow)
		})
	})
}

func (a *App) trashTaskRow(task core.Task) {
	mui.Row().Style(trashRowStyle).Children(func() {
		mui.Text("任务").Style(mutedStyle, s.NoShrink(true))
		mui.Text(task.Title).Style(s.FontSize(13), s.Grow(1), s.MinWidth(0))
		mui.Text(trashDeletedLabel(task.DeletedAt)).Style(mutedStyle, s.NoShrink(true))
		mui.Button("恢复").
			Label("恢复：" + task.Title).
			OnClick(func() { a.restoreTrashTask(task.ID) })
		mui.Button("彻底清除").
			Label("彻底清除：" + task.Title).
			Disabled(!a.svc.CanPurge(task.DeletedAt)).
			OnClick(func() { a.purgeTrashTask(task.ID) })
	})
}

func (a *App) trashProjectRow(project core.Project) {
	mui.Row().Style(trashRowStyle).Children(func() {
		mui.Text("项目").Style(mutedStyle, s.NoShrink(true))
		mui.Text(project.Title).Style(s.FontSize(13), s.Grow(1), s.MinWidth(0))
		mui.Text(trashDeletedLabel(project.DeletedAt)).Style(mutedStyle, s.NoShrink(true))
		mui.Button("恢复").
			Label("恢复：" + project.Title).
			OnClick(func() { a.restoreTrashProject(project.ID) })
		mui.Button("彻底清除").
			Label("彻底清除：" + project.Title).
			Disabled(!a.svc.CanPurge(project.DeletedAt)).
			OnClick(func() { a.purgeTrashProject(project.ID) })
	})
}

func (a *App) trashGoalRow(goal core.Goal) {
	mui.Row().Style(trashRowStyle).Children(func() {
		mui.Text("目标").Style(mutedStyle, s.NoShrink(true))
		mui.Text(goal.Title).Style(s.FontSize(13), s.Grow(1), s.MinWidth(0))
		mui.Text(trashDeletedLabel(goal.DeletedAt)).Style(mutedStyle, s.NoShrink(true))
		mui.Button("恢复").
			Label("恢复：" + goal.Title).
			OnClick(func() { a.restoreTrashGoal(goal.ID) })
		mui.Button("彻底清除").
			Label("彻底清除：" + goal.Title).
			Disabled(!a.svc.CanPurge(goal.DeletedAt)).
			OnClick(func() { a.purgeTrashGoal(goal.ID) })
	})
}

func (a *App) restoreTrashTask(id string) {
	if _, err := a.svc.RestoreTask(context.Background(), id); err != nil {
		log.Printf("ui: restore task: %v", err)
		return
	}
	a.loadTrash()
}

func (a *App) restoreTrashProject(id string) {
	if _, err := a.svc.RestoreProject(context.Background(), id); err != nil {
		log.Printf("ui: restore project: %v", err)
		return
	}
	a.loadTrash()
	a.reloadProjects()
}

func (a *App) restoreTrashGoal(id string) {
	if _, err := a.svc.RestoreGoal(context.Background(), id); err != nil {
		log.Printf("ui: restore goal: %v", err)
		return
	}
	a.loadTrash()
	a.reloadGoals()
}

func (a *App) purgeTrashTask(id string) {
	if err := a.svc.PurgeTask(context.Background(), id); err != nil {
		log.Printf("ui: purge task: %v", err)
		return
	}
	a.loadTrash()
}

func (a *App) purgeTrashProject(id string) {
	if err := a.svc.PurgeProject(context.Background(), id); err != nil {
		log.Printf("ui: purge project: %v", err)
		return
	}
	a.loadTrash()
	a.reloadProjects()
}

func (a *App) purgeTrashGoal(id string) {
	if err := a.svc.PurgeGoal(context.Background(), id); err != nil {
		log.Printf("ui: purge goal: %v", err)
		return
	}
	a.loadTrash()
	a.reloadGoals()
}

func (a *App) restoreAllFromTrash() {
	if err := a.svc.RestoreAllFromTrash(context.Background()); err != nil {
		log.Printf("ui: restore all from trash: %v", err)
		return
	}
	a.loadTrash()
	a.reloadProjects()
	a.reloadGoals()
}
