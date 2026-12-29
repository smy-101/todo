package core

import (
	"context"
	"fmt"
	"time"
)

// DeadlineNotifyAt is the local time of day the Deadline notification goes
// out at: 09:00 on the core's clock.
const DeadlineNotifyAt = 9 * time.Hour

// deadlineNotifiedOnSettingKey is the setting row holding the local calendar
// day the Deadline notification last went out on, so it never repeats within
// a day, restarts included. It is the app's own state, not a user setting.
const deadlineNotifiedOnSettingKey = "deadline_notified_on"

// DueDeadlineNotifications returns the Tasks to send the Deadline
// notification for, or nothing. Only a Task's Deadline counts: a Task whose
// Planned Date is today is not notified about, nor is a completed or deleted
// Task.
//
// The morning check comes due once the clock has reached DeadlineNotifyAt
// (09:00), also when the app starts after that time. The first check that
// comes due while the notification setting is on is the day's only one: it
// lists every unfinished Task whose Deadline is today, in Order, and records
// the day, so later checks the same day return nothing whether or not there
// was anything to notify. While the setting is off, or before 09:00, nothing
// is returned and no day is recorded. Showing the notification is the
// caller's job; core only decides which Tasks it is about.
func (s *Service) DueDeadlineNotifications(ctx context.Context) ([]Task, error) {
	settings, err := s.Settings(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: deadline notifications: %w", err)
	}
	if !settings.DeadlineNotify {
		return nil, nil
	}
	now := s.now()
	if time.Duration(now.Hour())*time.Hour+time.Duration(now.Minute())*time.Minute < DeadlineNotifyAt {
		return nil, nil
	}
	today := now.Format(dateLayout)
	notifiedOn, err := s.store.GetSetting(ctx, deadlineNotifiedOnSettingKey)
	if err != nil {
		return nil, fmt.Errorf("core: deadline notifications: %w", err)
	}
	if notifiedOn == today {
		return nil, nil
	}
	tasks, err := s.store.UnfinishedTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: deadline notifications: %w", err)
	}
	due := make([]Task, 0, len(tasks))
	for _, task := range tasks {
		if task.Deadline == today {
			due = append(due, task)
		}
	}
	if err := s.store.SetSetting(ctx, deadlineNotifiedOnSettingKey, today); err != nil {
		return nil, fmt.Errorf("core: deadline notifications: %w", err)
	}
	if len(due) == 0 {
		return nil, nil
	}
	return due, nil
}
