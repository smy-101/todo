package core

import (
	"context"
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

// NewTask is the input for creating a Task.
type NewTask struct {
	Title string
	Notes string
}

// TaskPatch describes the fields of a Task to change. Nil fields stay as they
// are. A date field pointing at the empty string clears that date.
type TaskPatch struct {
	Title       *string
	Notes       *string
	PlannedDate *string
	Deadline    *string
}

// CreateTask creates an uncategorised, dateless Task in the Inbox. The title
// is trimmed, and a title that is empty or only whitespace is refused with
// ErrEmptyTitle.
func (s *Service) CreateTask(ctx context.Context, in NewTask) (Task, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return Task{}, fmt.Errorf("core: create task: %w", ErrEmptyTitle)
	}
	sortOrder, err := s.store.NextTaskSortOrder(ctx)
	if err != nil {
		return Task{}, err
	}
	now := s.nowUTC()
	task := Task{
		ID:                uuid.New(),
		Title:             title,
		Notes:             in.Notes,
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

// UpdateTask edits an existing Task's title, notes, Planned Date and/or
// Deadline. A title is trimmed, and one that is empty or only whitespace is
// refused with ErrEmptyTitle. Dates are local calendar days written as
// YYYY-MM-DD; a date that is neither empty nor valid is refused with
// ErrInvalidDate.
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
		return true
	})
}

// CompleteTask marks a Task as completed.
func (s *Service) CompleteTask(ctx context.Context, id string) (Task, error) {
	return s.changeTask(ctx, id, OpComplete, func(task *Task, now time.Time) bool {
		task.CompletedAt = &now
		return true
	})
}

// InboxWithCompleted lists uncategorised, dateless Tasks in Order, completed
// ones included, so the Inbox list can keep a completed row in place while
// the user hides or shows completed rows.
func (s *Service) InboxWithCompleted(ctx context.Context) ([]Task, error) {
	tasks, err := s.store.InboxAllTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: list inbox with completed: %w", err)
	}
	return tasks, nil
}

// Completed lists completed Tasks, most recently completed first.
func (s *Service) Completed(ctx context.Context) ([]Task, error) {
	tasks, err := s.store.CompletedTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: list completed: %w", err)
	}
	return tasks, nil
}

// DeleteTask soft-deletes a Task, moving it to the Trash. Deleting a Task that
// is already in the Trash leaves its original deleted_at untouched.
func (s *Service) DeleteTask(ctx context.Context, id string) (Task, error) {
	return s.changeTask(ctx, id, OpDelete, func(task *Task, now time.Time) bool {
		if task.Deleted {
			return false
		}
		task.Deleted = true
		task.DeletedAt = &now
		return true
	})
}

// RestoreTask restores a soft-deleted Task out of the Trash, back to wherever
// it was before deletion (Inbox, Completed, a parent, ...). Restoring a Task
// that is not in the Trash changes nothing.
func (s *Service) RestoreTask(ctx context.Context, id string) (Task, error) {
	return s.changeTask(ctx, id, OpRestore, func(task *Task, _ time.Time) bool {
		if !task.Deleted {
			return false
		}
		task.Deleted = false
		task.DeletedAt = nil
		return true
	})
}

// trashRetention is how long an entity must stay in the Trash before it may
// be permanently deleted.
const trashRetention = 30 * 24 * time.Hour

// PurgeTask permanently deletes a Task from the Trash. It is refused until
// the Task has spent at least 30 days in the Trash.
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
	task.UpdatedAt = now
	task.UpdatedByDeviceID = s.deviceID
	if err := s.store.PurgeTask(ctx, task); err != nil {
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

// Inbox lists uncategorised, unfinished Tasks in Order.
func (s *Service) Inbox(ctx context.Context) ([]Task, error) {
	tasks, err := s.store.InboxTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: list inbox: %w", err)
	}
	return tasks, nil
}
