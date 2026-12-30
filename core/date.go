package core

import (
	"context"
	"fmt"
	"time"
)

// dateLayout is the local calendar day form stored in planned_date and
// deadline; monthLayout is a calendar month written as YYYY-MM.
const (
	dateLayout  = "2006-01-02"
	monthLayout = "2006-01"
)

func parseCalendarDate(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, fmt.Errorf("%w: empty date", ErrInvalidDate)
	}
	day, err := time.Parse(dateLayout, s)
	if err != nil || day.Format(dateLayout) != s {
		return time.Time{}, fmt.Errorf("%w: %q", ErrInvalidDate, s)
	}
	return day, nil
}

func normalizeDate(s string) (string, error) {
	if s == "" {
		return "", nil
	}
	if _, err := parseCalendarDate(s); err != nil {
		return "", err
	}
	return s, nil
}

// today returns the local calendar day the clock points at.
func (s *Service) today() string {
	return s.now().Format(dateLayout)
}

// TodayDate returns the local calendar day that counts as today: the clock
// the core was built with, as YYYY-MM-DD.
func (s *Service) TodayDate() string {
	return s.today()
}

// Today lists unfinished Tasks whose Planned Date is no later than today,
// with overdue Tasks first. Within each group Tasks keep their Order. A Task
// is overdue when its Planned Date or its Deadline is before today.
func (s *Service) Today(ctx context.Context) ([]Task, error) {
	return s.todayView(ctx, false)
}

// TodayWithCompleted lists Today's Tasks with completed ones included, so
// that a list can keep a completed row in place while the user hides or
// shows completed rows. Completed Tasks are never Overdue, so they follow
// the overdue and today groups in Order.
func (s *Service) TodayWithCompleted(ctx context.Context) ([]Task, error) {
	return s.todayView(ctx, true)
}

func (s *Service) todayView(ctx context.Context, includeCompleted bool) ([]Task, error) {
	today := s.today()
	var tasks []Task
	var err error
	if includeCompleted {
		tasks, err = s.store.TodayAllTasks(ctx, today)
	} else {
		tasks, err = s.store.TodayTasks(ctx, today)
	}
	if err != nil {
		return nil, fmt.Errorf("core: list today: %w", err)
	}
	overdue := make([]Task, 0, len(tasks))
	rest := make([]Task, 0, len(tasks))
	for _, task := range tasks {
		if isTaskOverdue(task, today) {
			overdue = append(overdue, task)
		} else {
			rest = append(rest, task)
		}
	}
	return append(overdue, rest...), nil
}

// TaskOverdue reports whether an unfinished Task's Planned Date or Deadline
// is before today.
func (s *Service) TaskOverdue(task Task) bool {
	return isTaskOverdue(task, s.today())
}

// TaskPlannedOverdue reports whether an unfinished Task's Planned Date is
// before today.
func (s *Service) TaskPlannedOverdue(task Task) bool {
	return isPlannedOverdue(task, s.today())
}

// TaskDeadlineOverdue reports whether an unfinished Task's Deadline is
// before today.
func (s *Service) TaskDeadlineOverdue(task Task) bool {
	return isDeadlineOverdue(task, s.today())
}

func isTaskOverdue(task Task, today string) bool {
	return isPlannedOverdue(task, today) || isDeadlineOverdue(task, today)
}

func isPlannedOverdue(task Task, today string) bool {
	if task.Deleted || task.CompletedAt != nil {
		return false
	}
	return task.PlannedDate != "" && task.PlannedDate < today
}

func isDeadlineOverdue(task Task, today string) bool {
	if task.Deleted || task.CompletedAt != nil {
		return false
	}
	return task.Deadline != "" && task.Deadline < today
}

// Reschedule shifts a Task's Planned Date by days without touching
// RolloverCount. A Task without a Planned Date is shifted from today.
func (s *Service) Reschedule(ctx context.Context, id string, days int) (Task, error) {
	var invalid error
	task, err := s.changeTask(ctx, id, OpUpdate, func(task *Task, _ time.Time) bool {
		base := s.today()
		if task.PlannedDate != "" {
			base = task.PlannedDate
		}
		day, parseErr := parseCalendarDate(base)
		if parseErr != nil {
			invalid = parseErr
			return false
		}
		next := day.AddDate(0, 0, days).Format(dateLayout)
		if task.PlannedDate == next {
			return false
		}
		task.PlannedDate = next
		return true
	})
	if err != nil {
		return Task{}, err
	}
	if invalid != nil {
		return Task{}, fmt.Errorf("core: reschedule task: %w", invalid)
	}
	return task, nil
}

// RescheduleOverdueToToday moves every overdue unfinished Task to today's
// Planned Date. It is a Reschedule, so RolloverCount is unchanged. Tasks
// already planned for today are left as they are.
func (s *Service) RescheduleOverdueToToday(ctx context.Context) ([]Task, error) {
	today := s.today()
	tasks, err := s.store.UnfinishedTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: reschedule overdue tasks: %w", err)
	}
	now := s.nowUTC()
	var updated []Task
	for _, task := range tasks {
		if !isTaskOverdue(task, today) || task.PlannedDate == today {
			continue
		}
		task.PlannedDate = today
		task.UpdatedAt = now
		task.UpdatedByDeviceID = s.deviceID
		if err := s.store.UpdateTask(ctx, task, OpUpdate); err != nil {
			return nil, fmt.Errorf("core: reschedule overdue task %s: %w", task.ID, err)
		}
		updated = append(updated, task)
	}
	return updated, nil
}
