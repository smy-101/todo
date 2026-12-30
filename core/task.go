package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"todo/internal/uuid"
)

// Task is a single thing to get done. A Task without a parent and without a
// Planned Date is uncategorised and shows up in Inbox.
type Task struct {
	ID                string
	Title             string
	Notes             string
	ParentType        string
	ParentID          string
	PlannedDate       string
	Deadline          string
	SortOrder         int
	CompletedAt       *time.Time
	RolloverCount     int
	RepeatRule        string
	SeriesID          string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	UpdatedByDeviceID string
	Deleted           bool
	DeletedAt         *time.Time
}

// Equal reports whether two Tasks hold the same field values.
func (t Task) Equal(other Task) bool {
	return t.ID == other.ID &&
		t.Title == other.Title &&
		t.Notes == other.Notes &&
		t.ParentType == other.ParentType &&
		t.ParentID == other.ParentID &&
		t.PlannedDate == other.PlannedDate &&
		t.Deadline == other.Deadline &&
		t.SortOrder == other.SortOrder &&
		t.RolloverCount == other.RolloverCount &&
		t.RepeatRule == other.RepeatRule &&
		t.SeriesID == other.SeriesID &&
		t.CreatedAt.Equal(other.CreatedAt) &&
		t.UpdatedAt.Equal(other.UpdatedAt) &&
		t.UpdatedByDeviceID == other.UpdatedByDeviceID &&
		t.Deleted == other.Deleted &&
		equalTimePtr(t.CompletedAt, other.CompletedAt) &&
		equalTimePtr(t.DeletedAt, other.DeletedAt)
}

func equalTimePtr(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}

// Parent types a Task can have. A Task with no parent has an empty type.
const (
	ParentProject = "project"
	ParentTask    = "task"
	ParentGoal    = "goal"
)

// TaskParent names the container a Task belongs to: a Project, another Task
// as its Subtask, or the zero value for no parent.
type TaskParent struct {
	Type string
	ID   string
}

// NewTask is the input for creating a Task.
type NewTask struct {
	Title      string
	Notes      string
	ParentType string
	ParentID   string
	// PlannedDate, when set, is the Task's Planned Date: a Task created
	// in a dated View (Today, This Week, ...) starts out in that View
	// rather than in the Inbox.
	PlannedDate string
}

// TaskPatch describes the fields of a Task to change. Nil fields stay as they
// are. A date field pointing at the empty string clears that date; RepeatRule
// pointing at the empty string clears the Repeat Rule and its series.
type TaskPatch struct {
	Title       *string
	Notes       *string
	PlannedDate *string
	Deadline    *string
	RepeatRule  *string
}

// CreateTask creates a Task: in the Inbox unless it has a parent or a
// Planned Date, which take it to its Project, Goal, parent Task or dated
// View instead. The title is trimmed, and a title that is empty or only
// whitespace is refused with ErrEmptyTitle.
func (s *Service) CreateTask(ctx context.Context, in NewTask) (Task, error) {
	return s.createTask(ctx, in, in.PlannedDate)
}

// createTask creates a Task in the Inbox with an optional Planned Date, as
// Quick Capture creates a dated Task in one write. The title is trimmed, and
// a title that is empty or only whitespace is refused with ErrEmptyTitle.
func (s *Service) createTask(ctx context.Context, in NewTask, plannedDate string) (Task, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return Task{}, fmt.Errorf("core: create task: %w", ErrEmptyTitle)
	}
	planned, err := normalizeDate(plannedDate)
	if err != nil {
		return Task{}, fmt.Errorf("core: create task: %w", err)
	}
	parent, err := s.resolveParent(ctx, TaskParent{Type: in.ParentType, ID: in.ParentID})
	if err != nil {
		return Task{}, fmt.Errorf("core: create task: %w", err)
	}
	sortOrder, err := s.store.NextTaskSortOrder(ctx, parent.Type, parent.ID)
	if err != nil {
		return Task{}, err
	}
	now := s.nowUTC()
	task := Task{
		ID:                uuid.New(),
		Title:             title,
		Notes:             in.Notes,
		ParentType:        parent.Type,
		ParentID:          parent.ID,
		PlannedDate:       planned,
		SortOrder:         sortOrder,
		CreatedAt:         now,
		UpdatedAt:         now,
		UpdatedByDeviceID: s.deviceID,
	}
	if err := s.store.CreateTask(ctx, task); err != nil {
		return Task{}, fmt.Errorf("core: create task: %w", err)
	}
	return task, nil
}

// changeTask loads a Task, applies change and persists it. If change reports
// no modification, nothing is written: no timestamp bump and no outbox row.
func (s *Service) changeTask(ctx context.Context, id string, op OutboxOp, change func(task *Task, now time.Time) bool) (Task, error) {
	task, err := s.store.GetTask(ctx, id)
	if err != nil {
		return Task{}, fmt.Errorf("core: %s task: %w", op, err)
	}
	now := s.nowUTC()
	if !change(&task, now) {
		return task, nil
	}
	task.UpdatedAt = now
	task.UpdatedByDeviceID = s.deviceID
	if err := s.store.UpdateTask(ctx, task, op); err != nil {
		return Task{}, fmt.Errorf("core: %s task: %w", op, err)
	}
	return task, nil
}

// UpdateTask edits an existing Task's title, notes, Planned Date, Deadline
// and/or Repeat Rule. A title is trimmed, and one that is empty or only
// whitespace is refused with ErrEmptyTitle. Dates are local calendar days
// written as YYYY-MM-DD; a date that is neither empty nor valid is refused
// with ErrInvalidDate. A Repeat Rule is an RRULE string; anything that is
// neither empty nor a supported rule is refused with ErrInvalidRepeatRule.
// Setting a Repeat Rule on a Task without a series starts one; clearing the
// Rule ends it.
func (s *Service) UpdateTask(ctx context.Context, id string, patch TaskPatch) (Task, error) {
	if patch.Title != nil {
		title := strings.TrimSpace(*patch.Title)
		if title == "" {
			return Task{}, fmt.Errorf("core: update task: %w", ErrEmptyTitle)
		}
		patch.Title = &title
	}
	if patch.PlannedDate != nil {
		date, err := normalizeDate(*patch.PlannedDate)
		if err != nil {
			return Task{}, fmt.Errorf("core: update task: %w", err)
		}
		patch.PlannedDate = &date
	}
	if patch.Deadline != nil {
		date, err := normalizeDate(*patch.Deadline)
		if err != nil {
			return Task{}, fmt.Errorf("core: update task: %w", err)
		}
		patch.Deadline = &date
	}
	if patch.RepeatRule != nil {
		rrule, err := normalizeRepeatRule(*patch.RepeatRule)
		if err != nil {
			return Task{}, fmt.Errorf("core: update task: %w", err)
		}
		patch.RepeatRule = &rrule
	}
	return s.changeTask(ctx, id, OpUpdate, func(task *Task, _ time.Time) bool {
		if patch.Title != nil {
			task.Title = *patch.Title
		}
		if patch.Notes != nil {
			task.Notes = *patch.Notes
		}
		if patch.PlannedDate != nil {
			task.PlannedDate = *patch.PlannedDate
		}
		if patch.Deadline != nil {
			task.Deadline = *patch.Deadline
		}
		if patch.RepeatRule != nil {
			task.RepeatRule = *patch.RepeatRule
			if task.RepeatRule == "" {
				task.SeriesID = ""
			} else if task.SeriesID == "" {
				task.SeriesID = uuid.New()
			}
		}
		return true
	})
}

// CompleteTask marks a Task as completed. Completing a Recurring Task also
// creates the next instance of its series right away: a new Task with the
// same Title, Notes, parent, Repeat Rule and series id, whose Planned Date is
// the next date the Rule lands on after this instance's Planned Date (or
// after today when this instance has none). Each instance keeps its own id,
// dates and state, so editing or rescheduling one instance never changes the
// Rule or any other instance. Completing an already completed Task changes
// nothing.
func (s *Service) CompleteTask(ctx context.Context, id string) (Task, error) {
	task, err := s.store.GetTask(ctx, id)
	if err != nil {
		return Task{}, fmt.Errorf("core: %s task: %w", OpComplete, err)
	}
	if task.CompletedAt != nil {
		return task, nil
	}
	now := s.nowUTC()
	var next *Task
	if task.RepeatRule != "" {
		next, err = s.nextInstance(ctx, &task, now)
		if err != nil {
			return Task{}, fmt.Errorf("core: complete task: %w", err)
		}
	}
	task.CompletedAt = &now
	task.UpdatedAt = now
	task.UpdatedByDeviceID = s.deviceID
	if err := s.store.UpdateTask(ctx, task, OpComplete); err != nil {
		return Task{}, fmt.Errorf("core: %s task: %w", OpComplete, err)
	}
	if next != nil {
		if err := s.store.CreateTask(ctx, *next); err != nil {
			return Task{}, fmt.Errorf("core: complete task: create next instance: %w", err)
		}
	}
	return task, nil
}

// ReopenTask clears a Task's completion, putting it back among the unfinished
// Tasks. Reopening an unfinished Task changes nothing. A Recurring Task's
// next instance, created when this one was completed, is left as it is, so
// both instances stay live until one is completed, deleted or rescheduled.
func (s *Service) ReopenTask(ctx context.Context, id string) (Task, error) {
	task, err := s.store.GetTask(ctx, id)
	if err != nil {
		return Task{}, fmt.Errorf("core: %s task: %w", OpReopen, err)
	}
	if task.CompletedAt == nil {
		return task, nil
	}
	now := s.nowUTC()
	task.CompletedAt = nil
	task.UpdatedAt = now
	task.UpdatedByDeviceID = s.deviceID
	if err := s.store.UpdateTask(ctx, task, OpReopen); err != nil {
		return Task{}, fmt.Errorf("core: %s task: %w", OpReopen, err)
	}
	return task, nil
}

// nextInstance builds the instance that follows task when a Recurring Task is
// completed, and stamps task with its series id if it had none yet.
func (s *Service) nextInstance(ctx context.Context, task *Task, now time.Time) (*Task, error) {
	rule, err := ParseRepeatRule(task.RepeatRule)
	if err != nil {
		return nil, err
	}
	base := task.PlannedDate
	if base == "" {
		base = s.today()
	}
	nextDate, err := rule.NextDate(base)
	if err != nil {
		return nil, err
	}
	rrule, err := rule.RRULE()
	if err != nil {
		return nil, err
	}
	if task.SeriesID == "" {
		task.SeriesID = uuid.New()
	}
	sortOrder, err := s.store.NextTaskSortOrder(ctx, task.ParentType, task.ParentID)
	if err != nil {
		return nil, err
	}
	return &Task{
		ID:                uuid.New(),
		Title:             task.Title,
		Notes:             task.Notes,
		ParentType:        task.ParentType,
		ParentID:          task.ParentID,
		PlannedDate:       nextDate,
		SortOrder:         sortOrder,
		RepeatRule:        rrule,
		SeriesID:          task.SeriesID,
		CreatedAt:         now,
		UpdatedAt:         now,
		UpdatedByDeviceID: s.deviceID,
	}, nil
}

// resolveParent validates that parent names an existing, live container, or
// no container at all.
func (s *Service) resolveParent(ctx context.Context, parent TaskParent) (TaskParent, error) {
	if parent.Type == "" && parent.ID == "" {
		return TaskParent{}, nil
	}
	if parent.Type == "" || parent.ID == "" {
		return TaskParent{}, fmt.Errorf("%w: %q has id %q", ErrInvalidParent, parent.Type, parent.ID)
	}
	switch parent.Type {
	case ParentProject:
		project, err := s.store.GetProject(ctx, parent.ID)
		if err != nil {
			return TaskParent{}, fmt.Errorf("%w: project %s: %w", ErrInvalidParent, parent.ID, err)
		}
		if project.Deleted {
			return TaskParent{}, fmt.Errorf("%w: project %s is deleted", ErrInvalidParent, parent.ID)
		}
	case ParentTask:
		task, err := s.store.GetTask(ctx, parent.ID)
		if err != nil {
			return TaskParent{}, fmt.Errorf("%w: task %s: %w", ErrInvalidParent, parent.ID, err)
		}
		if task.Deleted {
			return TaskParent{}, fmt.Errorf("%w: task %s is deleted", ErrInvalidParent, parent.ID)
		}
	case ParentGoal:
		goal, err := s.store.GetGoal(ctx, parent.ID)
		if err != nil {
			return TaskParent{}, fmt.Errorf("%w: goal %s: %w", ErrInvalidParent, parent.ID, err)
		}
		if goal.Deleted {
			return TaskParent{}, fmt.Errorf("%w: goal %s is deleted", ErrInvalidParent, parent.ID)
		}
	default:
		return TaskParent{}, fmt.Errorf("%w: unknown parent type %q", ErrInvalidParent, parent.Type)
	}
	return parent, nil
}

// MoveTask changes a Task's parent, giving it the last place in Order among
// its new siblings. Moving a Task under a Project takes it out of Inbox;
// moving a top-level Task out of a Project returns it there when it has no
// Planned Date. A Task cannot move under itself or one of its descendants.
func (s *Service) MoveTask(ctx context.Context, id string, parent TaskParent) (Task, error) {
	task, err := s.store.GetTask(ctx, id)
	if err != nil {
		return Task{}, fmt.Errorf("core: move task: %w", err)
	}
	target, err := s.resolveParent(ctx, parent)
	if err != nil {
		return Task{}, fmt.Errorf("core: move task: %w", err)
	}
	if task.ParentType == target.Type && task.ParentID == target.ID {
		return task, nil
	}
	if target.Type == ParentTask {
		if err := s.checkNotSelfOrDescendant(ctx, task.ID, target.ID); err != nil {
			return Task{}, fmt.Errorf("core: move task: %w", err)
		}
	}
	sortOrder, err := s.store.NextTaskSortOrder(ctx, target.Type, target.ID)
	if err != nil {
		return Task{}, err
	}
	now := s.nowUTC()
	task.ParentType = target.Type
	task.ParentID = target.ID
	task.SortOrder = sortOrder
	task.UpdatedAt = now
	task.UpdatedByDeviceID = s.deviceID
	if err := s.store.UpdateTask(ctx, task, OpUpdate); err != nil {
		return Task{}, fmt.Errorf("core: move task: %w", err)
	}
	return task, nil
}

// checkNotSelfOrDescendant refuses moving taskID under parentID when parentID
// is taskID itself or one of its descendants.
func (s *Service) checkNotSelfOrDescendant(ctx context.Context, taskID, parentID string) error {
	seen := map[string]bool{}
	for current := parentID; current != ""; {
		if current == taskID {
			return ErrCycle
		}
		if seen[current] {
			return ErrCycle
		}
		seen[current] = true
		task, err := s.store.GetTask(ctx, current)
		if err != nil {
			return fmt.Errorf("%w: task %s: %w", ErrInvalidParent, current, err)
		}
		if task.ParentType != ParentTask || task.ParentID == "" {
			return nil
		}
		current = task.ParentID
	}
	return nil
}

// ReorderTasks writes the Order of the siblings under parent. orderedIDs
// names siblings in their new order; they must all be live children of
// parent and appear once. Any sibling not named keeps its relative order
// after them. Tasks whose Order did not change are left untouched.
func (s *Service) ReorderTasks(ctx context.Context, parent TaskParent, orderedIDs []string) ([]Task, error) {
	resolved, err := s.resolveParent(ctx, parent)
	if err != nil {
		return nil, fmt.Errorf("core: reorder tasks: %w", err)
	}
	siblings, err := s.store.ChildrenTasks(ctx, resolved.Type, resolved.ID, false)
	if err != nil {
		return nil, fmt.Errorf("core: reorder tasks: %w", err)
	}
	byID := make(map[string]Task, len(siblings))
	for _, task := range siblings {
		byID[task.ID] = task
	}
	seen := make(map[string]bool, len(orderedIDs))
	final := make([]Task, 0, len(siblings))
	for _, id := range orderedIDs {
		task, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("core: reorder tasks: task %s is not a sibling: %w", id, ErrInvalidOrder)
		}
		if seen[id] {
			return nil, fmt.Errorf("core: reorder tasks: task %s named twice: %w", id, ErrInvalidOrder)
		}
		seen[id] = true
		final = append(final, task)
	}
	for _, task := range siblings {
		if !seen[task.ID] {
			final = append(final, task)
		}
	}
	now := s.nowUTC()
	for i := range final {
		if final[i].SortOrder == i {
			continue
		}
		final[i].SortOrder = i
		final[i].UpdatedAt = now
		final[i].UpdatedByDeviceID = s.deviceID
		if err := s.store.UpdateTask(ctx, final[i], OpUpdate); err != nil {
			return nil, fmt.Errorf("core: reorder task %s: %w", final[i].ID, err)
		}
	}
	return final, nil
}

// InboxWithCompleted lists the Inbox's Tasks with their Subtasks, completed
// ones included, in Order: the uncategorised, dateless Tasks and, under
// them, every live Task nested below one as a Subtask, so the Inbox list can
// show a Task's Subtasks beneath it and keep a completed row in place while
// the user hides or shows completed rows.
func (s *Service) InboxWithCompleted(ctx context.Context) ([]Task, error) {
	tasks, err := s.store.InboxAllTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: list inbox with completed: %w", err)
	}
	return tasks, nil
}

// Subtasks lists the Tasks that are Subtasks of the Task with the given id,
// live ones in Order, completed ones included.
func (s *Service) Subtasks(ctx context.Context, taskID string) ([]Task, error) {
	if _, err := s.store.GetTask(ctx, taskID); err != nil {
		return nil, fmt.Errorf("core: list subtasks: %w", err)
	}
	tasks, err := s.store.ChildrenTasks(ctx, ParentTask, taskID, false)
	if err != nil {
		return nil, fmt.Errorf("core: list subtasks: %w", err)
	}
	return tasks, nil
}

// ParentTask returns the Task the Task with the given id is a Subtask of,
// and false when it is not a Subtask. A deleted parent is still returned,
// so a Subtask left behind by a deletion can say whose it was.
func (s *Service) ParentTask(ctx context.Context, taskID string) (Task, bool, error) {
	task, err := s.store.GetTask(ctx, taskID)
	if err != nil {
		return Task{}, false, fmt.Errorf("core: parent task: %w", err)
	}
	if task.ParentType != ParentTask || task.ParentID == "" {
		return Task{}, false, nil
	}
	parent, err := s.store.GetTask(ctx, task.ParentID)
	if errors.Is(err, ErrNotFound) {
		return Task{}, false, nil
	}
	if err != nil {
		return Task{}, false, fmt.Errorf("core: parent task: %w", err)
	}
	return parent, true, nil
}

// ParentsOf returns, keyed by a Subtask's id, the Task each of the given
// Tasks is a Subtask of. A Task that is not a Subtask, or whose parent is
// gone, has no entry.
func (s *Service) ParentsOf(ctx context.Context, tasks []Task) (map[string]Task, error) {
	ids := make([]string, 0, len(tasks))
	seen := make(map[string]bool, len(tasks))
	for _, task := range tasks {
		if task.ParentType != ParentTask || task.ParentID == "" || seen[task.ParentID] {
			continue
		}
		seen[task.ParentID] = true
		ids = append(ids, task.ParentID)
	}
	if len(ids) == 0 {
		return map[string]Task{}, nil
	}
	parents, err := s.store.TasksByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("core: parents of tasks: %w", err)
	}
	byID := make(map[string]Task, len(parents))
	for _, parent := range parents {
		byID[parent.ID] = parent
	}
	out := make(map[string]Task, len(tasks))
	for _, task := range tasks {
		if parent, ok := byID[task.ParentID]; ok && task.ParentType == ParentTask {
			out[task.ID] = parent
		}
	}
	return out, nil
}

// Completed lists completed Tasks, most recently completed first.
func (s *Service) Completed(ctx context.Context) ([]Task, error) {
	tasks, err := s.store.CompletedTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: list completed: %w", err)
	}
	return tasks, nil
}

// DeleteTask soft-deletes a Task, moving it to the Trash together with its
// live Attachments, which become invisible with it. Deleting a Task that is
// already in the Trash leaves its original deleted_at untouched.
func (s *Service) DeleteTask(ctx context.Context, id string) (Task, error) {
	task, err := s.store.GetTask(ctx, id)
	if err != nil {
		return Task{}, fmt.Errorf("core: delete task: %w", err)
	}
	if task.Deleted {
		return task, nil
	}
	attachments, err := s.store.TaskAttachments(ctx, id, false)
	if err != nil {
		return Task{}, fmt.Errorf("core: delete task: %w", err)
	}
	now := s.nowUTC()
	task.Deleted = true
	task.DeletedAt = &now
	task.UpdatedAt = now
	task.UpdatedByDeviceID = s.deviceID
	for i := range attachments {
		attachments[i].Deleted = true
		attachments[i].DeletedAt = &now
		attachments[i].UpdatedAt = now
		attachments[i].UpdatedByDeviceID = s.deviceID
	}
	if err := s.store.DeleteTaskCascade(ctx, task, attachments); err != nil {
		return Task{}, fmt.Errorf("core: delete task: %w", err)
	}
	return task, nil
}

// RestoreTask restores a soft-deleted Task out of the Trash, back to wherever
// it was before deletion (Inbox, Completed, a parent, ...), along with the
// Attachments that were deleted with it. Restoring a Task that is not in the
// Trash changes nothing.
func (s *Service) RestoreTask(ctx context.Context, id string) (Task, error) {
	task, err := s.store.GetTask(ctx, id)
	if err != nil {
		return Task{}, fmt.Errorf("core: restore task: %w", err)
	}
	if !task.Deleted {
		return task, nil
	}
	var cascadeAt time.Time
	if task.DeletedAt != nil {
		cascadeAt = *task.DeletedAt
	}
	attachments, err := s.store.TaskAttachments(ctx, id, true)
	if err != nil {
		return Task{}, fmt.Errorf("core: restore task: %w", err)
	}
	now := s.nowUTC()
	restored := make([]Attachment, 0, len(attachments))
	for _, attachment := range attachments {
		if !attachment.Deleted || attachment.DeletedAt == nil || !attachment.DeletedAt.Equal(cascadeAt) {
			continue
		}
		attachment.Deleted = false
		attachment.DeletedAt = nil
		attachment.UpdatedAt = now
		attachment.UpdatedByDeviceID = s.deviceID
		restored = append(restored, attachment)
	}
	task.Deleted = false
	task.DeletedAt = nil
	task.UpdatedAt = now
	task.UpdatedByDeviceID = s.deviceID
	if err := s.store.RestoreTaskCascade(ctx, task, restored); err != nil {
		return Task{}, fmt.Errorf("core: restore task: %w", err)
	}
	return task, nil
}

// trashRetention is how long an entity must stay in the Trash before it may
// be permanently deleted.
const trashRetention = 30 * 24 * time.Hour

// PurgeTask permanently deletes a Task and its Attachment records from the
// Trash. It is refused until the Task has spent at least 30 days in the Trash.
// After the records are gone, every blob whose SHA-256 no longer has any
// Attachment record referencing it is deleted; a blob another record still
// references is kept.
func (s *Service) PurgeTask(ctx context.Context, id string) error {
	task, err := s.store.GetTask(ctx, id)
	if err != nil {
		return fmt.Errorf("core: purge task: %w", err)
	}
	if !task.Deleted || task.DeletedAt == nil {
		return fmt.Errorf("core: purge task %s: %w", id, ErrNotInTrash)
	}
	now := s.nowUTC()
	if now.Before(task.DeletedAt.Add(trashRetention)) {
		return fmt.Errorf("core: purge task %s: %w", id, ErrPurgeTooEarly)
	}
	attachments, err := s.store.TaskAttachments(ctx, id, true)
	if err != nil {
		return fmt.Errorf("core: purge task: %w", err)
	}
	task.UpdatedAt = now
	task.UpdatedByDeviceID = s.deviceID
	if err := s.store.PurgeTask(ctx, task, attachments); err != nil {
		return fmt.Errorf("core: purge task: %w", err)
	}
	if err := s.purgeBlobs(ctx, attachments); err != nil {
		return fmt.Errorf("core: purge task: %w", err)
	}
	return nil
}

// Trash lists soft-deleted Tasks, most recently deleted first.
func (s *Service) Trash(ctx context.Context) ([]Task, error) {
	tasks, err := s.store.TrashTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: list trash: %w", err)
	}
	return tasks, nil
}

// Inbox lists the Inbox's own Tasks: uncategorised, dateless, unfinished
// Tasks in Order, their Subtasks left out (InboxWithCompleted lists them).
func (s *Service) Inbox(ctx context.Context) ([]Task, error) {
	tasks, err := s.store.InboxTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: list inbox: %w", err)
	}
	return tasks, nil
}
