package core_test

import (
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"

	"todo/core"
	"todo/store"
)

func (f *fixture) createProject(title string) core.Project {
	f.t.Helper()
	project, err := f.svc.CreateProject(f.t.Context(), core.NewProject{Title: title})
	if err != nil {
		f.t.Fatalf("create project %q: %v", title, err)
	}
	return project
}

func (f *fixture) createTaskIn(parent core.TaskParent, title string) core.Task {
	f.t.Helper()
	task, err := f.svc.CreateTask(f.t.Context(), core.NewTask{
		Title:      title,
		ParentType: parent.Type,
		ParentID:   parent.ID,
	})
	if err != nil {
		f.t.Fatalf("create task %q in %+v: %v", title, parent, err)
	}
	return task
}

func (f *fixture) moveTask(id string, parent core.TaskParent) core.Task {
	f.t.Helper()
	task, err := f.svc.MoveTask(f.t.Context(), id, parent)
	if err != nil {
		f.t.Fatalf("move task %s to %+v: %v", id, parent, err)
	}
	return task
}

func (f *fixture) projectTasks(projectID string) []core.Task {
	f.t.Helper()
	tasks, err := f.svc.ProjectTasks(f.t.Context(), projectID)
	if err != nil {
		f.t.Fatalf("project tasks: %v", err)
	}
	return tasks
}

func (f *fixture) projects() []core.Project {
	f.t.Helper()
	projects, err := f.svc.Projects(f.t.Context())
	if err != nil {
		f.t.Fatalf("projects: %v", err)
	}
	return projects
}

func childrenOf(tasks []core.Task, parent core.TaskParent) []core.Task {
	var out []core.Task
	for _, task := range tasks {
		if task.ParentType == parent.Type && task.ParentID == parent.ID {
			out = append(out, task)
		}
	}
	return out
}

func projectPtr(s string) *string { return &s }

func TestProjectLifecycleCreateRenameCompleteArchive(t *testing.T) {
	f := newFixture(t)

	created, err := f.svc.CreateProject(t.Context(), core.NewProject{
		Title:    "  上线准备  ",
		Notes:    "发布前检查",
		Deadline: "2027-01-15",
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	if !isUUID(created.ID) {
		t.Errorf("project id %q is not a UUID", created.ID)
	}
	if created.Title != "上线准备" {
		t.Errorf("title = %q, want trimmed 上线准备", created.Title)
	}
	if created.Notes != "发布前检查" || created.Deadline != "2027-01-15" {
		t.Errorf("project = %+v, want notes and deadline kept", created)
	}
	if created.CompletedAt != nil || created.ArchivedAt != nil || created.Deleted {
		t.Errorf("new project has completed/archived/deleted set: %+v", created)
	}
	if !created.CreatedAt.Equal(f.now) || !created.UpdatedAt.Equal(f.now) {
		t.Errorf("timestamps = %v / %v, want %v", created.CreatedAt, created.UpdatedAt, f.now)
	}
	if created.UpdatedByDeviceID != f.store.DeviceID() {
		t.Errorf("updated_by_device_id = %q, want %q", created.UpdatedByDeviceID, f.store.DeviceID())
	}

	if _, err := f.svc.CreateProject(t.Context(), core.NewProject{Title: "   "}); !errors.Is(err, core.ErrEmptyTitle) {
		t.Errorf("blank project title: err = %v, want ErrEmptyTitle", err)
	}
	if _, err := f.svc.CreateProject(t.Context(), core.NewProject{Title: "坏日期", Deadline: "2027-02-30"}); !errors.Is(err, core.ErrInvalidDate) {
		t.Errorf("invalid project deadline: err = %v, want ErrInvalidDate", err)
	}

	f.advance(time.Hour)
	updated, err := f.svc.UpdateProject(t.Context(), created.ID, core.ProjectPatch{
		Title:    projectPtr("  上线发布  "),
		Notes:    projectPtr("改过的备注"),
		Deadline: projectPtr(""),
	})
	if err != nil {
		t.Fatalf("update project: %v", err)
	}
	if updated.Title != "上线发布" || updated.Notes != "改过的备注" || updated.Deadline != "" {
		t.Errorf("updated project = %+v, want new title, notes and cleared deadline", updated)
	}
	if !updated.CreatedAt.Equal(created.CreatedAt) || !updated.UpdatedAt.Equal(f.now) {
		t.Errorf("updated timestamps = %v / %v, want %v / %v", updated.CreatedAt, updated.UpdatedAt, created.CreatedAt, f.now)
	}
	if _, err := f.svc.UpdateProject(t.Context(), created.ID, core.ProjectPatch{Title: projectPtr(" ")}); !errors.Is(err, core.ErrEmptyTitle) {
		t.Errorf("blank title update: err = %v, want ErrEmptyTitle", err)
	}
	if _, err := f.svc.UpdateProject(t.Context(), created.ID, core.ProjectPatch{Deadline: projectPtr("2027-13-01")}); !errors.Is(err, core.ErrInvalidDate) {
		t.Errorf("invalid deadline update: err = %v, want ErrInvalidDate", err)
	}

	if got := idsOfProjects(f.projects()); !slices.Equal(got, []string{created.ID}) {
		t.Fatalf("projects = %v, want only %s", got, created.ID)
	}

	f.advance(time.Hour)
	completed, err := f.svc.CompleteProject(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("complete project: %v", err)
	}
	if completed.CompletedAt == nil || !completed.CompletedAt.Equal(f.now) {
		t.Errorf("completed_at = %v, want %v", completed.CompletedAt, f.now)
	}
	if !completed.UpdatedAt.Equal(f.now) {
		t.Errorf("updated_at = %v, want %v", completed.UpdatedAt, f.now)
	}
	f.advance(time.Hour)
	again, err := f.svc.CompleteProject(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("complete project again: %v", err)
	}
	if again.CompletedAt == nil || !again.CompletedAt.Equal(*completed.CompletedAt) {
		t.Errorf("completed_at after repeat = %v, want unchanged %v", again.CompletedAt, completed.CompletedAt)
	}
	if !again.UpdatedAt.Equal(completed.UpdatedAt) {
		t.Errorf("updated_at after repeat = %v, want unchanged %v", again.UpdatedAt, completed.UpdatedAt)
	}
	if got := idsOfProjects(f.projects()); !slices.Equal(got, []string{created.ID}) {
		t.Errorf("completed project left the Projects list: %v", got)
	}

	second := f.createProject("要归档的项目")
	f.advance(time.Hour)
	archived, err := f.svc.ArchiveProject(t.Context(), second.ID)
	if err != nil {
		t.Fatalf("archive project: %v", err)
	}
	if archived.ArchivedAt == nil || !archived.ArchivedAt.Equal(f.now) {
		t.Errorf("archived_at = %v, want %v", archived.ArchivedAt, f.now)
	}
	if got := idsOfProjects(f.projects()); !slices.Equal(got, []string{created.ID}) {
		t.Errorf("projects after archive = %v, want only active/completed %s", got, created.ID)
	}

	if err := f.store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}
	reopened, err := store.Open(f.dbPath)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	svc, err := core.New(core.Deps{Store: reopened, Now: func() time.Time { return f.now }})
	if err != nil {
		t.Fatalf("new core service: %v", err)
	}
	projects, err := svc.Projects(t.Context())
	if err != nil {
		t.Fatalf("projects after reopen: %v", err)
	}
	if got := idsOfProjects(projects); !slices.Equal(got, []string{created.ID}) {
		t.Errorf("projects after reopen = %v, want %v", got, []string{created.ID})
	}
	if projects[0].CompletedAt == nil {
		t.Error("completed_at did not survive reopen")
	}
	all, err := reopened.Projects(t.Context(), true)
	if err != nil {
		t.Fatalf("all projects after reopen: %v", err)
	}
	if len(all) != 2 || all[1].ArchivedAt == nil {
		t.Errorf("archived project after reopen = %+v, want archived_at kept", all)
	}
}

func idsOfProjects(projects []core.Project) []string {
	out := make([]string, len(projects))
	for i, project := range projects {
		out[i] = project.ID
	}
	return out
}

func TestProjectDeadlineOverdueUsesFixedClock(t *testing.T) {
	f := newFixture(t)
	overdue, err := f.svc.CreateProject(t.Context(), core.NewProject{Title: "逾期项目", Deadline: "2026-12-28"})
	if err != nil {
		t.Fatalf("create overdue project: %v", err)
	}
	today, err := f.svc.CreateProject(t.Context(), core.NewProject{Title: "今日截止", Deadline: "2026-12-29"})
	if err != nil {
		t.Fatalf("create today project: %v", err)
	}
	future, err := f.svc.CreateProject(t.Context(), core.NewProject{Title: "未来截止", Deadline: "2026-12-30"})
	if err != nil {
		t.Fatalf("create future project: %v", err)
	}
	noDeadline := f.createProject("无截止日")

	if !f.svc.ProjectDeadlineOverdue(overdue) {
		t.Error("project with yesterday's deadline is not overdue")
	}
	for _, project := range []core.Project{today, future, noDeadline} {
		if f.svc.ProjectDeadlineOverdue(project) {
			t.Errorf("project %q marked overdue", project.Title)
		}
	}
	f.advance(24 * time.Hour)
	if !f.svc.ProjectDeadlineOverdue(today) {
		t.Error("project with yesterday's deadline is not overdue after the clock advances")
	}
	if !f.svc.ProjectDeadlineOverdue(overdue) {
		t.Error("older overdue project stopped being overdue")
	}

	completed, err := f.svc.CompleteProject(t.Context(), overdue.ID)
	if err != nil {
		t.Fatalf("complete project: %v", err)
	}
	if f.svc.ProjectDeadlineOverdue(completed) {
		t.Error("completed project marked overdue")
	}
}

func TestAssignTaskToProjectLeavesInboxAndCanChange(t *testing.T) {
	f := newFixture(t)
	projectA := f.createProject("项目 A")
	projectB := f.createProject("项目 B")
	task := f.createTask("要归类的任务")
	other := f.createTask("留着的任务")

	if got := taskIDs(mustInbox(t, f)); !slices.Contains(got, task.ID) || !slices.Contains(got, other.ID) {
		t.Fatalf("inbox before assignment = %v, want both tasks", got)
	}

	moved := f.moveTask(task.ID, core.TaskParent{Type: core.ParentProject, ID: projectA.ID})
	if moved.ParentType != core.ParentProject || moved.ParentID != projectA.ID {
		t.Errorf("parent after assign = %s/%s, want project/%s", moved.ParentType, moved.ParentID, projectA.ID)
	}
	if got := taskIDs(mustInbox(t, f)); !slices.Equal(got, []string{other.ID}) {
		t.Errorf("inbox after assign = %v, want only %s", got, other.ID)
	}
	if got := taskIDs(f.projectTasks(projectA.ID)); !slices.Equal(got, []string{task.ID}) {
		t.Errorf("project A tasks = %v, want %s", got, task.ID)
	}
	if got := f.projectTasks(projectB.ID); len(got) != 0 {
		t.Errorf("project B has %d tasks, want 0", len(got))
	}

	newTitle := "改标题后仍在项目"
	if _, err := f.svc.UpdateTask(t.Context(), task.ID, core.TaskPatch{Title: &newTitle}); err != nil {
		t.Fatalf("update assigned task: %v", err)
	}
	if got := taskIDs(mustInbox(t, f)); !slices.Equal(got, []string{other.ID}) {
		t.Errorf("inbox after editing assigned task = %v, want only %s", got, other.ID)
	}

	reassigned := f.moveTask(task.ID, core.TaskParent{Type: core.ParentProject, ID: projectB.ID})
	if reassigned.ParentID != projectB.ID {
		t.Errorf("parent after reassign = %s/%s, want project/%s", reassigned.ParentType, reassigned.ParentID, projectB.ID)
	}
	if got := f.projectTasks(projectA.ID); len(got) != 0 {
		t.Errorf("project A still has %d tasks after reassign", len(got))
	}
	if got := taskIDs(f.projectTasks(projectB.ID)); !slices.Equal(got, []string{task.ID}) {
		t.Errorf("project B tasks = %v, want %s", got, task.ID)
	}

	root := f.moveTask(task.ID, core.TaskParent{})
	if root.ParentType != "" || root.ParentID != "" {
		t.Errorf("parent after moving out = %s/%s, want no parent", root.ParentType, root.ParentID)
	}
	if got := taskIDs(mustInbox(t, f)); !slices.Equal(got, []string{other.ID, task.ID}) {
		t.Errorf("inbox after unassign = %v, want both tasks", got)
	}

	direct := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: projectB.ID}, "直接建在项目里")
	if got := taskIDs(f.projectTasks(projectB.ID)); len(got) != 1 || got[0] != direct.ID {
		t.Errorf("project B tasks = %v, want only %s", got, direct.ID)
	}
	if _, err := f.svc.CreateTask(t.Context(), core.NewTask{Title: "坏父级", ParentType: core.ParentProject, ParentID: "missing"}); !errors.Is(err, core.ErrInvalidParent) {
		t.Errorf("create under missing project: err = %v, want ErrInvalidParent", err)
	}
	if _, err := f.svc.CreateTask(t.Context(), core.NewTask{Title: "坏父级", ParentType: "goal", ParentID: projectB.ID}); !errors.Is(err, core.ErrInvalidParent) {
		t.Errorf("create under unsupported parent: err = %v, want ErrInvalidParent", err)
	}
}

func TestProjectCanCompleteWhenAllChildrenComplete(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("项目")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}

	can, err := f.svc.ProjectCanComplete(t.Context(), project.ID)
	if err != nil {
		t.Fatalf("project can complete: %v", err)
	}
	if can {
		t.Error("empty project reported completable")
	}

	a := f.createTaskIn(parent, "任务 A")
	b := f.createTaskIn(parent, "任务 B")
	a1 := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: a.ID}, "子任务 A1")
	if _, err := f.svc.CompleteTask(t.Context(), b.ID); err != nil {
		t.Fatalf("complete B: %v", err)
	}
	if can, err := f.svc.ProjectCanComplete(t.Context(), project.ID); err != nil || can {
		t.Errorf("project with unfinished A/A1: can = %v, err = %v, want false", can, err)
	}
	if _, err := f.svc.CompleteTask(t.Context(), a.ID); err != nil {
		t.Fatalf("complete A: %v", err)
	}
	if can, err := f.svc.ProjectCanComplete(t.Context(), project.ID); err != nil || can {
		t.Errorf("project with unfinished subtask A1: can = %v, err = %v, want false", can, err)
	}
	if _, err := f.svc.CompleteTask(t.Context(), a1.ID); err != nil {
		t.Fatalf("complete A1: %v", err)
	}
	if can, err := f.svc.ProjectCanComplete(t.Context(), project.ID); err != nil || !can {
		t.Fatalf("project with all children complete: can = %v, err = %v, want true", can, err)
	}

	c := f.createTaskIn(parent, "新任务 C")
	if can, err := f.svc.ProjectCanComplete(t.Context(), project.ID); err != nil || can {
		t.Errorf("project after adding unfinished C: can = %v, err = %v, want false", can, err)
	}
	if _, err := f.svc.CompleteTask(t.Context(), c.ID); err != nil {
		t.Fatalf("complete C: %v", err)
	}
	if _, err := f.svc.CompleteProject(t.Context(), project.ID); err != nil {
		t.Fatalf("complete project: %v", err)
	}
	if can, err := f.svc.ProjectCanComplete(t.Context(), project.ID); err != nil || can {
		t.Errorf("already completed project: can = %v, err = %v, want false", can, err)
	}
	other := f.createProject("空项目")
	if can, err := f.svc.ProjectCanComplete(t.Context(), other.ID); err != nil || can {
		t.Errorf("empty project: can = %v, err = %v, want false", can, err)
	}
}

func TestDeleteProjectCascadesSoftDeleteAndRestore(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("级联项目")
	f.advance(time.Minute)
	otherProject := f.createProject("别的项目")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}

	a := f.createTaskIn(parent, "任务 A")
	a1 := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: a.ID}, "子任务 A1")
	b := f.createTaskIn(parent, "任务 B")
	individuallyDeleted := f.createTaskIn(parent, "单独删掉的")
	if _, err := f.svc.DeleteTask(t.Context(), individuallyDeleted.ID); err != nil {
		t.Fatalf("delete task on its own: %v", err)
	}
	otherTask := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: otherProject.ID}, "别的项目任务")
	inboxTask := f.createTask("收件箱任务")

	taskByID := func(id string) core.Task {
		f.t.Helper()
		task, err := f.store.GetTask(f.t.Context(), id)
		if err != nil {
			f.t.Fatalf("get task %s: %v", id, err)
		}
		return task
	}
	earlierDeletedAt := *taskByID(individuallyDeleted.ID).DeletedAt

	db := openInspect(t, f.dbPath)
	if _, err := db.Exec(
		`INSERT INTO attachment (id, task_id, sha256, size_bytes, mime_type, original_name, mode, created_at, updated_at, updated_by_device_id, deleted)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`,
		"attachment-a", a.ID, "abcdef", 12, "text/plain", "a.txt", "embedded",
		f.now.Format(time.RFC3339Nano), f.now.Format(time.RFC3339Nano), f.store.DeviceID(),
	); err != nil {
		t.Fatalf("seed attachment: %v", err)
	}

	f.advance(time.Hour)
	deleted, err := f.svc.DeleteProject(t.Context(), project.ID)
	if err != nil {
		t.Fatalf("delete project: %v", err)
	}
	if !deleted.Deleted || deleted.DeletedAt == nil || !deleted.DeletedAt.Equal(f.now) {
		t.Errorf("deleted project = %+v, want deleted_at %v", deleted, f.now)
	}
	if got := idsOfProjects(f.projects()); !slices.Equal(got, []string{otherProject.ID}) {
		t.Errorf("projects after delete = %v, want only %s", got, otherProject.ID)
	}
	trashProjects, err := f.svc.TrashProjects(t.Context())
	if err != nil {
		t.Fatalf("trash projects: %v", err)
	}
	if len(trashProjects) != 1 || trashProjects[0].ID != project.ID {
		t.Errorf("trash projects = %v, want %s", idsOfProjects(trashProjects), project.ID)
	}
	if got := f.projectTasks(project.ID); len(got) != 0 {
		t.Errorf("deleted project still yields tasks: %v", taskIDs(got))
	}
	if got := taskIDs(mustInbox(t, f)); !slices.Equal(got, []string{inboxTask.ID}) {
		t.Errorf("inbox after project delete = %v, want %s", got, inboxTask.ID)
	}
	if got := taskIDs(f.projectTasks(otherProject.ID)); !slices.Equal(got, []string{otherTask.ID}) {
		t.Errorf("other project tasks after delete = %v, want %s", got, otherTask.ID)
	}

	trash, err := f.svc.Trash(t.Context())
	if err != nil {
		t.Fatalf("trash: %v", err)
	}
	for _, id := range []string{a.ID, a1.ID, b.ID, individuallyDeleted.ID} {
		if !slices.Contains(taskIDs(trash), id) {
			t.Errorf("trash %v is missing cascaded task %s", taskIDs(trash), id)
		}
	}
	for _, id := range []string{a.ID, a1.ID, b.ID} {
		task := taskByID(id)
		if task.DeletedAt == nil || !task.DeletedAt.Equal(f.now) {
			t.Errorf("cascaded task %q deleted_at = %v, want %v", task.Title, task.DeletedAt, f.now)
		}
	}
	if got := taskByID(individuallyDeleted.ID).DeletedAt; got == nil || !got.Equal(earlierDeletedAt) {
		t.Errorf("individually deleted task deleted_at = %v, want earlier %v", got, earlierDeletedAt)
	}
	var attachmentDeleted int
	var attachmentDeletedAt string
	if err := db.QueryRow(`SELECT deleted, deleted_at FROM attachment WHERE id = ?`, "attachment-a").Scan(&attachmentDeleted, &attachmentDeletedAt); err != nil {
		t.Fatalf("read attachment after delete: %v", err)
	}
	if attachmentDeleted != 1 || attachmentDeletedAt != f.now.Format(time.RFC3339Nano) {
		t.Errorf("attachment after project delete = deleted %d at %q, want deleted at %v", attachmentDeleted, attachmentDeletedAt, f.now)
	}

	f.advance(time.Hour)
	restored, err := f.svc.RestoreProject(t.Context(), project.ID)
	if err != nil {
		t.Fatalf("restore project: %v", err)
	}
	if restored.Deleted || restored.DeletedAt != nil {
		t.Errorf("restored project = %+v, want live", restored)
	}
	if got := idsOfProjects(f.projects()); !slices.Equal(got, []string{project.ID, otherProject.ID}) {
		t.Errorf("projects after restore = %v, want both", got)
	}
	if trashProjects, err := f.svc.TrashProjects(t.Context()); err != nil || len(trashProjects) != 0 {
		t.Errorf("trash projects after restore = %v, err = %v, want empty", idsOfProjects(trashProjects), err)
	}
	restoredTasks := f.projectTasks(project.ID)
	if got, want := taskIDs(restoredTasks), []string{a.ID, a1.ID, b.ID}; !slices.Equal(sortedTaskIDs(restoredTasks), sortedStrings(want)) {
		t.Errorf("restored project tasks = %v, want A, A1, B", got)
	}
	if len(restoredTasks) != 3 || taskByID(a1.ID).ParentID != a.ID {
		t.Errorf("restored tree = %+v, want 3 tasks with A1 under A", restoredTasks)
	}
	if got := taskIDs(mustInbox(t, f)); !slices.Equal(got, []string{inboxTask.ID}) {
		t.Errorf("inbox after restore = %v, want %s", got, inboxTask.ID)
	}
	trash, err = f.svc.Trash(t.Context())
	if err != nil {
		t.Fatalf("trash after restore: %v", err)
	}
	if got := taskIDs(trash); !slices.Equal(got, []string{individuallyDeleted.ID}) {
		t.Errorf("trash after restore = %v, want only individually deleted %s", got, individuallyDeleted.ID)
	}
	if err := db.QueryRow(`SELECT deleted FROM attachment WHERE id = ?`, "attachment-a").Scan(&attachmentDeleted); err != nil {
		t.Fatalf("read attachment after restore: %v", err)
	}
	var nullDeletedAt sql.NullString
	if err := db.QueryRow(`SELECT deleted_at FROM attachment WHERE id = ?`, "attachment-a").Scan(&nullDeletedAt); err != nil {
		t.Fatalf("read attachment deleted_at after restore: %v", err)
	}
	if attachmentDeleted != 0 || nullDeletedAt.Valid {
		t.Errorf("attachment after restore = deleted %d deleted_at %v, want live", attachmentDeleted, nullDeletedAt)
	}
}

func sortedStrings(in []string) []string {
	out := slices.Clone(in)
	slices.Sort(out)
	return out
}

func TestReorderTasksWritesOrderAndSurvivesReopen(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("排序项目")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	a := f.createTaskIn(parent, "A")
	b := f.createTaskIn(parent, "B")
	c := f.createTaskIn(parent, "C")

	direct := func() []core.Task { return childrenOf(f.projectTasks(project.ID), parent) }
	if got, want := taskIDs(direct()), []string{a.ID, b.ID, c.ID}; !slices.Equal(got, want) {
		t.Fatalf("initial project order = %v, want %v", got, want)
	}

	f.advance(time.Hour)
	if _, err := f.svc.ReorderTasks(t.Context(), parent, []string{c.ID, a.ID, b.ID}); err != nil {
		t.Fatalf("reorder project tasks: %v", err)
	}
	got := direct()
	if want := []string{c.ID, a.ID, b.ID}; !slices.Equal(taskIDs(got), want) {
		t.Fatalf("project order after reorder = %v, want %v", taskIDs(got), want)
	}
	for i, task := range got {
		if task.SortOrder != i {
			t.Errorf("task %q sort_order = %d, want %d", task.Title, task.SortOrder, i)
		}
		if !task.UpdatedAt.Equal(f.now) {
			t.Errorf("task %q updated_at = %v, want %v", task.Title, task.UpdatedAt, f.now)
		}
	}

	// Subtasks order independently of their parent.
	a1 := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: a.ID}, "A1")
	a2 := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: a.ID}, "A2")
	subParent := core.TaskParent{Type: core.ParentTask, ID: a.ID}
	f.advance(time.Hour)
	if _, err := f.svc.ReorderTasks(t.Context(), subParent, []string{a2.ID, a1.ID}); err != nil {
		t.Fatalf("reorder subtasks: %v", err)
	}
	subs := childrenOf(f.projectTasks(project.ID), subParent)
	if got, want := taskIDs(subs), []string{a2.ID, a1.ID}; !slices.Equal(got, want) {
		t.Fatalf("subtask order = %v, want %v", got, want)
	}

	f.advance(time.Hour)
	if _, err := f.svc.ReorderTasks(t.Context(), parent, []string{a1.ID, a.ID}); !errors.Is(err, core.ErrInvalidOrder) {
		t.Errorf("reorder with a subtask id: err = %v, want ErrInvalidOrder", err)
	}
	if _, err := f.svc.ReorderTasks(t.Context(), parent, []string{a.ID, a.ID}); !errors.Is(err, core.ErrInvalidOrder) {
		t.Errorf("reorder with duplicate ids: err = %v, want ErrInvalidOrder", err)
	}
	if got, want := taskIDs(direct()), []string{c.ID, a.ID, b.ID}; !slices.Equal(got, want) {
		t.Errorf("order after refused reorder = %v, want unchanged %v", got, want)
	}

	if err := f.store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}
	reopened, err := store.Open(f.dbPath)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	svc, err := core.New(core.Deps{Store: reopened, Now: func() time.Time { return f.now }})
	if err != nil {
		t.Fatalf("new core service: %v", err)
	}
	all, err := svc.ProjectTasks(t.Context(), project.ID)
	if err != nil {
		t.Fatalf("project tasks after reopen: %v", err)
	}
	if got, want := taskIDs(childrenOf(all, parent)), []string{c.ID, a.ID, b.ID}; !slices.Equal(got, want) {
		t.Errorf("project order after reopen = %v, want %v", got, want)
	}
	if got, want := taskIDs(childrenOf(all, subParent)), []string{a2.ID, a1.ID}; !slices.Equal(got, want) {
		t.Errorf("subtask order after reopen = %v, want %v", got, want)
	}
}

func TestMoveTaskBetweenParentsAndRejectCycles(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("项目")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	a := f.createTaskIn(parent, "A")
	b := f.createTaskIn(parent, "B")
	c := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: a.ID}, "A 的子任务")

	moved := f.moveTask(c.ID, core.TaskParent{Type: core.ParentTask, ID: b.ID})
	if moved.ParentType != core.ParentTask || moved.ParentID != b.ID {
		t.Errorf("moved subtask parent = %s/%s, want task/%s", moved.ParentType, moved.ParentID, b.ID)
	}
	if got := taskIDs(childrenOf(f.projectTasks(project.ID), core.TaskParent{Type: core.ParentTask, ID: a.ID})); len(got) != 0 {
		t.Errorf("A still has children: %v", got)
	}
	if got := taskIDs(childrenOf(f.projectTasks(project.ID), core.TaskParent{Type: core.ParentTask, ID: b.ID})); !slices.Equal(got, []string{c.ID}) {
		t.Errorf("B children = %v, want %s", got, c.ID)
	}
	if moved.SortOrder != 0 {
		t.Errorf("first child sort_order = %d, want 0", moved.SortOrder)
	}

	if _, err := f.svc.MoveTask(t.Context(), b.ID, core.TaskParent{Type: core.ParentTask, ID: c.ID}); !errors.Is(err, core.ErrCycle) {
		t.Errorf("move ancestor under descendant: err = %v, want ErrCycle", err)
	}
	if _, err := f.svc.MoveTask(t.Context(), a.ID, core.TaskParent{Type: core.ParentTask, ID: a.ID}); !errors.Is(err, core.ErrCycle) {
		t.Errorf("move task under itself: err = %v, want ErrCycle", err)
	}
	if _, err := f.svc.MoveTask(t.Context(), a.ID, core.TaskParent{Type: core.ParentProject, ID: "missing"}); !errors.Is(err, core.ErrInvalidParent) {
		t.Errorf("move under missing project: err = %v, want ErrInvalidParent", err)
	}
	if _, err := f.svc.MoveTask(t.Context(), a.ID, core.TaskParent{Type: "goal", ID: project.ID}); !errors.Is(err, core.ErrInvalidParent) {
		t.Errorf("move under unsupported parent: err = %v, want ErrInvalidParent", err)
	}
	if _, err := f.svc.MoveTask(t.Context(), "missing", parent); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("move missing task: err = %v, want ErrNotFound", err)
	}

	// Moving a parent out of the project carries its subtasks with it.
	out := f.moveTask(b.ID, core.TaskParent{})
	if out.ParentType != "" {
		t.Errorf("parent after moving out = %s/%s, want root", out.ParentType, out.ParentID)
	}
	if got := taskIDs(f.projectTasks(project.ID)); !slices.Equal(got, []string{a.ID}) {
		t.Errorf("project tasks after moving B (with C) out = %v, want only A", got)
	}
	if got := taskIDs(mustInbox(t, f)); !slices.Equal(got, []string{b.ID}) {
		t.Errorf("inbox after moving B out = %v, want B", got)
	}
	if child, err := f.store.GetTask(t.Context(), c.ID); err != nil {
		t.Fatalf("get C: %v", err)
	} else if child.ParentID != b.ID {
		t.Errorf("C parent after moving B out = %s, want still %s", child.ParentID, b.ID)
	}
}

func TestProjectForTaskWalksUpToProject(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("项目")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	a := f.createTaskIn(parent, "A")
	a1 := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: a.ID}, "A1")
	inbox := f.createTask("收件箱")

	for _, id := range []string{a.ID, a1.ID} {
		got, ok, err := f.svc.ProjectForTask(t.Context(), id)
		if err != nil || !ok || got.ID != project.ID {
			t.Errorf("ProjectForTask(%s) = %s, %v, %v; want %s", id, got.ID, ok, err, project.ID)
		}
	}
	if _, ok, err := f.svc.ProjectForTask(t.Context(), inbox.ID); err != nil || ok {
		t.Errorf("ProjectForTask(inbox) ok = %v, err = %v, want none", ok, err)
	}
}
