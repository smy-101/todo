package ui_test

import (
	"context"
	"slices"
	"testing"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

func (h *harness) createProject(title string) core.Project {
	h.t.Helper()
	project, err := h.svc.CreateProject(context.Background(), core.NewProject{Title: title})
	if err != nil {
		h.t.Fatalf("create project %q: %v", title, err)
	}
	return project
}

func (h *harness) projects() []core.Project {
	h.t.Helper()
	projects, err := h.svc.Projects(context.Background())
	if err != nil {
		h.t.Fatalf("projects: %v", err)
	}
	return projects
}

func (h *harness) trashProjects() []core.Project {
	h.t.Helper()
	projects, err := h.svc.TrashProjects(context.Background())
	if err != nil {
		h.t.Fatalf("trash projects: %v", err)
	}
	return projects
}

func (h *harness) projectTasks(projectID string) []core.Task {
	h.t.Helper()
	tasks, err := h.svc.ProjectTasks(context.Background(), projectID)
	if err != nil {
		h.t.Fatalf("project tasks: %v", err)
	}
	return tasks
}

func (h *harness) createTaskIn(parent core.TaskParent, title string) core.Task {
	h.t.Helper()
	task, err := h.svc.CreateTask(context.Background(), core.NewTask{
		Title:      title,
		ParentType: parent.Type,
		ParentID:   parent.ID,
	})
	if err != nil {
		h.t.Fatalf("create task %q: %v", title, err)
	}
	return task
}

func (h *harness) setProjectDeadline(id, deadline string) {
	h.t.Helper()
	if _, err := h.svc.UpdateProject(context.Background(), id, core.ProjectPatch{Deadline: &deadline}); err != nil {
		h.t.Fatalf("set project deadline: %v", err)
	}
}

func directChildren(tasks []core.Task, parent core.TaskParent) []core.Task {
	var out []core.Task
	for _, task := range tasks {
		if task.ParentType == parent.Type && task.ParentID == parent.ID {
			out = append(out, task)
		}
	}
	return out
}

func projectNames(projects []core.Project) []string {
	out := make([]string, len(projects))
	for i, project := range projects {
		out[i] = project.Title
	}
	return out
}

func TestSidebarCreatesRenamesCompletesAndArchivesProjects(t *testing.T) {
	h := newHarness(t)

	if err := h.tt.Click("新建项目"); err != nil {
		t.Fatalf("click new project action: %v", err)
	}
	if !h.tt.Focused("新项目标题") {
		t.Fatalf("new project input not focused; texts %q", h.tt.Texts())
	}
	h.tt.Type("项目甲")
	h.tt.Key(0, mui.KeyEnter)
	if got, want := projectNames(h.projects()), []string{"项目甲"}; !slices.Equal(got, want) {
		t.Fatalf("projects = %v, want %v", got, want)
	}
	if !h.tt.HasText("项目甲") {
		t.Fatalf("created project not shown in sidebar; texts %q", h.tt.Texts())
	}

	if err := h.tt.RightClick("项目甲"); err != nil {
		t.Fatalf("right-click project: %v", err)
	}
	if menu := h.tt.Menu(); !slices.Contains(menu, "重命名") || !slices.Contains(menu, "完成项目") || !slices.Contains(menu, "归档") {
		t.Fatalf("project menu = %v, want rename/complete/archive", menu)
	}
	if err := h.tt.ChooseMenuItem("重命名"); err != nil {
		t.Fatalf("choose rename: %v", err)
	}
	if !h.tt.Focused("重命名项目") {
		t.Fatalf("rename input not focused; texts %q", h.tt.Texts())
	}
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("项目乙")
	h.tt.Key(0, mui.KeyEnter)
	if got, want := projectNames(h.projects()), []string{"项目乙"}; !slices.Equal(got, want) {
		t.Fatalf("projects after rename = %v, want %v", got, want)
	}
	if h.tt.HasExactText("项目甲") || !h.tt.HasText("项目乙") {
		t.Fatalf("sidebar after rename texts %q", h.tt.Texts())
	}

	if err := h.tt.RightClick("项目乙"); err != nil {
		t.Fatalf("right-click renamed project: %v", err)
	}
	if err := h.tt.ChooseMenuItem("完成项目"); err != nil {
		t.Fatalf("choose complete project: %v", err)
	}
	projects := h.projects()
	if len(projects) != 1 || projects[0].CompletedAt == nil {
		t.Fatalf("project after complete = %+v, want completed", projects)
	}
	if h.tt.HasExactText("项目乙") {
		t.Errorf("completed project still shown before expanding completed group; texts %q", h.tt.Texts())
	}
	if !h.tt.HasText("已完成项目") {
		t.Fatalf("completed projects group missing; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("已完成项目"); err != nil {
		t.Fatalf("expand completed projects: %v", err)
	}
	if !h.tt.HasText("项目乙") {
		t.Fatalf("completed project missing after expanding group; texts %q", h.tt.Texts())
	}

	if err := h.tt.Click("新建项目"); err != nil {
		t.Fatalf("click new project action again: %v", err)
	}
	h.tt.Type("要归档的")
	h.tt.Key(0, mui.KeyEnter)
	if err := h.tt.RightClick("要归档的"); err != nil {
		t.Fatalf("right-click project to archive: %v", err)
	}
	if err := h.tt.ChooseMenuItem("归档"); err != nil {
		t.Fatalf("choose archive: %v", err)
	}
	if got, want := projectNames(h.projects()), []string{"项目乙"}; !slices.Equal(got, want) {
		t.Fatalf("projects after archive = %v, want only completed 项目乙", got)
	}
	if h.tt.HasText("要归档的") {
		t.Errorf("archived project still shown in sidebar; texts %q", h.tt.Texts())
	}
	h.noUntracked()

	h.restart()
	if !h.tt.HasText("已完成项目") {
		t.Fatalf("completed projects group missing after restart; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("已完成项目"); err != nil {
		t.Fatalf("expand completed group after restart: %v", err)
	}
	if !h.tt.HasText("项目乙") || h.tt.HasText("要归档的") {
		t.Errorf("projects after restart texts %q, want completed 项目乙 and no archived project", h.tt.Texts())
	}
}

func TestTaskAssignmentFromDetailsLeavesInboxAndChanges(t *testing.T) {
	h := newHarness(t)
	projectA := h.createProject("项目 A")
	projectB := h.createProject("项目 B")
	first := h.createTaskIn(core.TaskParent{}, "任务一")
	second := h.createTaskIn(core.TaskParent{}, "任务二")
	h.restart()

	if err := h.tt.Click("任务一"); err != nil {
		t.Fatalf("select task: %v", err)
	}
	if err := h.tt.Click("所属项目"); err != nil {
		t.Fatalf("open project selector: %v", err)
	}
	if err := h.tt.Click("项目 A"); err != nil {
		t.Fatalf("choose project A: %v", err)
	}
	stored := h.stored(first.ID)
	if stored.ParentType != core.ParentProject || stored.ParentID != projectA.ID {
		t.Fatalf("task parent after selecting project A = %s/%s, want project/%s", stored.ParentType, stored.ParentID, projectA.ID)
	}
	if got, want := titles(h.inbox()), []string{"任务二"}; !slices.Equal(got, want) {
		t.Errorf("inbox after assignment = %v, want only 任务二", got)
	}
	if h.tt.HasExactText("任务一") {
		t.Errorf("assigned task still shown in Inbox; texts %q", h.tt.Texts())
	}
	if got, want := titles(h.projectTasks(projectA.ID)), []string{"任务一"}; !slices.Equal(got, want) {
		t.Errorf("project A tasks = %v, want [任务一]", got)
	}

	// Open project A and change the Task's Project to B.
	if err := h.tt.Click("项目 A"); err != nil {
		t.Fatalf("open project A: %v", err)
	}
	if !h.tt.HasText("任务一") {
		t.Fatalf("task missing in project A view; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("任务一"); err != nil {
		t.Fatalf("select project task: %v", err)
	}
	if err := h.tt.Click("所属项目"); err != nil {
		t.Fatalf("open project selector in project A: %v", err)
	}
	if err := h.tt.Click("项目 B"); err != nil {
		t.Fatalf("choose project B: %v", err)
	}
	stored = h.stored(first.ID)
	if stored.ParentID != projectB.ID {
		t.Fatalf("task parent after changing project = %s/%s, want project/%s", stored.ParentType, stored.ParentID, projectB.ID)
	}
	if len(h.projectTasks(projectA.ID)) != 0 {
		t.Errorf("project A still shows tasks: %v", titles(h.projectTasks(projectA.ID)))
	}
	if !h.tt.HasText("这个项目还没有任务") {
		t.Errorf("project A view not empty after reassignment; texts %q", h.tt.Texts())
	}

	// Change to no Project returns the Task to Inbox.
	if err := h.tt.Click("项目 B"); err != nil {
		t.Fatalf("open project B: %v", err)
	}
	if err := h.tt.Click("任务一"); err != nil {
		t.Fatalf("select task in project B: %v", err)
	}
	if err := h.tt.Click("所属项目"); err != nil {
		t.Fatalf("open selector to unassign: %v", err)
	}
	if err := h.tt.Click("无项目"); err != nil {
		t.Fatalf("choose no project: %v", err)
	}
	if stored := h.stored(first.ID); stored.ParentType != "" || stored.ParentID != "" {
		t.Errorf("task parent after unassign = %s/%s, want root", stored.ParentType, stored.ParentID)
	}
	if got := titles(h.inbox()); len(got) != 2 || !slices.Contains(got, "任务一") || !slices.Contains(got, "任务二") {
		t.Errorf("inbox after unassign = %v, want both tasks", got)
	}
	_ = second
	h.noUntracked()

	// Dragging a Task row into a sidebar Project assigns it there.
	if err := h.tt.Click("收件箱"); err != nil {
		t.Fatalf("open Inbox: %v", err)
	}
	handle, ok := h.tt.Find("拖动：任务二")
	if !ok {
		t.Fatalf("drag handle missing; texts %q", h.tt.Texts())
	}
	projectRow, ok := h.tt.Find("项目 A")
	if !ok {
		t.Fatalf("project A sidebar row missing; texts %q", h.tt.Texts())
	}
	h.tt.Drag(handle.Center(), projectRow.Center())
	if stored := h.stored(second.ID); stored.ParentType != core.ParentProject || stored.ParentID != projectA.ID {
		t.Fatalf("task after drag to sidebar project = %s/%s, want project/%s", stored.ParentType, stored.ParentID, projectA.ID)
	}
	if got, want := titles(h.inbox()), []string{"任务一"}; !slices.Equal(got, want) {
		t.Errorf("inbox after drag to project = %v, want only 任务一", got)
	}

	// Dragging the whole row by its title into a sidebar Project also assigns it.
	third := h.createTaskIn(core.TaskParent{}, "任务三")
	h.restart()
	row, ok := h.tt.Find("任务三")
	if !ok {
		t.Fatalf("third task row missing; texts %q", h.tt.Texts())
	}
	projectBRow, ok := h.tt.Find("项目 B")
	if !ok {
		t.Fatalf("project B sidebar row missing; texts %q", h.tt.Texts())
	}
	h.tt.Drag(mui.Point{X: row.X + 90, Y: row.Center().Y}, projectBRow.Center())
	if stored := h.stored(third.ID); stored.ParentType != core.ParentProject || stored.ParentID != projectB.ID {
		t.Fatalf("task after whole-row drag to sidebar project = %s/%s, want project/%s", stored.ParentType, stored.ParentID, projectB.ID)
	}
	if got := titles(h.inbox()); slices.Contains(got, "任务三") {
		t.Errorf("inbox after whole-row drag still has 任务三: %v", got)
	}
	h.noUntracked()
}

func TestSubtaskTreeIndentsThreeLevelsAndCollapses(t *testing.T) {
	h := newHarness(t)
	project := h.createProject("项目树")
	root := h.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "第一层")
	child := h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: root.ID}, "第二层")
	h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: child.ID}, "第三层")
	h.restart()

	if err := h.tt.Click("项目树"); err != nil {
		t.Fatalf("open project tree: %v", err)
	}
	for _, title := range []string{"第一层", "第二层", "第三层"} {
		if !h.tt.HasText(title) {
			t.Fatalf("tree missing %q; texts %q", title, h.tt.Texts())
		}
	}
	rootHandle, _ := h.tt.Find("拖动：第一层")
	childHandle, _ := h.tt.Find("拖动：第二层")
	grandHandle, _ := h.tt.Find("拖动：第三层")
	if !(rootHandle.X < childHandle.X && childHandle.X < grandHandle.X) {
		t.Errorf("indent X = %v, %v, %v; want increasing per level", rootHandle.X, childHandle.X, grandHandle.X)
	}
	if childHandle.X-rootHandle.X != grandHandle.X-childHandle.X {
		t.Errorf("indent steps = %v and %v, want equal", childHandle.X-rootHandle.X, grandHandle.X-childHandle.X)
	}

	if err := h.tt.Click("折叠：第二层"); err != nil {
		t.Fatalf("collapse second level: %v", err)
	}
	if h.tt.HasText("第三层") {
		t.Errorf("collapsed subtree still shows 第三层; texts %q", h.tt.Texts())
	}
	if !h.tt.HasText("第二层") {
		t.Errorf("collapsed parent disappeared; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("展开：第二层"); err != nil {
		t.Fatalf("expand second level: %v", err)
	}
	if !h.tt.HasText("第三层") {
		t.Errorf("expanded subtree missing 第三层; texts %q", h.tt.Texts())
	}

	if err := h.tt.Click("折叠：第一层"); err != nil {
		t.Fatalf("collapse root: %v", err)
	}
	if h.tt.HasText("第二层") || h.tt.HasText("第三层") {
		t.Errorf("collapsed root still shows descendants; texts %q", h.tt.Texts())
	}

	// Adding a Subtask from the details panel appears under the parent.
	if err := h.tt.Click("第一层"); err != nil {
		t.Fatalf("select root task: %v", err)
	}
	if err := h.tt.Click("添加子任务"); err != nil {
		t.Fatalf("focus add-subtask field: %v", err)
	}
	h.tt.Type("新的子任务")
	h.tt.Key(0, mui.KeyEnter)
	if !h.tt.HasText("新的子任务") {
		t.Fatalf("new subtask missing after expanding root; texts %q", h.tt.Texts())
	}
	var added *core.Task
	for _, task := range h.projectTasks(project.ID) {
		if task.Title == "新的子任务" {
			task := task
			added = &task
		}
	}
	if added == nil || added.ParentType != core.ParentTask || added.ParentID != root.ID {
		t.Fatalf("added subtask = %+v, want parent task %s", added, root.ID)
	}
	h.noUntracked()
}

func TestDragReorderWritesOrderAndSurvivesRestart(t *testing.T) {
	h := newHarness(t)
	project := h.createProject("排序项目")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	a := h.createTaskIn(parent, "任务 A")
	b := h.createTaskIn(parent, "任务 B")
	c := h.createTaskIn(parent, "任务 C")
	h.restart()

	if err := h.tt.Click("排序项目"); err != nil {
		t.Fatalf("open project: %v", err)
	}
	rowA, ok := h.tt.Find("任务 A")
	if !ok {
		t.Fatalf("task A row missing; texts %q", h.tt.Texts())
	}
	rowC, ok := h.tt.Find("任务 C")
	if !ok {
		t.Fatalf("task C row missing; texts %q", h.tt.Texts())
	}
	from := mui.Point{X: rowC.X + 90, Y: rowC.Center().Y}
	to := mui.Point{X: rowA.X + 90, Y: rowA.Y + 3}
	h.tt.Drag(from, to)

	got := directChildren(h.projectTasks(project.ID), parent)
	if want := []string{c.ID, a.ID, b.ID}; !slices.Equal(taskIDsOf(got), want) {
		t.Fatalf("order after drag = %v, want %v", taskIDsOf(got), want)
	}
	for i, task := range got {
		stored := h.stored(task.ID)
		if stored.SortOrder != i {
			t.Errorf("%q sort_order = %d, want %d", stored.Title, stored.SortOrder, i)
		}
	}
	h.noUntracked()

	h.restart()
	if err := h.tt.Click("排序项目"); err != nil {
		t.Fatalf("reopen project: %v", err)
	}
	cHandle, _ := h.tt.Find("拖动：任务 C")
	aHandle, _ := h.tt.Find("拖动：任务 A")
	bHandle, _ := h.tt.Find("拖动：任务 B")
	if !(cHandle.Y < aHandle.Y && aHandle.Y < bHandle.Y) {
		t.Errorf("row Y = C %v, A %v, B %v; want C, A, B", cHandle.Y, aHandle.Y, bHandle.Y)
	}
	got = directChildren(h.projectTasks(project.ID), parent)
	if want := []string{c.ID, a.ID, b.ID}; !slices.Equal(taskIDsOf(got), want) {
		t.Errorf("order after restart = %v, want %v", taskIDsOf(got), want)
	}
}

func TestDragHandleOntoTaskReparentsSubtask(t *testing.T) {
	h := newHarness(t)
	project := h.createProject("归属项目")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	a := h.createTaskIn(parent, "父任务")
	b := h.createTaskIn(parent, "要移动")
	h.restart()

	if err := h.tt.Click("归属项目"); err != nil {
		t.Fatalf("open project: %v", err)
	}
	handle, ok := h.tt.Find("拖动：要移动")
	if !ok {
		t.Fatalf("drag handle missing; texts %q", h.tt.Texts())
	}
	target, ok := h.tt.Find("父任务")
	if !ok {
		t.Fatalf("target row missing; texts %q", h.tt.Texts())
	}
	h.tt.Drag(handle.Center(), target.Center())
	stored := h.stored(b.ID)
	if stored.ParentType != core.ParentTask || stored.ParentID != a.ID {
		t.Fatalf("task parent after drop on task = %s/%s, want task/%s", stored.ParentType, stored.ParentID, a.ID)
	}
	h.tt.Frame()
	rootHandle, _ := h.tt.Find("拖动：父任务")
	childHandle, _ := h.tt.Find("拖动：要移动")
	if childHandle.X <= rootHandle.X {
		t.Errorf("reparented task X = %v, want indented past parent X = %v", childHandle.X, rootHandle.X)
	}
	h.noUntracked()
}

func TestProjectCompletePromptYesAndNo(t *testing.T) {
	h := newHarness(t)
	noProject := h.createProject("选否的项目")
	noTask := h.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: noProject.ID}, "唯一的任务")
	yesProject := h.createProject("选是的项目")
	yesTask := h.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: yesProject.ID}, "也要完成")
	h.restart()

	if err := h.tt.Click("选否的项目"); err != nil {
		t.Fatalf("open first project: %v", err)
	}
	if err := h.tt.Click("唯一的任务"); err != nil {
		t.Fatalf("select first task: %v", err)
	}
	h.tt.Key(0, mui.KeySpace)
	if !h.tt.HasText("是否把项目标为完成？") {
		t.Fatalf("completion prompt missing; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("否"); err != nil {
		t.Fatalf("choose no on prompt: %v", err)
	}
	if h.tt.HasText("是否把项目标为完成？") {
		t.Errorf("prompt stayed open after choosing no; texts %q", h.tt.Texts())
	}
	if project := findProject(h.projects(), noProject.ID); project.CompletedAt != nil {
		t.Errorf("project completed after choosing no: %+v", project)
	}
	if stored := h.stored(noTask.ID); stored.CompletedAt == nil {
		t.Errorf("task not completed after Space")
	}

	if err := h.tt.Click("选是的项目"); err != nil {
		t.Fatalf("open second project: %v", err)
	}
	if err := h.tt.Click("也要完成"); err != nil {
		t.Fatalf("select second task: %v", err)
	}
	h.tt.Key(0, mui.KeySpace)
	if !h.tt.HasText("是否把项目标为完成？") {
		t.Fatalf("secondary completion prompt missing; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("是"); err != nil {
		t.Fatalf("choose yes on prompt: %v", err)
	}
	if project := findProject(h.projects(), yesProject.ID); project.CompletedAt == nil {
		t.Errorf("project not completed after choosing yes: %+v", project)
	}
	if stored := h.stored(yesTask.ID); stored.CompletedAt == nil {
		t.Errorf("second task not completed after Space")
	}
	if err := h.tt.Click("收件箱"); err != nil {
		t.Fatalf("switch to Inbox: %v", err)
	}
	if h.tt.HasExactText("选是的项目") {
		t.Errorf("completed project still in active sidebar group; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("已完成项目"); err != nil {
		t.Fatalf("expand completed group: %v", err)
	}
	if !h.tt.HasText("选是的项目") {
		t.Errorf("completed project missing from completed group; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func findProject(projects []core.Project, id string) core.Project {
	for _, project := range projects {
		if project.ID == id {
			return project
		}
	}
	return core.Project{}
}

func TestProjectDeadlineShowsOverdueAndCanBeChanged(t *testing.T) {
	h := newHarness(t)
	project := h.createProject("截止项目")
	h.setProjectDeadline(project.ID, "2026-12-28")
	h.restart()

	if !h.tt.HasExactText("2026-12-28") {
		t.Errorf("project deadline not shown in sidebar; texts %q", h.tt.Texts())
	}
	if !h.tt.HasExactText("逾期") {
		t.Errorf("overdue project marker missing; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("截止项目"); err != nil {
		t.Fatalf("open project: %v", err)
	}
	if err := h.tt.Click("项目截止日：截止项目"); err != nil {
		t.Fatalf("open project deadline calendar: %v", err)
	}
	if !h.tt.HasExactText("清除") {
		t.Fatalf("deadline calendar popover did not open; texts %q", h.tt.Texts())
	}
	h.tt.Key(0, mui.KeyRight)
	h.tt.Key(0, mui.KeyEnter)
	if got := h.storedProject(project.ID).Deadline; got != "2026-12-29" {
		t.Fatalf("project deadline after choosing next day = %q, want 2026-12-29", got)
	}
	if h.tt.HasExactText("逾期") {
		t.Errorf("project still marked overdue after moving deadline to today; texts %q", h.tt.Texts())
	}
	if !h.tt.HasExactText("截止日：2026-12-29") || !h.tt.HasText("2026-12-29") {
		t.Errorf("updated deadline not shown; texts %q", h.tt.Texts())
	}

	if err := h.tt.Click("项目截止日：截止项目"); err != nil {
		t.Fatalf("reopen project deadline calendar: %v", err)
	}
	if err := h.tt.Click("清除"); err != nil {
		t.Fatalf("clear project deadline: %v", err)
	}
	if got := h.storedProject(project.ID).Deadline; got != "" {
		t.Errorf("project deadline after clear = %q, want empty", got)
	}
	h.noUntracked()
}

func (h *harness) storedProject(id string) core.Project {
	h.t.Helper()
	project, err := h.store.GetProject(context.Background(), id)
	if err != nil {
		h.t.Fatalf("get project %s: %v", id, err)
	}
	return project
}

func TestDeleteProjectFromSidebarHidesTreeAndCoreRestoresIt(t *testing.T) {
	h := newHarness(t)
	project := h.createProject("要删除的项目")
	root := h.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "删除根任务")
	child := h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: root.ID}, "删除子任务")
	h.restart()

	if err := h.tt.Click("要删除的项目"); err != nil {
		t.Fatalf("open project: %v", err)
	}
	if !h.tt.HasText("删除根任务") || !h.tt.HasText("删除子任务") {
		t.Fatalf("project tree missing before delete; texts %q", h.tt.Texts())
	}
	if err := h.tt.RightClick("要删除的项目"); err != nil {
		t.Fatalf("right-click project to delete: %v", err)
	}
	if err := h.tt.ChooseMenuItem("删除项目"); err != nil {
		t.Fatalf("choose delete project: %v", err)
	}
	if h.tt.HasText("删除根任务") || h.tt.HasText("删除子任务") || h.tt.HasText("要删除的项目") {
		t.Errorf("deleted project or tasks still shown; texts %q", h.tt.Texts())
	}
	if !h.tt.HasText("收件箱") {
		t.Errorf("deleting the open project did not return to Inbox; texts %q", h.tt.Texts())
	}
	if got := h.trashProjects(); len(got) != 1 || got[0].ID != project.ID {
		t.Fatalf("trash projects = %v, want deleted project", projectNames(got))
	}
	if got := titles(h.trash()); !slices.Contains(got, "删除根任务") || !slices.Contains(got, "删除子任务") {
		t.Fatalf("trash tasks = %v, want both project tasks", got)
	}

	if _, err := h.svc.RestoreProject(context.Background(), project.ID); err != nil {
		t.Fatalf("restore project in core: %v", err)
	}
	h.restart()
	if !h.tt.HasText("要删除的项目") {
		t.Fatalf("restored project missing from sidebar; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("要删除的项目"); err != nil {
		t.Fatalf("open restored project: %v", err)
	}
	if !h.tt.HasText("删除根任务") || !h.tt.HasText("删除子任务") {
		t.Errorf("restored project tree missing; texts %q", h.tt.Texts())
	}
	if stored := h.stored(child.ID); stored.ParentID != root.ID {
		t.Errorf("restored subtree child parent = %s, want %s", stored.ParentID, root.ID)
	}
	h.noUntracked()
}

func taskIDsOf(tasks []core.Task) []string {
	out := make([]string, len(tasks))
	for i, task := range tasks {
		out[i] = task.ID
	}
	return out
}
