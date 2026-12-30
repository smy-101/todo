package ui

import (
	"context"
	"log"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

const projectViewPrefix = "project:"

func projectViewID(id string) string {
	return projectViewPrefix + id
}

func projectIDFromView(view string) (string, bool) {
	id, ok := strings.CutPrefix(view, projectViewPrefix)
	return id, ok && id != ""
}

func projectsEqual(a, b []core.Project) bool {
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

func (a *App) projectByID(id string) (core.Project, bool) {
	for _, project := range a.projects.Get() {
		if project.ID == id {
			return project, true
		}
	}
	return core.Project{}, false
}

func (a *App) peekProjectByID(id string) (core.Project, bool) {
	for _, project := range a.projects.Peek() {
		if project.ID == id {
			return project, true
		}
	}
	return core.Project{}, false
}

func (a *App) activeProjects() []core.Project {
	all := a.projects.Get()
	out := make([]core.Project, 0, len(all))
	for _, project := range all {
		if project.CompletedAt == nil {
			out = append(out, project)
		}
	}
	return out
}

func (a *App) completedProjects() []core.Project {
	all := a.projects.Get()
	out := make([]core.Project, 0, len(all))
	for _, project := range all {
		if project.CompletedAt != nil {
			out = append(out, project)
		}
	}
	return out
}

func (a *App) reloadProjects() {
	projects, err := a.svc.Projects(context.Background())
	if err != nil {
		log.Printf("ui: load projects: %v", err)
		return
	}
	a.projects.Set(projects)
	if goalID, ok := goalIDFromView(a.view.Peek()); ok {
		a.loadGoalDetail(goalID)
	}
}

func (a *App) projectSection() {
	mui.Show(a.creatingProject, func() {
		mui.Row().Style(draftRowStyle).Children(func() {
			mui.TextInput(a.projectDraft).
				Placeholder("新项目标题").
				OnSubmit(a.commitProjectDraft).
				OnFocusLeave(a.commitProjectDraft).
				Label("新项目标题").
				AutoFocus().
				Style(s.Grow(1))
		})
	})
	active := mui.NewMemoFunc(a.activeProjects, projectsEqual)
	mui.For(active, func(project core.Project) string { return project.ID }, a.projectItem)
	completed := mui.NewMemoFunc(a.completedProjects, projectsEqual)
	mui.Show(func() bool { return len(completed.Get()) > 0 }, func() {
		mui.SidebarSection("已完成项目", a.completedProjectsOpen, func() {
			mui.For(completed, func(project core.Project) string { return project.ID }, a.projectItem)
		})
	})
}

func (a *App) startCreatingProject() {
	a.projectDraft.Set("")
	a.creatingProject.Set(true)
}

func (a *App) commitProjectDraft() {
	if !a.creatingProject.Peek() {
		return
	}
	title := a.projectDraft.Peek()
	a.creatingProject.Set(false)
	a.projectDraft.Set("")
	if strings.TrimSpace(title) == "" {
		return
	}
	if _, err := a.svc.CreateProject(context.Background(), core.NewProject{Title: title}); err != nil {
		log.Printf("ui: create project: %v", err)
		return
	}
	a.reloadProjects()
}

func (a *App) projectItem(project core.Project) {
	mui.Show(func() bool { return a.renamingProject.Get() == project.ID }, func() {
		mui.Row().Style(draftRowStyle).Children(func() {
			mui.TextInput(a.renamingDraft).
				OnSubmit(a.commitRenameProject).
				OnFocusLeave(a.commitRenameProject).
				Label("重命名项目").
				AutoFocus().
				Style(s.Grow(1))
		})
	}, func() {
		item := mui.SidebarItem(projectViewID(project.ID), nil, project.Title)
		item.ContextMenu(func(m *mui.Menu) {
			m.Item("重命名").OnClick(func() { a.startRenamingProject(project.ID, project.Title) })
			if project.CompletedAt == nil {
				m.Item("完成项目").OnClick(func() { a.completeProject(project.ID) })
			}
			m.Item("归档").OnClick(func() { a.archiveProject(project.ID) })
			m.Separator()
			m.Item("删除项目").Danger().OnClick(func() { a.deleteProject(project.ID) })
		})
		item.OnDrop(func(v any, _ mui.Point) {
			taskID := a.lastDraggedTask
			if drag, ok := v.(taskDrag); ok {
				taskID = drag.ID
			}
			if taskID != "" {
				a.assignTaskToProject(taskID, project.ID)
			}
		})
		a.quietChosen(item, projectViewID(project.ID))
		if project.Deadline != "" {
			// The date is quiet, a little faded, and reads on the accent of
			// the chosen item too, as it takes the item's own text color;
			// once past, it and 逾期 are a Danger chip.
			if a.svc.ProjectDeadlineOverdue(project) {
				item.Children(func() {
					mui.Box().Style(dangerChipStyle, s.Padding(0, space1+2), s.FontSize(fontMicro), s.Gap(space1)).
						Children(func() {
							mui.Text(project.Deadline)
							mui.Text("逾期")
						})
				})
			} else {
				item.Children(func() {
					mui.Text(project.Deadline).Style(s.FontSize(fontMicro), s.NoShrink(true), s.Opacity(0.65))
				})
			}
		}
	})
}

func (a *App) startRenamingProject(id, title string) {
	a.renamingDraft.Set(title)
	a.renamingProject.Set(id)
}

func (a *App) commitRenameProject() {
	id := a.renamingProject.Peek()
	if id == "" {
		return
	}
	title := a.renamingDraft.Peek()
	a.renamingProject.Set("")
	a.renamingDraft.Set("")
	if strings.TrimSpace(title) == "" {
		return
	}
	if _, err := a.svc.UpdateProject(context.Background(), id, core.ProjectPatch{Title: &title}); err != nil {
		log.Printf("ui: rename project: %v", err)
		return
	}
	a.reloadProjects()
	a.reload()
}

func (a *App) completeProject(id string) {
	if _, err := a.svc.CompleteProject(context.Background(), id); err != nil {
		log.Printf("ui: complete project: %v", err)
		return
	}
	a.reloadProjects()
}

func (a *App) archiveProject(id string) {
	if _, err := a.svc.ArchiveProject(context.Background(), id); err != nil {
		log.Printf("ui: archive project: %v", err)
		return
	}
	if a.view.Peek() == projectViewID(id) {
		a.selected.Set("")
		a.view.Set(viewInbox)
	}
	a.reloadProjects()
}

func (a *App) deleteProject(id string) {
	if _, err := a.svc.DeleteProject(context.Background(), id); err != nil {
		log.Printf("ui: delete project: %v", err)
		return
	}
	if a.view.Peek() == projectViewID(id) {
		a.selected.Set("")
		a.view.Set(viewInbox)
	} else {
		a.reload()
	}
	a.reloadProjects()
}

func (a *App) projectSelect() mui.Element {
	options := func() []string {
		all := a.projects.Peek()
		out := make([]string, 0, len(all)+1)
		out = append(out, "")
		for _, project := range all {
			out = append(out, project.ID)
		}
		if selected := a.selectedProject.Peek(); selected != "" {
			found := false
			for _, project := range all {
				if project.ID == selected {
					found = true
					break
				}
			}
			if !found {
				out = append(out, selected)
			}
		}
		return out
	}
	name := func(id string) string {
		if id == "" {
			return "无项目"
		}
		for _, project := range a.projects.Peek() {
			if project.ID == id {
				return project.Title
			}
		}
		return "已归档项目"
	}
	return mui.SelectNamed(a.selectedProject, options, name).
		Label("所属项目").
		Style(s.Grow(1), s.MinWidth(0))
}

func (a *App) loadTaskProject(id, _ string) {
	if id == "" {
		a.selectedProject.Set("")
		return
	}
	project, ok, err := a.svc.ProjectForTask(context.Background(), id)
	if err != nil {
		log.Printf("ui: find project of task: %v", err)
		return
	}
	target := ""
	if ok {
		target = project.ID
	}
	a.selectedProject.Set(target)
}

func (a *App) persistSelectedProject(projectID string) {
	id := a.selected.Peek()
	if id == "" {
		return
	}
	current := ""
	if project, ok, err := a.svc.ProjectForTask(context.Background(), id); err == nil && ok {
		current = project.ID
	}
	if projectID == current {
		return
	}
	parent := core.TaskParent{}
	if projectID != "" {
		parent = core.TaskParent{Type: core.ParentProject, ID: projectID}
	}
	if _, err := a.svc.MoveTask(context.Background(), id, parent); err != nil {
		log.Printf("ui: move task to project: %v", err)
		a.loadTaskProject(id, "")
		return
	}
	a.reload()
}

func (a *App) projectDeadlineField(projectID string) mui.Element {
	open := mui.NewSignal(false)
	anchor := mui.Button("").
		Label(func() string { return "项目截止日：" + a.projectTitle(projectID) }).
		Style(
			chipStyle,
			s.Dynamic(func() s.Attr {
				if project, ok := a.projectByID(projectID); ok && a.svc.ProjectDeadlineOverdue(project) {
					return s.TextColor(s.Palette.Danger)
				}
				return s.TextColor(s.Palette.Text)
			}),
		).
		OnClick(func() { open.Set(!open.Peek()) }).
		Children(func() {
			mui.Text(func() string {
				project, ok := a.projectByID(projectID)
				if !ok || project.Deadline == "" {
					return "截止日：未设置"
				}
				return "截止日：" + project.Deadline
			})
		})
	mui.Popover(anchor, open, func(mui.Element) {
		day := mui.NewSignal(a.projectPickerDay(projectID))
		mui.Calendar(day).
			Browse().
			OnChoose(func(chosen time.Time) {
				open.Set(false)
				a.setProjectDeadline(projectID, chosen.Format(calendarDateLayout))
			}).
			Focus()
		mui.Button("清除").OnClick(func() {
			open.Set(false)
			a.setProjectDeadline(projectID, "")
		})
	})
	return anchor
}

func (a *App) projectTitle(projectID string) string {
	if project, ok := a.projectByID(projectID); ok {
		return project.Title
	}
	return "项目"
}

func (a *App) projectPickerDay(projectID string) time.Time {
	if project, ok := a.peekProjectByID(projectID); ok && project.Deadline != "" {
		if day, err := time.Parse(calendarDateLayout, project.Deadline); err == nil {
			return day
		}
	}
	day, err := time.Parse(calendarDateLayout, a.svc.TodayDate())
	if err != nil {
		return time.Now()
	}
	return day
}

func (a *App) setProjectDeadline(projectID, value string) {
	if _, err := a.svc.UpdateProject(context.Background(), projectID, core.ProjectPatch{Deadline: &value}); err != nil {
		log.Printf("ui: set project deadline: %v", err)
		return
	}
	a.reloadProjects()
}

func (a *App) askCompleteProject(taskID string) {
	ctx := context.Background()
	project, ok, err := a.svc.ProjectForTask(ctx, taskID)
	if err != nil || !ok {
		return
	}
	if project.Deleted || project.CompletedAt != nil || project.ArchivedAt != nil {
		return
	}
	can, err := a.svc.ProjectCanComplete(ctx, project.ID)
	if err != nil || !can {
		return
	}
	a.completePromptProject.Set(project.ID)
	a.completePromptTitle.Set(project.Title)
	a.completePrompt.Set(true)
}

func (a *App) completeProjectPrompt() {
	mui.AlertDialog(
		a.completePrompt,
		"是否把项目标为完成？",
		func() string {
			return "项目「" + a.completePromptTitle.Get() + "」的子项已全部完成"
		},
		mui.AlertButton{
			Label: "是",
			OnClick: func() {
				a.completeProject(a.completePromptProject.Peek())
			},
		},
		mui.AlertButton{Label: "否"},
	)
}
