package core_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"todo/core"
)

func TestCreateTaskAppearsInInbox(t *testing.T) {
	f := newFixture(t)

	got, err := f.svc.CreateTask(t.Context(), core.NewTask{Title: "买牛奶", Notes: "全脂两盒"})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	if !isUUID(got.ID) {
		t.Errorf("task id %q is not a UUID", got.ID)
	}
	if got.Title != "买牛奶" {
		t.Errorf("title = %q, want 买牛奶", got.Title)
	}
	if got.Notes != "全脂两盒" {
		t.Errorf("notes = %q, want 全脂两盒", got.Notes)
	}
	if !got.CreatedAt.Equal(f.now) {
		t.Errorf("created_at = %v, want %v", got.CreatedAt, f.now)
	}
	if !got.UpdatedAt.Equal(f.now) {
		t.Errorf("updated_at = %v, want %v", got.UpdatedAt, f.now)
	}
	if got.UpdatedByDeviceID != f.store.DeviceID() {
		t.Errorf("updated_by_device_id = %q, want %q", got.UpdatedByDeviceID, f.store.DeviceID())
	}
	if got.CompletedAt != nil {
		t.Errorf("completed_at = %v, want nil", got.CompletedAt)
	}
	if got.DeletedAt != nil {
		t.Errorf("deleted_at = %v, want nil", got.DeletedAt)
	}

	inbox, err := f.svc.Inbox(t.Context())
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	if len(inbox) != 1 {
		t.Fatalf("inbox has %d tasks, want 1", len(inbox))
	}
	if inbox[0].ID != got.ID {
		t.Errorf("inbox task id = %q, want %q", inbox[0].ID, got.ID)
	}
	if inbox[0].Title != "买牛奶" {
		t.Errorf("inbox title = %q, want 买牛奶", inbox[0].Title)
	}
	if inbox[0].Notes != "全脂两盒" {
		t.Errorf("inbox notes = %q, want 全脂两盒", inbox[0].Notes)
	}
}

func TestInboxKeepsCreationOrder(t *testing.T) {
	f := newFixture(t)
	first := f.createTask("第一")
	second := f.createTask("第二")
	third := f.createTask("第三")

	inbox, err := f.svc.Inbox(t.Context())
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	want := []string{first.ID, second.ID, third.ID}
	if got := taskIDs(inbox); !slices.Equal(got, want) {
		t.Errorf("inbox order = %v, want %v", got, want)
	}
}

func TestEditTaskTitleAndNotes(t *testing.T) {
	f := newFixture(t)
	created, err := f.svc.CreateTask(t.Context(), core.NewTask{Title: "旧标题", Notes: "原始备注"})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}

	f.advance(2 * time.Hour)
	newTitle := "新标题"
	afterTitle, err := f.svc.UpdateTask(t.Context(), created.ID, core.TaskPatch{Title: &newTitle})
	if err != nil {
		t.Fatalf("update title: %v", err)
	}
	if afterTitle.Title != "新标题" {
		t.Errorf("title = %q, want 新标题", afterTitle.Title)
	}
	if afterTitle.Notes != "原始备注" {
		t.Errorf("notes after title-only patch = %q, want 原始备注", afterTitle.Notes)
	}
	if !afterTitle.CreatedAt.Equal(created.CreatedAt) {
		t.Errorf("created_at changed to %v, want %v", afterTitle.CreatedAt, created.CreatedAt)
	}
	if !afterTitle.UpdatedAt.Equal(f.now) {
		t.Errorf("updated_at = %v, want %v", afterTitle.UpdatedAt, f.now)
	}
	if afterTitle.UpdatedByDeviceID != f.store.DeviceID() {
		t.Errorf("updated_by_device_id = %q, want %q", afterTitle.UpdatedByDeviceID, f.store.DeviceID())
	}

	f.advance(3 * time.Hour)
	newNotes := "第一行\n第二行"
	if _, err := f.svc.UpdateTask(t.Context(), created.ID, core.TaskPatch{Notes: &newNotes}); err != nil {
		t.Fatalf("update notes: %v", err)
	}

	inbox, err := f.svc.Inbox(t.Context())
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	if len(inbox) != 1 {
		t.Fatalf("inbox has %d tasks, want 1", len(inbox))
	}
	if inbox[0].Title != "新标题" {
		t.Errorf("inbox title = %q, want 新标题", inbox[0].Title)
	}
	if inbox[0].Notes != newNotes {
		t.Errorf("inbox notes = %q, want %q", inbox[0].Notes, newNotes)
	}
	if !inbox[0].UpdatedAt.Equal(f.now) {
		t.Errorf("inbox updated_at = %v, want %v", inbox[0].UpdatedAt, f.now)
	}
}

func TestCompleteTaskMovesFromInboxToCompleted(t *testing.T) {
	f := newFixture(t)
	created := f.createTask("写周报")
	f.advance(time.Hour)

	completed, err := f.svc.CompleteTask(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("complete task: %v", err)
	}
	if completed.CompletedAt == nil || !completed.CompletedAt.Equal(f.now) {
		t.Errorf("completed_at = %v, want %v", completed.CompletedAt, f.now)
	}
	if !completed.UpdatedAt.Equal(f.now) {
		t.Errorf("updated_at = %v, want %v", completed.UpdatedAt, f.now)
	}
	if completed.UpdatedByDeviceID != f.store.DeviceID() {
		t.Errorf("updated_by_device_id = %q, want %q", completed.UpdatedByDeviceID, f.store.DeviceID())
	}

	inbox, err := f.svc.Inbox(t.Context())
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	if len(inbox) != 0 {
		t.Errorf("inbox has %d tasks after completing, want 0", len(inbox))
	}

	completedView, err := f.svc.Completed(t.Context())
	if err != nil {
		t.Fatalf("completed: %v", err)
	}
	if len(completedView) != 1 {
		t.Fatalf("completed has %d tasks, want 1", len(completedView))
	}
	if completedView[0].ID != created.ID {
		t.Errorf("completed task id = %q, want %q", completedView[0].ID, created.ID)
	}
	if completedView[0].CompletedAt == nil || !completedView[0].CompletedAt.Equal(f.now) {
		t.Errorf("completed task completed_at = %v, want %v", completedView[0].CompletedAt, f.now)
	}
}

func TestDeleteTaskMovesToTrash(t *testing.T) {
	f := newFixture(t)
	incomplete := f.createTask("未完成的任务")
	completedTask := f.createTask("已完成的任务")
	if _, err := f.svc.CompleteTask(t.Context(), completedTask.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	f.advance(time.Hour)

	deleted, err := f.svc.DeleteTask(t.Context(), incomplete.ID)
	if err != nil {
		t.Fatalf("delete task: %v", err)
	}
	if !deleted.Deleted {
		t.Error("deleted flag = false, want true")
	}
	if deleted.DeletedAt == nil || !deleted.DeletedAt.Equal(f.now) {
		t.Errorf("deleted_at = %v, want %v", deleted.DeletedAt, f.now)
	}
	if !deleted.UpdatedAt.Equal(f.now) {
		t.Errorf("updated_at = %v, want %v", deleted.UpdatedAt, f.now)
	}
	if deleted.UpdatedByDeviceID != f.store.DeviceID() {
		t.Errorf("updated_by_device_id = %q, want %q", deleted.UpdatedByDeviceID, f.store.DeviceID())
	}
	if _, err := f.svc.DeleteTask(t.Context(), completedTask.ID); err != nil {
		t.Fatalf("delete completed task: %v", err)
	}

	inbox, err := f.svc.Inbox(t.Context())
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	if len(inbox) != 0 {
		t.Errorf("inbox has %d tasks, want 0", len(inbox))
	}
	completedView, err := f.svc.Completed(t.Context())
	if err != nil {
		t.Fatalf("completed: %v", err)
	}
	if len(completedView) != 0 {
		t.Errorf("completed has %d tasks, want 0", len(completedView))
	}
	trash, err := f.svc.Trash(t.Context())
	if err != nil {
		t.Fatalf("trash: %v", err)
	}
	wantIDs := []string{incomplete.ID, completedTask.ID}
	slices.Sort(wantIDs)
	if got := sortedTaskIDs(trash); !slices.Equal(got, wantIDs) {
		t.Errorf("trash ids = %v, want %v", got, wantIDs)
	}
	for _, task := range trash {
		if task.DeletedAt == nil || !task.DeletedAt.Equal(f.now) {
			t.Errorf("trash task %q deleted_at = %v, want %v", task.Title, task.DeletedAt, f.now)
		}
	}
}

func TestRestoreTaskReturnsToOriginalView(t *testing.T) {
	f := newFixture(t)
	inboxTask := f.createTask("收件箱任务")
	completedTask := f.createTask("已完成任务")
	if _, err := f.svc.CompleteTask(t.Context(), completedTask.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	if _, err := f.svc.DeleteTask(t.Context(), inboxTask.ID); err != nil {
		t.Fatalf("delete inbox task: %v", err)
	}
	if _, err := f.svc.DeleteTask(t.Context(), completedTask.ID); err != nil {
		t.Fatalf("delete completed task: %v", err)
	}
	f.advance(time.Hour)

	restored, err := f.svc.RestoreTask(t.Context(), inboxTask.ID)
	if err != nil {
		t.Fatalf("restore inbox task: %v", err)
	}
	if restored.Deleted {
		t.Error("restored task still marked deleted")
	}
	if restored.DeletedAt != nil {
		t.Errorf("restored deleted_at = %v, want nil", restored.DeletedAt)
	}
	if !restored.UpdatedAt.Equal(f.now) {
		t.Errorf("restored updated_at = %v, want %v", restored.UpdatedAt, f.now)
	}
	if _, err := f.svc.RestoreTask(t.Context(), completedTask.ID); err != nil {
		t.Fatalf("restore completed task: %v", err)
	}

	inbox, err := f.svc.Inbox(t.Context())
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	if got, want := taskIDs(inbox), []string{inboxTask.ID}; !slices.Equal(got, want) {
		t.Errorf("inbox ids = %v, want %v", got, want)
	}
	completedView, err := f.svc.Completed(t.Context())
	if err != nil {
		t.Fatalf("completed: %v", err)
	}
	if got, want := taskIDs(completedView), []string{completedTask.ID}; !slices.Equal(got, want) {
		t.Errorf("completed ids = %v, want %v", got, want)
	}
	trash, err := f.svc.Trash(t.Context())
	if err != nil {
		t.Fatalf("trash: %v", err)
	}
	if len(trash) != 0 {
		t.Errorf("trash has %d tasks after restore, want 0", len(trash))
	}
}

func TestPurgeTaskRefusedUntilThirtyDaysInTrash(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("旧任务")
	if _, err := f.svc.DeleteTask(t.Context(), task.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}

	f.advance(30*24*time.Hour - time.Second)
	if err := f.svc.PurgeTask(t.Context(), task.ID); !errors.Is(err, core.ErrPurgeTooEarly) {
		t.Fatalf("purge one second early: err = %v, want ErrPurgeTooEarly", err)
	}
	trash, err := f.svc.Trash(t.Context())
	if err != nil {
		t.Fatalf("trash: %v", err)
	}
	if len(trash) != 1 {
		t.Errorf("trash has %d tasks after refused purge, want 1", len(trash))
	}

	f.advance(time.Second)
	if err := f.svc.PurgeTask(t.Context(), task.ID); err != nil {
		t.Fatalf("purge at 30 days: %v", err)
	}
	trash, err = f.svc.Trash(t.Context())
	if err != nil {
		t.Fatalf("trash: %v", err)
	}
	if len(trash) != 0 {
		t.Errorf("trash has %d tasks after purge, want 0", len(trash))
	}
}

func TestPurgeTaskRefusesTaskNotInTrash(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("在箱任务")

	if err := f.svc.PurgeTask(t.Context(), task.ID); !errors.Is(err, core.ErrNotInTrash) {
		t.Fatalf("purge live task: err = %v, want ErrNotInTrash", err)
	}
	inbox, err := f.svc.Inbox(t.Context())
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	if len(inbox) != 1 {
		t.Errorf("inbox has %d tasks after refused purge, want 1", len(inbox))
	}
}

func TestDeletingTrashedTaskKeepsOriginalDeletedAt(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("已删任务")
	deleted, err := f.svc.DeleteTask(t.Context(), task.ID)
	if err != nil {
		t.Fatalf("delete task: %v", err)
	}
	if deleted.DeletedAt == nil {
		t.Fatal("deleted_at = nil, want a timestamp")
	}
	firstDeletedAt := *deleted.DeletedAt

	f.advance(10 * 24 * time.Hour)
	again, err := f.svc.DeleteTask(t.Context(), task.ID)
	if err != nil {
		t.Fatalf("delete task again: %v", err)
	}
	if again.DeletedAt == nil || !again.DeletedAt.Equal(firstDeletedAt) {
		t.Errorf("deleted_at = %v, want original %v", again.DeletedAt, firstDeletedAt)
	}
	if !again.UpdatedAt.Equal(firstDeletedAt) {
		t.Errorf("updated_at = %v, want %v (no write on repeat delete)", again.UpdatedAt, firstDeletedAt)
	}

	f.advance(20 * 24 * time.Hour)
	if err := f.svc.PurgeTask(t.Context(), task.ID); err != nil {
		t.Fatalf("purge 30 days after first delete: %v", err)
	}
}

func TestRestoringLiveTaskIsANoOp(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("在箱任务")
	f.advance(time.Hour)

	restored, err := f.svc.RestoreTask(t.Context(), task.ID)
	if err != nil {
		t.Fatalf("restore live task: %v", err)
	}
	if restored.Deleted {
		t.Error("restored live task marked deleted")
	}
	if !restored.UpdatedAt.Equal(task.UpdatedAt) {
		t.Errorf("updated_at = %v, want unchanged %v", restored.UpdatedAt, task.UpdatedAt)
	}
	inbox, err := f.svc.Inbox(t.Context())
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	if len(inbox) != 1 {
		t.Errorf("inbox has %d tasks after restoring a live task, want 1", len(inbox))
	}
}

func TestInboxWithCompletedKeepsCompletedTasksInPlace(t *testing.T) {
	f := newFixture(t)
	first := f.createTask("未完成")
	second := f.createTask("已完成")
	third := f.createTask("已删除")
	fourth := f.createTask("后面的未完成")
	if _, err := f.svc.CompleteTask(t.Context(), second.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	if _, err := f.svc.DeleteTask(t.Context(), third.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}

	inbox, err := f.svc.Inbox(t.Context())
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	if got, want := taskIDs(inbox), []string{first.ID, fourth.ID}; !slices.Equal(got, want) {
		t.Errorf("inbox ids = %v, want only the unfinished %v", got, want)
	}

	all, err := f.svc.InboxWithCompleted(t.Context())
	if err != nil {
		t.Fatalf("inbox with completed: %v", err)
	}
	if got, want := taskIDs(all), []string{first.ID, second.ID, fourth.ID}; !slices.Equal(got, want) {
		t.Fatalf("inbox with completed ids = %v, want %v", got, want)
	}
	if all[0].CompletedAt != nil {
		t.Errorf("first task completed_at = %v, want nil", all[0].CompletedAt)
	}
	if all[1].CompletedAt == nil {
		t.Errorf("second task completed_at = nil, want the completion time")
	}
	if all[2].CompletedAt != nil {
		t.Errorf("fourth task completed_at = %v, want nil", all[2].CompletedAt)
	}
}

func TestTaskTitleIsTrimmedAndMustNotBeBlank(t *testing.T) {
	f := newFixture(t)

	created, err := f.svc.CreateTask(t.Context(), core.NewTask{Title: "  买牛奶  "})
	if err != nil {
		t.Fatalf("create task: %v", err)
	}
	if created.Title != "买牛奶" {
		t.Errorf("title = %q, want trimmed 买牛奶", created.Title)
	}

	if _, err := f.svc.CreateTask(t.Context(), core.NewTask{Title: "   "}); !errors.Is(err, core.ErrEmptyTitle) {
		t.Fatalf("create blank title: err = %v, want ErrEmptyTitle", err)
	}
	if got, want := taskIDs(mustInbox(t, f)), []string{created.ID}; !slices.Equal(got, want) {
		t.Errorf("inbox ids = %v, want %v", got, want)
	}

	blank := "  "
	if _, err := f.svc.UpdateTask(t.Context(), created.ID, core.TaskPatch{Title: &blank}); !errors.Is(err, core.ErrEmptyTitle) {
		t.Fatalf("update blank title: err = %v, want ErrEmptyTitle", err)
	}
	padded := "  写周报  "
	updated, err := f.svc.UpdateTask(t.Context(), created.ID, core.TaskPatch{Title: &padded})
	if err != nil {
		t.Fatalf("update title: %v", err)
	}
	if updated.Title != "写周报" {
		t.Errorf("updated title = %q, want trimmed 写周报", updated.Title)
	}
}

func mustInbox(t *testing.T, f *fixture) []core.Task {
	t.Helper()
	tasks, err := f.svc.Inbox(t.Context())
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	return tasks
}

func TestCreateTaskWithPlannedDateSkipsTheInbox(t *testing.T) {
	f := newFixture(t)

	dated, err := f.svc.CreateTask(t.Context(), core.NewTask{Title: "今天做", PlannedDate: "2026-12-29"})
	if err != nil {
		t.Fatalf("create dated task: %v", err)
	}
	if dated.PlannedDate != "2026-12-29" {
		t.Errorf("planned_date = %q, want 2026-12-29", dated.PlannedDate)
	}
	if inbox, err := f.svc.Inbox(t.Context()); err != nil || len(inbox) != 0 {
		t.Errorf("inbox = %v (err %v), want empty: a dated Task is not in the Inbox", taskIDs(inbox), err)
	}
	today, err := f.svc.Today(t.Context())
	if err != nil || len(today) != 1 || today[0].ID != dated.ID {
		t.Errorf("today = %v (err %v), want the dated Task", taskIDs(today), err)
	}
	if _, err := f.svc.CreateTask(t.Context(), core.NewTask{Title: "坏日期", PlannedDate: "tomorrow"}); !errors.Is(err, core.ErrInvalidDate) {
		t.Errorf("create with an invalid Planned Date: err = %v, want ErrInvalidDate", err)
	}
}

func TestInboxListsSubtasksUnderTheirTask(t *testing.T) {
	f := newFixture(t)

	first := f.createTask("第一")
	sub := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: first.ID}, "第一的子任务")
	subSub := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: sub.ID}, "孙任务")
	datedSub := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: first.ID}, "有计划日的子任务")
	f.setTask(datedSub.ID, core.TaskPatch{PlannedDate: strPtr("2026-12-29")})
	completedSub := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: first.ID}, "已完成的子任务")
	if _, err := f.svc.CompleteTask(t.Context(), completedSub.ID); err != nil {
		t.Fatalf("complete subtask: %v", err)
	}
	deletedSub := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: first.ID}, "已删除的子任务")
	if _, err := f.svc.DeleteTask(t.Context(), deletedSub.ID); err != nil {
		t.Fatalf("delete subtask: %v", err)
	}
	// A Subtask of a dated Task, which is not in the Inbox, is not either.
	dated := f.createDated("有日期", "2026-12-29", "")
	f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: dated.ID}, "日期任务的子任务")
	second := f.createTask("第二")

	// Inbox lists the Inbox's own Tasks; InboxWithCompleted, their Subtasks too.
	roots, err := f.svc.Inbox(t.Context())
	if err != nil {
		t.Fatalf("inbox: %v", err)
	}
	if got, want := taskIDs(roots), []string{first.ID, second.ID}; !slices.Equal(got, want) {
		t.Errorf("inbox = %v, want the Inbox's own Tasks %v", got, want)
	}
	all, err := f.svc.InboxWithCompleted(t.Context())
	if err != nil {
		t.Fatalf("inbox with completed: %v", err)
	}
	// The roots come first, in Order; the Subtasks follow, each parent's in
	// Order, in whatever group order the query yields.
	if got := taskIDs(all); !slices.Equal(got[:2], []string{first.ID, second.ID}) {
		t.Errorf("inbox with subtasks = %v, want the roots %v first", got, []string{first.ID, second.ID})
	}
	if got := sortedTaskIDs(all); !slices.Equal(got, sortedTaskIDs([]core.Task{first, second, sub, datedSub, completedSub, subSub})) {
		t.Errorf("inbox with subtasks = %v, want %v (the roots, then the live Subtasks whatever their dates; the deleted one left out)", got, sortedTaskIDs([]core.Task{first, second, sub, datedSub, completedSub, subSub}))
	}
}

func TestSubtasksAndParentTask(t *testing.T) {
	f := newFixture(t)

	parent := f.createTask("父任务")
	first := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: parent.ID}, "子任务一")
	second := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: parent.ID}, "子任务二")
	done := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: parent.ID}, "完成的子任务")
	if _, err := f.svc.CompleteTask(t.Context(), done.ID); err != nil {
		t.Fatalf("complete subtask: %v", err)
	}
	f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: first.ID}, "孙任务")
	f.createTask("别的任务")

	subtasks, err := f.svc.Subtasks(t.Context(), parent.ID)
	if err != nil {
		t.Fatalf("subtasks: %v", err)
	}
	if got, want := taskIDs(subtasks), []string{first.ID, second.ID, done.ID}; !slices.Equal(got, want) {
		t.Errorf("subtasks = %v, want %v in Order, completed ones included", got, want)
	}
	if subtasks, err := f.svc.Subtasks(t.Context(), second.ID); err != nil || len(subtasks) != 0 {
		t.Errorf("subtasks of a Task without any = %v (err %v), want none", taskIDs(subtasks), err)
	}
	if _, err := f.svc.Subtasks(t.Context(), "no-such-task"); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("subtasks of an unknown Task: err = %v, want ErrNotFound", err)
	}

	got, ok, err := f.svc.ParentTask(t.Context(), first.ID)
	if err != nil || !ok || got.ID != parent.ID {
		t.Errorf("parent of a Subtask = %v, %v (err %v), want %v", got.ID, ok, err, parent.ID)
	}
	if _, ok, err := f.svc.ParentTask(t.Context(), parent.ID); err != nil || ok {
		t.Errorf("parent of a Task that is not a Subtask: ok = %v (err %v), want false", ok, err)
	}
	if _, _, err := f.svc.ParentTask(t.Context(), "no-such-task"); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("parent of an unknown Task: err = %v, want ErrNotFound", err)
	}
	parents, err := f.svc.ParentsOf(t.Context(), []core.Task{first, second, parent})
	if err != nil {
		t.Fatalf("parents of: %v", err)
	}
	if len(parents) != 2 || parents[first.ID].ID != parent.ID || parents[second.ID].ID != parent.ID {
		t.Errorf("parents of = %v, want the parent of both Subtasks keyed by theirs, and nothing for the parent itself", parents)
	}
	if parents, err := f.svc.ParentsOf(t.Context(), nil); err != nil || len(parents) != 0 {
		t.Errorf("parents of nothing = %v (err %v), want empty", parents, err)
	}

	// A Subtask whose parent was deleted still names it; ParentsOf, made for
	// the rows of a View, leaves a deleted parent out.
	if _, err := f.svc.DeleteTask(t.Context(), second.ID); err != nil {
		t.Fatalf("delete subtask: %v", err)
	}
	got, ok, err = f.svc.ParentTask(t.Context(), second.ID)
	if err != nil || !ok || got.ID != parent.ID {
		t.Errorf("parent of a deleted Subtask = %v, %v (err %v), want its parent still", got.ID, ok, err)
	}
	if _, err := f.svc.DeleteTask(t.Context(), parent.ID); err != nil {
		t.Fatalf("delete parent: %v", err)
	}
	if got, ok, err = f.svc.ParentTask(t.Context(), first.ID); err != nil || !ok || got.ID != parent.ID || !got.Deleted {
		t.Errorf("parent of a Subtask left by a deleted parent = %+v, %v (err %v), want the deleted parent", got.ID, ok, err)
	}
	if parents, err := f.svc.ParentsOf(t.Context(), []core.Task{first}); err != nil || len(parents) != 0 {
		t.Errorf("parents of a Subtask whose parent is deleted = %v (err %v), want none", parents, err)
	}
}
