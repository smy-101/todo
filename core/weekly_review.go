package core

import (
	"context"
	"fmt"
	"sort"
)

// WeeklyReview is the Weekly Review page's data: Tasks completed this week
// grouped by the day they were completed on, every Overdue unfinished Task
// waiting for a Rollover, the seven days of next week with their planned
// Tasks, the remaining unfinished Tasks that can be dragged into next week,
// and the Goals whose Check-in is due.
type WeeklyReview struct {
	// Completed groups Tasks whose CompletedAt falls in the current week
	// (calculated from the configured week start) by the local calendar day
	// they were completed on, oldest day first. Days without completed Tasks
	// are left out.
	Completed []TaskSection
	// Overdue lists every unfinished Task that is Overdue today, whether or
	// not its Planned Date is in the current week, in Order.
	Overdue []Task
	// NextWeek lists all seven days of the week after the current one, ordered
	// from the configured week start, with the unfinished Tasks planned for
	// each day in Order. Days without Tasks are included so a Task can be
	// dropped onto them.
	NextWeek []TaskSection
	// Plannable lists the remaining unfinished Tasks that are not already in
	// Overdue or NextWeek, in Order, so every unfinished Task has a drag source
	// on the Weekly Review page. Inbox Tasks (no parent, no Planned Date),
	// Today's Tasks and Tasks planned outside next week are included.
	Plannable []Task
	// DueCheckIns lists live, non-archived Goals whose Check-in is due.
	DueCheckIns []Goal
}

// WeeklyReview builds the Weekly Review page: Tasks completed during the week
// that contains today (days follow the configured week start), every Overdue
// unfinished Task, the seven days of next week with the Tasks planned on each
// of them, the remaining unfinished Tasks available to drag into next week,
// and the Goals whose Check-in is due.
func (s *Service) WeeklyReview(ctx context.Context) (WeeklyReview, error) {
	weekStart, err := s.weekStart(ctx)
	if err != nil {
		return WeeklyReview{}, fmt.Errorf("core: weekly review: %w", err)
	}
	now := s.now()
	todayStr := now.Format(dateLayout)
	today, err := parseCalendarDate(todayStr)
	if err != nil {
		return WeeklyReview{}, fmt.Errorf("core: weekly review: %w", err)
	}
	start := weekStartDate(today, weekStart)
	end := start.AddDate(0, 0, 6)
	startStr, endStr := start.Format(dateLayout), end.Format(dateLayout)
	location := now.Location()

	completedTasks, err := s.store.CompletedTasks(ctx)
	if err != nil {
		return WeeklyReview{}, fmt.Errorf("core: weekly review: %w", err)
	}
	completedByDay := make(map[string][]Task, 7)
	for _, task := range completedTasks {
		if task.CompletedAt == nil {
			continue
		}
		day := task.CompletedAt.In(location).Format(dateLayout)
		if day < startStr || day > endStr {
			continue
		}
		completedByDay[day] = append(completedByDay[day], task)
	}
	completed := make([]TaskSection, 0, 7)
	for offset := range 7 {
		date := start.AddDate(0, 0, offset).Format(dateLayout)
		tasks := completedByDay[date]
		if len(tasks) == 0 {
			continue
		}
		sort.SliceStable(tasks, func(i, j int) bool {
			if !tasks[i].CompletedAt.Equal(*tasks[j].CompletedAt) {
				return tasks[i].CompletedAt.Before(*tasks[j].CompletedAt)
			}
			return tasks[i].ID < tasks[j].ID
		})
		completed = append(completed, TaskSection{Start: date, End: date, Tasks: tasks})
	}

	unfinished, err := s.store.UnfinishedTasks(ctx)
	if err != nil {
		return WeeklyReview{}, fmt.Errorf("core: weekly review: %w", err)
	}
	nextStart := start.AddDate(0, 0, 7)
	nextEnd := nextStart.AddDate(0, 0, 6)
	nextStartStr, nextEndStr := nextStart.Format(dateLayout), nextEnd.Format(dateLayout)
	overdue := make([]Task, 0)
	plannable := make([]Task, 0)
	nextByDay := make(map[string][]Task, 7)
	for _, task := range unfinished {
		overdueTask := isTaskOverdue(task, todayStr)
		if overdueTask {
			overdue = append(overdue, task)
		}
		inNextWeek := task.PlannedDate != "" && task.PlannedDate >= nextStartStr && task.PlannedDate <= nextEndStr
		if inNextWeek {
			nextByDay[task.PlannedDate] = append(nextByDay[task.PlannedDate], task)
		}
		if !overdueTask && !inNextWeek {
			plannable = append(plannable, task)
		}
	}
	nextWeek := make([]TaskSection, 0, 7)
	for offset := range 7 {
		date := nextStart.AddDate(0, 0, offset).Format(dateLayout)
		nextWeek = append(nextWeek, TaskSection{Start: date, End: date, Tasks: nextByDay[date]})
	}

	dueCheckIns, err := s.DueCheckIns(ctx)
	if err != nil {
		return WeeklyReview{}, fmt.Errorf("core: weekly review: %w", err)
	}
	return WeeklyReview{
		Completed:   completed,
		Overdue:     overdue,
		NextWeek:    nextWeek,
		Plannable:   plannable,
		DueCheckIns: dueCheckIns,
	}, nil
}

// RolloverAllOverdue rolls every Overdue unfinished Task over to next Monday,
// whatever period its Planned Date falls in. It is the Weekly Review's
// one-click Rollover: each moved Task gets the same next-Monday Planned Date
// as RolloverWeek and one more RolloverCount, and its Deadline stays as it
// is.
func (s *Service) RolloverAllOverdue(ctx context.Context) ([]Task, error) {
	target, err := s.rolloverTarget(RolloverWeek)
	if err != nil {
		return nil, fmt.Errorf("core: rollover all overdue tasks: %w", err)
	}
	today := s.today()
	tasks, err := s.store.UnfinishedTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: rollover all overdue tasks: %w", err)
	}
	now := s.nowUTC()
	var updated []Task
	for _, task := range tasks {
		if !isTaskOverdue(task, today) {
			continue
		}
		task.PlannedDate = target
		task.RolloverCount++
		task.UpdatedAt = now
		task.UpdatedByDeviceID = s.deviceID
		if err := s.store.UpdateTask(ctx, task, OpUpdate); err != nil {
			return nil, fmt.Errorf("core: rollover overdue task %s: %w", task.ID, err)
		}
		updated = append(updated, task)
	}
	return updated, nil
}
