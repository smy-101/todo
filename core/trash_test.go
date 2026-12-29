package core_test

import (
	"errors"
	"os"
	"slices"
	"testing"
	"time"

	"todo/core"
)

func (f *fixture) storedProject(id string) core.Project {
	f.t.Helper()
	project, err := f.store.GetProject(f.t.Context(), id)
	if err != nil {
		f.t.Fatalf("get project %s: %v", id, err)
	}
	return project
}

func idsOfGoals(goals []core.Goal) []string {
	out := make([]string, len(goals))
	for i, goal := range goals {
		out[i] = goal.ID
	}
	return out
}

func outboxPairs(t *testing.T, f *fixture) []string {
	t.Helper()
	db := openInspect(t, f.dbPath)
	rows, err := db.Query(`SELECT entity_type, op FROM outbox ORDER BY seq`)
	if err != nil {
		t.Fatalf("query outbox: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var entityType, op string
		if err := rows.Scan(&entityType, &op); err != nil {
			t.Fatalf("scan outbox: %v", err)
		}
		out = append(out, entityType+":"+op)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate outbox: %v", err)
	}
	return out
}

func TestTrashListsAllEntityTypesAndRestoresIndividuallyAndAll(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("回收任务")
	project := f.createProject("回收项目")
	projectTask := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "项目任务")
	goal := f.createGoal(core.NewGoal{Title: "回收目标", TargetMonth: "2026-12", TargetValue: floatPtr(10)})
	goalTask := f.createTaskIn(core.TaskParent{Type: core.ParentGoal, ID: goal.ID}, "目标任务")
	log, err := f.svc.AddGoalLog(t.Context(), goal.ID, 3, "记一笔")
	if err != nil {
		t.Fatalf("add goal log: %v", err)
	}

	if _, err := f.svc.DeleteTask(t.Context(), task.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	if _, err := f.svc.DeleteProject(t.Context(), project.ID); err != nil {
		t.Fatalf("delete project: %v", err)
	}
	if _, err := f.svc.DeleteGoal(t.Context(), goal.ID); err != nil {
		t.Fatalf("delete goal: %v", err)
	}

	trashTasks, err := f.svc.Trash(t.Context())
	if err != nil {
		t.Fatalf("trash tasks: %v", err)
	}
	for _, id := range []string{task.ID, projectTask.ID, goalTask.ID} {
		if !slices.Contains(taskIDs(trashTasks), id) {
			t.Errorf("trash tasks %v missing %s", taskIDs(trashTasks), id)
		}
	}
	trashProjects, err := f.svc.TrashProjects(t.Context())
	if err != nil {
		t.Fatalf("trash projects: %v", err)
	}
	if !slices.Equal(idsOfProjects(trashProjects), []string{project.ID}) {
		t.Errorf("trash projects = %v, want %s", idsOfProjects(trashProjects), project.ID)
	}
	trashGoals, err := f.svc.TrashGoals(t.Context())
	if err != nil {
		t.Fatalf("trash goals: %v", err)
	}
	if !slices.Equal(idsOfGoals(trashGoals), []string{goal.ID}) {
		t.Errorf("trash goals = %v, want %s", idsOfGoals(trashGoals), goal.ID)
	}

	// Restore one of each kind individually; each goes back to where it was.
	if _, err := f.svc.RestoreTask(t.Context(), task.ID); err != nil {
		t.Fatalf("restore task: %v", err)
	}
	if got := taskIDs(mustInbox(t, f)); !slices.Equal(got, []string{task.ID}) {
		t.Errorf("inbox after restoring task = %v, want %s", got, task.ID)
	}
	if _, err := f.svc.RestoreProject(t.Context(), project.ID); err != nil {
		t.Fatalf("restore project: %v", err)
	}
	if got := idsOfProjects(f.projects()); !slices.Equal(got, []string{project.ID}) {
		t.Errorf("projects after restoring project = %v, want %s", got, project.ID)
	}
	if got := taskIDs(f.projectTasks(project.ID)); !slices.Equal(got, []string{projectTask.ID}) {
		t.Errorf("project tasks after restore = %v, want %s", got, projectTask.ID)
	}
	if _, err := f.svc.RestoreGoal(t.Context(), goal.ID); err != nil {
		t.Fatalf("restore goal: %v", err)
	}
	goals, err := f.svc.Goals(t.Context())
	if err != nil || len(goals) != 1 || goals[0].ID != goal.ID {
		t.Fatalf("goals after restoring goal = %v, err %v, want %s", goals, err, goal.ID)
	}
	logs, err := f.svc.GoalLogs(t.Context(), goal.ID)
	if err != nil || len(logs) != 1 || logs[0].ID != log.ID {
		t.Fatalf("goal logs after restoring goal = %+v, err %v, want %s", logs, err, log.ID)
	}
	goalTasks, err := f.svc.GoalTasks(t.Context(), goal.ID)
	if err != nil || !slices.Equal(taskIDs(goalTasks), []string{goalTask.ID}) {
		t.Fatalf("goal tasks after restore = %v, err %v, want %s", taskIDs(goalTasks), err, goalTask.ID)
	}
	if trash, _ := f.svc.Trash(t.Context()); len(trash) != 0 {
		t.Errorf("trash tasks after individual restores = %v, want empty", taskIDs(trash))
	}
	if trash, _ := f.svc.TrashProjects(t.Context()); len(trash) != 0 {
		t.Errorf("trash projects after individual restores = %v, want empty", idsOfProjects(trash))
	}
	if trash, _ := f.svc.TrashGoals(t.Context()); len(trash) != 0 {
		t.Errorf("trash goals after individual restores = %v, want empty", idsOfGoals(trash))
	}

	// Delete everything again and restore all at once.
	if _, err := f.svc.DeleteTask(t.Context(), task.ID); err != nil {
		t.Fatalf("delete task again: %v", err)
	}
	if _, err := f.svc.DeleteProject(t.Context(), project.ID); err != nil {
		t.Fatalf("delete project again: %v", err)
	}
	if _, err := f.svc.DeleteGoal(t.Context(), goal.ID); err != nil {
		t.Fatalf("delete goal again: %v", err)
	}
	if err := f.svc.RestoreAllFromTrash(t.Context()); err != nil {
		t.Fatalf("restore all from trash: %v", err)
	}
	if got := taskIDs(mustInbox(t, f)); !slices.Equal(got, []string{task.ID}) {
		t.Errorf("inbox after restore all = %v, want %s", got, task.ID)
	}
	if got := idsOfProjects(f.projects()); !slices.Equal(got, []string{project.ID}) {
		t.Errorf("projects after restore all = %v, want %s", got, project.ID)
	}
	if got := taskIDs(f.projectTasks(project.ID)); !slices.Equal(got, []string{projectTask.ID}) {
		t.Errorf("project tasks after restore all = %v, want %s", got, projectTask.ID)
	}
	if goals, err := f.svc.Goals(t.Context()); err != nil || len(goals) != 1 || goals[0].ID != goal.ID {
		t.Errorf("goals after restore all = %v, err %v, want %s", goals, err, goal.ID)
	}
	if logs, err := f.svc.GoalLogs(t.Context(), goal.ID); err != nil || len(logs) != 1 || logs[0].ID != log.ID {
		t.Errorf("goal logs after restore all = %+v, err %v, want %s", logs, err, log.ID)
	}
	if got := taskIDs(f.GoalTasksForTest(t, goal.ID)); !slices.Equal(got, []string{goalTask.ID}) {
		t.Errorf("goal tasks after restore all = %v, want %s", got, goalTask.ID)
	}
}

func (f *fixture) GoalTasksForTest(t *testing.T, goalID string) []core.Task {
	t.Helper()
	tasks, err := f.svc.GoalTasks(t.Context(), goalID)
	if err != nil {
		t.Fatalf("goal tasks: %v", err)
	}
	return tasks
}

func TestCanPurgeAndPurgeProjectBoundaries(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("项目清除")
	if err := f.svc.PurgeProject(t.Context(), project.ID); !errors.Is(err, core.ErrNotInTrash) {
		t.Errorf("purge live project err = %v, want ErrNotInTrash", err)
	}
	deleted, err := f.svc.DeleteProject(t.Context(), project.ID)
	if err != nil {
		t.Fatalf("delete project: %v", err)
	}
	if f.svc.CanPurge(nil) {
		t.Error("CanPurge(nil) = true, want false")
	}
	if f.svc.CanPurge(deleted.DeletedAt) {
		t.Error("CanPurge immediately after delete = true, want false")
	}
	if err := f.svc.PurgeProject(t.Context(), project.ID); !errors.Is(err, core.ErrPurgeTooEarly) {
		t.Errorf("purge too early err = %v, want ErrPurgeTooEarly", err)
	}
	f.advance(30*24*time.Hour - time.Second)
	if f.svc.CanPurge(deleted.DeletedAt) {
		t.Error("CanPurge one second before 30 days = true, want false")
	}
	if err := f.svc.PurgeProject(t.Context(), project.ID); !errors.Is(err, core.ErrPurgeTooEarly) {
		t.Errorf("purge one second early err = %v, want ErrPurgeTooEarly", err)
	}
	f.advance(time.Second)
	if !f.svc.CanPurge(deleted.DeletedAt) {
		t.Error("CanPurge at 30 days = false, want true")
	}
	if err := f.svc.PurgeProject(t.Context(), project.ID); err != nil {
		t.Fatalf("purge project at 30 days: %v", err)
	}
	if _, err := f.store.GetProject(t.Context(), project.ID); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("get purged project err = %v, want ErrNotFound", err)
	}
}

func TestPurgeProjectCascadesTasksAttachmentsOutboxAndBlobs(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("项目清除")
	parent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	root := f.createTaskIn(parent, "根任务")
	child := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: root.ID}, "子任务")
	dir := t.TempDir()
	rootAttachment := f.addEmbedded(root.ID, writeSourceFile(t, dir, "root.txt", "project root blob"))
	childAttachment := f.addEmbedded(child.ID, writeSourceFile(t, dir, "child.txt", "project child blob"))
	blobs := []string{f.blobPath(rootAttachment.SHA256), f.blobPath(childAttachment.SHA256)}

	if _, err := f.svc.DeleteProject(t.Context(), project.ID); err != nil {
		t.Fatalf("delete project: %v", err)
	}
	f.advance(30 * 24 * time.Hour)
	if err := f.svc.PurgeProject(t.Context(), project.ID); err != nil {
		t.Fatalf("purge project: %v", err)
	}
	for _, task := range []core.Task{root, child} {
		if _, err := f.store.GetTask(t.Context(), task.ID); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("get purged task %s err = %v, want ErrNotFound", task.ID, err)
		}
	}
	for _, attachment := range []core.Attachment{rootAttachment, childAttachment} {
		if _, err := f.store.GetAttachment(t.Context(), attachment.ID); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("get purged attachment %s err = %v, want ErrNotFound", attachment.ID, err)
		}
	}
	for _, blob := range blobs {
		if _, err := os.Stat(blob); !os.IsNotExist(err) {
			t.Errorf("blob %s still exists after project purge: err = %v", blob, err)
		}
	}
	pairs := outboxPairs(t, f)
	want := []string{
		"project:create", "task:create", "task:create", "attachment:create", "attachment:create",
		"project:delete", "task:delete", "task:delete", "attachment:delete", "attachment:delete",
		"attachment:purge", "attachment:purge", "task:purge", "task:purge", "project:purge",
	}
	if !slices.Equal(pairs, want) {
		t.Errorf("outbox = %v, want %v", pairs, want)
	}
}

func TestPurgeGoalCascadesProjectsTasksAttachmentsOutboxAndBlobs(t *testing.T) {
	f := newFixture(t)
	goal := f.createGoal(core.NewGoal{Title: "目标清除", TargetMonth: "2026-12", TargetValue: floatPtr(10)})
	log, err := f.svc.AddGoalLog(t.Context(), goal.ID, 2, "")
	if err != nil {
		t.Fatalf("add goal log: %v", err)
	}
	goalTask := f.createTaskIn(core.TaskParent{Type: core.ParentGoal, ID: goal.ID}, "目标直属任务")
	project := f.createProjectInGoal("目标项目", goal.ID)
	projectTask := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "目标项目任务")
	dir := t.TempDir()
	goalAttachment := f.addEmbedded(goalTask.ID, writeSourceFile(t, dir, "goal.txt", "goal blob"))
	projectAttachment := f.addEmbedded(projectTask.ID, writeSourceFile(t, dir, "project.txt", "goal project blob"))
	blobs := []string{f.blobPath(goalAttachment.SHA256), f.blobPath(projectAttachment.SHA256)}

	if _, err := f.svc.DeleteGoal(t.Context(), goal.ID); err != nil {
		t.Fatalf("delete goal: %v", err)
	}
	f.advance(30 * 24 * time.Hour)
	if err := f.svc.PurgeGoal(t.Context(), goal.ID); err != nil {
		t.Fatalf("purge goal: %v", err)
	}
	if _, err := f.store.GetGoal(t.Context(), goal.ID); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("get purged goal err = %v, want ErrNotFound", err)
	}
	if _, err := f.store.GetGoalLog(t.Context(), log.ID); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("get purged goal log err = %v, want ErrNotFound", err)
	}
	if _, err := f.store.GetProject(t.Context(), project.ID); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("get purged project err = %v, want ErrNotFound", err)
	}
	for _, task := range []core.Task{goalTask, projectTask} {
		if _, err := f.store.GetTask(t.Context(), task.ID); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("get purged task %s err = %v, want ErrNotFound", task.ID, err)
		}
	}
	for _, attachment := range []core.Attachment{goalAttachment, projectAttachment} {
		if _, err := f.store.GetAttachment(t.Context(), attachment.ID); !errors.Is(err, core.ErrNotFound) {
			t.Errorf("get purged attachment %s err = %v, want ErrNotFound", attachment.ID, err)
		}
	}
	for _, blob := range blobs {
		if _, err := os.Stat(blob); !os.IsNotExist(err) {
			t.Errorf("blob %s still exists after goal purge: err = %v", blob, err)
		}
	}
	pairs := outboxPairs(t, f)
	for _, want := range []string{
		"goal:purge", "goal_log:purge", "project:purge", "task:purge", "attachment:purge",
	} {
		if !slices.Contains(pairs, want) {
			t.Errorf("outbox %v is missing %s", pairs, want)
		}
	}
}

func TestGoalDeleteRestoreCascadesProjectsTasksAttachmentsButKeepsIndividuallyDeleted(t *testing.T) {
	f := newFixture(t)
	goal := f.createGoal(core.NewGoal{Title: "级联目标", TargetMonth: "2026-12", TargetValue: floatPtr(10)})
	log, err := f.svc.AddGoalLog(t.Context(), goal.ID, 5, "")
	if err != nil {
		t.Fatalf("add goal log: %v", err)
	}
	individualLog, err := f.svc.AddGoalLog(t.Context(), goal.ID, 2, "单独删掉")
	if err != nil {
		t.Fatalf("add individual goal log: %v", err)
	}
	goalParent := core.TaskParent{Type: core.ParentGoal, ID: goal.ID}
	goalTask := f.createTaskIn(goalParent, "目标直属")
	project := f.createProjectInGoal("目标项目", goal.ID)
	projectParent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	projectTask := f.createTaskIn(projectParent, "项目根")
	projectSubtask := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: projectTask.ID}, "项目子任务")
	individualProject := f.createProjectInGoal("单独删掉的项目", goal.ID)
	individuallyDeleted := f.createTaskIn(goalParent, "单独删掉的任务")
	dir := t.TempDir()
	goalAttachment := f.addEmbedded(goalTask.ID, writeSourceFile(t, dir, "goal.txt", "goal cascaded blob"))
	projectAttachment := f.addEmbedded(projectSubtask.ID, writeSourceFile(t, dir, "project.txt", "project cascaded blob"))
	individualAttachment := f.addEmbedded(individuallyDeleted.ID, writeSourceFile(t, dir, "individual.txt", "individual blob"))
	f.advance(time.Minute)
	if _, err := f.svc.DeleteTask(t.Context(), individuallyDeleted.ID); err != nil {
		t.Fatalf("delete task on its own: %v", err)
	}
	if _, err := f.svc.DeleteProject(t.Context(), individualProject.ID); err != nil {
		t.Fatalf("delete project on its own: %v", err)
	}
	if _, err := f.svc.DeleteGoalLog(t.Context(), individualLog.ID); err != nil {
		t.Fatalf("delete goal log on its own: %v", err)
	}
	earlierDeletedAt := *f.storedTask(individuallyDeleted.ID).DeletedAt
	earlierProjectDeletedAt := *f.storedProject(individualProject.ID).DeletedAt
	var earlierAttachmentDeletedAt time.Time
	storedIndividualAttachments, err := f.store.TaskAttachments(t.Context(), individuallyDeleted.ID, true)
	if err != nil || len(storedIndividualAttachments) != 1 {
		t.Fatalf("individually deleted attachments = %+v, err %v", storedIndividualAttachments, err)
	}
	earlierAttachmentDeletedAt = *storedIndividualAttachments[0].DeletedAt

	f.advance(time.Hour)
	deleted, err := f.svc.DeleteGoal(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("delete goal: %v", err)
	}
	cascadeAt := *deleted.DeletedAt
	if cascadeAt != f.now {
		t.Errorf("goal deleted_at = %v, want %v", cascadeAt, f.now)
	}
	if goals, err := f.svc.Goals(t.Context()); err != nil || len(goals) != 0 {
		t.Errorf("active goals after delete = %+v, err %v, want none", goals, err)
	}
	if projects := f.projects(); len(projects) != 0 {
		t.Errorf("active projects after goal delete = %v, want none", idsOfProjects(projects))
	}
	for _, task := range []core.Task{goalTask, projectTask, projectSubtask} {
		stored := f.storedTask(task.ID)
		if !stored.Deleted || stored.DeletedAt == nil || !stored.DeletedAt.Equal(cascadeAt) {
			t.Errorf("task %q after goal delete = deleted %v at %v, want deleted at %v",
				task.Title, stored.Deleted, stored.DeletedAt, cascadeAt)
		}
	}
	if got := f.storedTask(individuallyDeleted.ID); got.DeletedAt == nil || !got.DeletedAt.Equal(earlierDeletedAt) {
		t.Errorf("individually deleted task deleted_at = %v, want earlier %v", got.DeletedAt, earlierDeletedAt)
	}
	if got := f.storedProject(individualProject.ID); got.DeletedAt == nil || !got.DeletedAt.Equal(earlierProjectDeletedAt) {
		t.Errorf("individually deleted project deleted_at = %v, want earlier %v", got.DeletedAt, earlierProjectDeletedAt)
	}
	trashProjects, err := f.svc.TrashProjects(t.Context())
	if err != nil || len(trashProjects) != 2 ||
		!slices.Contains(idsOfProjects(trashProjects), project.ID) ||
		!slices.Contains(idsOfProjects(trashProjects), individualProject.ID) {
		t.Errorf("trash projects after goal delete = %v, err %v, want %s and %s", idsOfProjects(trashProjects), err, project.ID, individualProject.ID)
	}
	storedIndividualLog, err := f.store.GetGoalLog(t.Context(), individualLog.ID)
	if err != nil {
		t.Fatalf("get individual goal log: %v", err)
	}
	if !storedIndividualLog.Deleted || storedIndividualLog.DeletedAt == nil || !storedIndividualLog.DeletedAt.Equal(earlierDeletedAt) {
		t.Errorf("individual goal log after goal delete = deleted %v at %v, want still deleted at earlier %v",
			storedIndividualLog.Deleted, storedIndividualLog.DeletedAt, earlierDeletedAt)
	}
	trashGoals, err := f.svc.TrashGoals(t.Context())
	if err != nil || !slices.Equal(idsOfGoals(trashGoals), []string{goal.ID}) {
		t.Errorf("trash goals after goal delete = %v, err %v, want %s", idsOfGoals(trashGoals), err, goal.ID)
	}
	for _, attachment := range []core.Attachment{goalAttachment, projectAttachment} {
		stored, err := f.store.GetAttachment(t.Context(), attachment.ID)
		if err != nil {
			t.Fatalf("get attachment %s: %v", attachment.ID, err)
		}
		if !stored.Deleted || stored.DeletedAt == nil || !stored.DeletedAt.Equal(cascadeAt) {
			t.Errorf("attachment %s after goal delete = deleted %v at %v, want deleted at %v",
				attachment.OriginalName, stored.Deleted, stored.DeletedAt, cascadeAt)
		}
	}
	storedIndividual, err := f.store.GetAttachment(t.Context(), individualAttachment.ID)
	if err != nil {
		t.Fatalf("get individual attachment: %v", err)
	}
	if storedIndividual.DeletedAt == nil || !storedIndividual.DeletedAt.Equal(earlierAttachmentDeletedAt) {
		t.Errorf("individual attachment deleted_at = %v, want earlier %v", storedIndividual.DeletedAt, earlierAttachmentDeletedAt)
	}

	f.advance(time.Hour)
	restored, err := f.svc.RestoreGoal(t.Context(), goal.ID)
	if err != nil {
		t.Fatalf("restore goal: %v", err)
	}
	if restored.Deleted || restored.DeletedAt != nil {
		t.Errorf("restored goal = %+v, want live", restored)
	}
	if goals, err := f.svc.Goals(t.Context()); err != nil || len(goals) != 1 || goals[0].ID != goal.ID {
		t.Errorf("goals after restore = %+v, err %v, want %s", goals, err, goal.ID)
	}
	if logs, err := f.svc.GoalLogs(t.Context(), goal.ID); err != nil || len(logs) != 1 || logs[0].ID != log.ID {
		t.Errorf("goal logs after restore = %+v, err %v, want only %s", logs, err, log.ID)
	}
	if got := idsOfProjects(f.projects()); !slices.Equal(got, []string{project.ID}) {
		t.Errorf("projects after restore = %v, want %s", got, project.ID)
	}
	if trashProjects, err := f.svc.TrashProjects(t.Context()); err != nil || !slices.Equal(idsOfProjects(trashProjects), []string{individualProject.ID}) {
		t.Errorf("trash projects after goal restore = %v, err %v, want only %s", idsOfProjects(trashProjects), err, individualProject.ID)
	}
	storedIndividualLog, err = f.store.GetGoalLog(t.Context(), individualLog.ID)
	if err != nil {
		t.Fatalf("get individual goal log after restore: %v", err)
	}
	if !storedIndividualLog.Deleted || storedIndividualLog.DeletedAt == nil || !storedIndividualLog.DeletedAt.Equal(earlierDeletedAt) {
		t.Errorf("individual goal log after goal restore = deleted %v at %v, want still deleted at earlier %v",
			storedIndividualLog.Deleted, storedIndividualLog.DeletedAt, earlierDeletedAt)
	}
	if got := taskIDs(f.projectTasks(project.ID)); len(got) != 2 || !slices.Contains(got, projectTask.ID) || !slices.Contains(got, projectSubtask.ID) {
		t.Errorf("project tasks after restore = %v, want root and subtask", got)
	}
	if storedSubtask := f.storedTask(projectSubtask.ID); storedSubtask.ParentID != projectTask.ID {
		t.Errorf("restored subtask parent = %s, want %s", storedSubtask.ParentID, projectTask.ID)
	}
	if got := taskIDs(f.GoalTasksForTest(t, goal.ID)); !slices.Equal(got, []string{goalTask.ID}) {
		t.Errorf("goal tasks after restore = %v, want only %s (individually deleted stays in Trash)", got, goalTask.ID)
	}
	if trash, _ := f.svc.Trash(t.Context()); !slices.Equal(taskIDs(trash), []string{individuallyDeleted.ID}) {
		t.Errorf("trash after goal restore = %v, want only %s", taskIDs(trash), individuallyDeleted.ID)
	}
	for _, attachment := range []core.Attachment{goalAttachment, projectAttachment} {
		stored, err := f.store.GetAttachment(t.Context(), attachment.ID)
		if err != nil {
			t.Fatalf("get restored attachment %s: %v", attachment.ID, err)
		}
		if stored.Deleted || stored.DeletedAt != nil {
			t.Errorf("attachment %s after goal restore = deleted %v at %v, want live", attachment.OriginalName, stored.Deleted, stored.DeletedAt)
		}
	}
	if got := f.attachments(projectSubtask.ID); len(got) != 1 || got[0].ID != projectAttachment.ID {
		t.Errorf("project subtask attachments after goal restore = %+v, want %s", got, projectAttachment.ID)
	}
	storedIndividual, err = f.store.GetAttachment(t.Context(), individualAttachment.ID)
	if err != nil {
		t.Fatalf("get individual attachment after restore: %v", err)
	}
	if !storedIndividual.Deleted || storedIndividual.DeletedAt == nil || !storedIndividual.DeletedAt.Equal(earlierAttachmentDeletedAt) {
		t.Errorf("individual attachment after goal restore = deleted %v at %v, want still deleted at earlier %v",
			storedIndividual.Deleted, storedIndividual.DeletedAt, earlierAttachmentDeletedAt)
	}
	progress, err := f.svc.GoalProgress(t.Context(), goal.ID)
	if err != nil || !almostEqual(progress.Sum, 5) {
		t.Errorf("goal progress after restore = %+v, err %v, want sum 5", progress, err)
	}
}
