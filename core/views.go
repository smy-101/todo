package core

import (
	"context"
	"fmt"
	"sort"
	"time"
)

// TaskSection is one dated group of a periodic View: a day of This Week, a
// week of This Month, or the pinned Overdue section both start with.
type TaskSection struct {
	// Start and End are the first and last local calendar day the section
	// covers, as YYYY-MM-DD. Both are empty for the Overdue section.
	Start string
	End   string
	// Overdue marks the section that pins overdue Tasks above the dated
	// sections.
	Overdue bool
	// Tasks are the section's Tasks, in Order.
	Tasks []Task
}

// RolloverPeriod names the periodic View a Rollover advances to.
type RolloverPeriod string

const (
	// RolloverWeek moves a Task to the start of next week.
	RolloverWeek RolloverPeriod = "week"
	// RolloverMonth moves a Task to the 1st of next month.
	RolloverMonth RolloverPeriod = "month"
)

// ThisWeek lists unfinished Tasks whose Planned Date falls in the week that
// contains today, segmented by day from the configured week start (Monday by
// default). Overdue Tasks come first in their own section instead of staying
// in their day; days with no Tasks are left out.
func (s *Service) ThisWeek(ctx context.Context) ([]TaskSection, error) {
	return s.thisWeek(ctx, false)
}

// ThisWeekWithCompleted lists This Week's Tasks with completed ones
// included. A completed Task stays in its day's section (it is never
// Overdue), so a list can keep a row in place while hiding or showing
// completed Tasks.
func (s *Service) ThisWeekWithCompleted(ctx context.Context) ([]TaskSection, error) {
	return s.thisWeek(ctx, true)
}

func (s *Service) thisWeek(ctx context.Context, includeCompleted bool) ([]TaskSection, error) {
	weekStart, err := s.weekStart(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: list this week: %w", err)
	}
	todayStr := s.today()
	today, err := parseCalendarDate(todayStr)
	if err != nil {
		return nil, fmt.Errorf("core: list this week: %w", err)
	}
	start := weekStartDate(today, weekStart)
	end := start.AddDate(0, 0, 6)
	startStr, endStr := start.Format(dateLayout), end.Format(dateLayout)

	tasks, err := s.viewSourceTasks(ctx, includeCompleted)
	if err != nil {
		return nil, fmt.Errorf("core: list this week: %w", err)
	}
	var overdue []Task
	byDate := make(map[string][]Task, 7)
	for _, task := range tasks {
		if task.PlannedDate == "" || task.PlannedDate < startStr || task.PlannedDate > endStr {
			continue
		}
		if isTaskOverdue(task, todayStr) {
			overdue = append(overdue, task)
			continue
		}
		byDate[task.PlannedDate] = append(byDate[task.PlannedDate], task)
	}
	sections := make([]TaskSection, 0, 8)
	if len(overdue) > 0 {
		sections = append(sections, TaskSection{Overdue: true, Tasks: overdue})
	}
	for offset := range 7 {
		date := start.AddDate(0, 0, offset).Format(dateLayout)
		if len(byDate[date]) == 0 {
			continue
		}
		sections = append(sections, TaskSection{Start: date, End: date, Tasks: byDate[date]})
	}
	return sections, nil
}

// ThisMonth lists unfinished Tasks whose Planned Date falls in the current
// calendar month, segmented into the weeks (aligned to the configured week
// start) that intersect the month. Overdue Tasks come first in their own
// section instead of staying in their week; weeks with no Tasks are left out.
func (s *Service) ThisMonth(ctx context.Context) ([]TaskSection, error) {
	return s.thisMonth(ctx, false)
}

// ThisMonthWithCompleted lists This Month's Tasks with completed ones
// included; a completed Task stays in its week's section.
func (s *Service) ThisMonthWithCompleted(ctx context.Context) ([]TaskSection, error) {
	return s.thisMonth(ctx, true)
}

func (s *Service) thisMonth(ctx context.Context, includeCompleted bool) ([]TaskSection, error) {
	weekStart, err := s.weekStart(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: list this month: %w", err)
	}
	todayStr := s.today()
	today, err := parseCalendarDate(todayStr)
	if err != nil {
		return nil, fmt.Errorf("core: list this month: %w", err)
	}
	monthStart := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, -1)
	monthStartStr, monthEndStr := monthStart.Format(dateLayout), monthEnd.Format(dateLayout)

	tasks, err := s.viewSourceTasks(ctx, includeCompleted)
	if err != nil {
		return nil, fmt.Errorf("core: list this month: %w", err)
	}
	var overdue []Task
	byDate := make(map[string][]Task)
	for _, task := range tasks {
		if task.PlannedDate == "" || task.PlannedDate < monthStartStr || task.PlannedDate > monthEndStr {
			continue
		}
		if isTaskOverdue(task, todayStr) {
			overdue = append(overdue, task)
			continue
		}
		byDate[task.PlannedDate] = append(byDate[task.PlannedDate], task)
	}
	sections := make([]TaskSection, 0, 6)
	if len(overdue) > 0 {
		sections = append(sections, TaskSection{Overdue: true, Tasks: overdue})
	}
	for cursor := weekStartDate(monthStart, weekStart); !cursor.After(monthEnd); cursor = cursor.AddDate(0, 0, 7) {
		segStart := cursor
		if segStart.Before(monthStart) {
			segStart = monthStart
		}
		segEnd := cursor.AddDate(0, 0, 6)
		if segEnd.After(monthEnd) {
			segEnd = monthEnd
		}
		var segTasks []Task
		for day := segStart; !day.After(segEnd); day = day.AddDate(0, 0, 1) {
			segTasks = append(segTasks, byDate[day.Format(dateLayout)]...)
		}
		if len(segTasks) == 0 {
			continue
		}
		sections = append(sections, TaskSection{
			Start: segStart.Format(dateLayout),
			End:   segEnd.Format(dateLayout),
			Tasks: segTasks,
		})
	}
	return sections, nil
}

// Anytime lists unfinished Tasks that are classified (they have a parent,
// Project or Task) but have no Planned Date. Unparented Tasks still belong
// to Inbox and are left out.
func (s *Service) Anytime(ctx context.Context) ([]Task, error) {
	return s.anytime(ctx, false)
}

// AnytimeWithCompleted lists Anytime's Tasks with completed ones included.
func (s *Service) AnytimeWithCompleted(ctx context.Context) ([]Task, error) {
	return s.anytime(ctx, true)
}

func (s *Service) anytime(ctx context.Context, includeCompleted bool) ([]Task, error) {
	tasks, err := s.viewSourceTasks(ctx, includeCompleted)
	if err != nil {
		return nil, fmt.Errorf("core: list anytime: %w", err)
	}
	out := make([]Task, 0, len(tasks))
	for _, task := range tasks {
		if task.PlannedDate == "" && task.ParentType != "" && task.ParentID != "" {
			out = append(out, task)
		}
	}
	return out, nil
}

// Upcoming lists unfinished Tasks whose Planned Date is later than today,
// grouped by calendar month: everything that is still ahead, including what
// lies beyond This Month (下周三 in January, seen from December) and so in
// no other View. Months come in order, a month's Tasks by Planned Date and
// then in Order, and each section's Start and End are the first and the
// last day of its month; a month with no Tasks is left out.
func (s *Service) Upcoming(ctx context.Context) ([]TaskSection, error) {
	return s.upcoming(ctx, false)
}

// UpcomingWithCompleted lists Upcoming's Tasks with completed ones included,
// so a list can show a completed Task that was planned ahead.
func (s *Service) UpcomingWithCompleted(ctx context.Context) ([]TaskSection, error) {
	return s.upcoming(ctx, true)
}

func (s *Service) upcoming(ctx context.Context, includeCompleted bool) ([]TaskSection, error) {
	todayStr := s.today()
	tasks, err := s.viewSourceTasks(ctx, includeCompleted)
	if err != nil {
		return nil, fmt.Errorf("core: list upcoming: %w", err)
	}
	byMonth := make(map[string][]Task)
	for _, task := range tasks {
		if len(task.PlannedDate) != len(dateLayout) || task.PlannedDate <= todayStr {
			continue
		}
		byMonth[task.PlannedDate[:7]] = append(byMonth[task.PlannedDate[:7]], task)
	}
	months := make([]string, 0, len(byMonth))
	for month := range byMonth {
		months = append(months, month)
	}
	sort.Strings(months)
	sections := make([]TaskSection, 0, len(months))
	for _, month := range months {
		monthTasks := byMonth[month]
		sort.SliceStable(monthTasks, func(i, j int) bool {
			return monthTasks[i].PlannedDate < monthTasks[j].PlannedDate
		})
		start, err := time.Parse(monthLayout, month)
		if err != nil {
			return nil, fmt.Errorf("core: list upcoming: month %q: %w", month, err)
		}
		sections = append(sections, TaskSection{
			Start: start.Format(dateLayout),
			End:   start.AddDate(0, 1, -1).Format(dateLayout),
			Tasks: monthTasks,
		})
	}
	return sections, nil
}

// CompletedByWeek lists completed Tasks grouped by the week they were
// completed in, calculated from the configured week start. Each section's Start
// and End are the first and last day of that week; weeks with no completed
// Tasks are left out. Weeks are ordered most recent first and Tasks within a
// week most recently completed first.
func (s *Service) CompletedByWeek(ctx context.Context) ([]TaskSection, error) {
	weekStart, err := s.weekStart(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: list completed by week: %w", err)
	}
	tasks, err := s.store.CompletedTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: list completed by week: %w", err)
	}
	location := s.now().Location()
	byWeek := make(map[string][]Task)
	weekStarts := make(map[string]time.Time)
	for _, task := range tasks {
		if task.CompletedAt == nil {
			continue
		}
		local := task.CompletedAt.In(location)
		day := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
		start := weekStartDate(day, weekStart)
		key := start.Format(dateLayout)
		byWeek[key] = append(byWeek[key], task)
		weekStarts[key] = start
	}
	keys := make([]string, 0, len(byWeek))
	for key := range byWeek {
		keys = append(keys, key)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(keys)))
	sections := make([]TaskSection, 0, len(keys))
	for _, key := range keys {
		start := weekStarts[key]
		sections = append(sections, TaskSection{
			Start: key,
			End:   start.AddDate(0, 0, 6).Format(dateLayout),
			Tasks: byWeek[key],
		})
	}
	return sections, nil
}

// Rollover moves a Task into the next cycle of a periodic View: next Monday
// for RolloverWeek (independent of the configured week start), or the 1st of
// next month for RolloverMonth. The Task's Planned Date becomes that day and
// its RolloverCount goes up by one.
func (s *Service) Rollover(ctx context.Context, id string, period RolloverPeriod) (Task, error) {
	target, err := s.rolloverTarget(period)
	if err != nil {
		return Task{}, fmt.Errorf("core: rollover task: %w", err)
	}
	return s.changeTask(ctx, id, OpUpdate, func(task *Task, _ time.Time) bool {
		task.PlannedDate = target
		task.RolloverCount++
		return true
	})
}

// RolloverOverdue rolls over every overdue unfinished Task that belongs to
// the periodic View: Planned Date in the current week or month. Each moved
// Task gets the Rollover target date and one more RolloverCount.
func (s *Service) RolloverOverdue(ctx context.Context, period RolloverPeriod) ([]Task, error) {
	target, err := s.rolloverTarget(period)
	if err != nil {
		return nil, fmt.Errorf("core: rollover overdue tasks: %w", err)
	}
	todayStr := s.today()
	today, err := parseCalendarDate(todayStr)
	if err != nil {
		return nil, fmt.Errorf("core: rollover overdue tasks: %w", err)
	}
	startStr, endStr, err := s.periodRange(ctx, period, today)
	if err != nil {
		return nil, fmt.Errorf("core: rollover overdue tasks: %w", err)
	}
	tasks, err := s.store.UnfinishedTasks(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: rollover overdue tasks: %w", err)
	}
	now := s.nowUTC()
	var updated []Task
	for _, task := range tasks {
		if task.PlannedDate == "" || task.PlannedDate < startStr || task.PlannedDate > endStr {
			continue
		}
		if !isTaskOverdue(task, todayStr) {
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

// CustomRange lists unfinished Tasks whose Planned Date falls in the
// inclusive local calendar range Start..End, segmented by day as This Week
// is, with Overdue Tasks first in their own section. It backs the user's
// custom dated Views, so its filtering matches the fixed dated Views.
func (s *Service) CustomRange(ctx context.Context, start, end string) ([]TaskSection, error) {
	return s.customRange(ctx, start, end, false)
}

// CustomRangeWithCompleted lists a custom range's Tasks with completed ones
// included, so the list can show or hide them in place.
func (s *Service) CustomRangeWithCompleted(ctx context.Context, start, end string) ([]TaskSection, error) {
	return s.customRange(ctx, start, end, true)
}

func (s *Service) customRange(ctx context.Context, start, end string, includeCompleted bool) ([]TaskSection, error) {
	startDay, err := parseCalendarDate(start)
	if err != nil {
		return nil, fmt.Errorf("core: list custom range: %w", err)
	}
	endDay, err := parseCalendarDate(end)
	if err != nil {
		return nil, fmt.Errorf("core: list custom range: %w", err)
	}
	if startDay.After(endDay) {
		return nil, fmt.Errorf("core: list custom range: %w: %s after %s", ErrInvalidDate, start, end)
	}
	todayStr := s.today()
	tasks, err := s.viewSourceTasks(ctx, includeCompleted)
	if err != nil {
		return nil, fmt.Errorf("core: list custom range: %w", err)
	}
	var overdue []Task
	byDate := make(map[string][]Task)
	for _, task := range tasks {
		if task.PlannedDate == "" || task.PlannedDate < start || task.PlannedDate > end {
			continue
		}
		if isTaskOverdue(task, todayStr) {
			overdue = append(overdue, task)
			continue
		}
		byDate[task.PlannedDate] = append(byDate[task.PlannedDate], task)
	}
	sections := make([]TaskSection, 0, len(byDate)+1)
	if len(overdue) > 0 {
		sections = append(sections, TaskSection{Overdue: true, Tasks: overdue})
	}
	days := make([]string, 0, len(byDate))
	for day := range byDate {
		days = append(days, day)
	}
	sort.Strings(days)
	for _, day := range days {
		sections = append(sections, TaskSection{Start: day, End: day, Tasks: byDate[day]})
	}
	return sections, nil
}

// viewSourceTasks reads the Tasks a dated View filters: the unfinished ones,
// or every live Task when the View lists completed ones too.
func (s *Service) viewSourceTasks(ctx context.Context, includeCompleted bool) ([]Task, error) {
	if includeCompleted {
		return s.store.AllTasks(ctx)
	}
	return s.store.UnfinishedTasks(ctx)
}

// weekStart reads the configured week start day.
func (s *Service) weekStart(ctx context.Context) (time.Weekday, error) {
	settings, err := s.Settings(ctx)
	if err != nil {
		return time.Monday, err
	}
	return settings.WeekStart.Weekday(), nil
}

// weekStartDate returns the first day of the week that contains day, given
// the weekday weeks start on.
func weekStartDate(day time.Time, start time.Weekday) time.Time {
	offset := (int(day.Weekday()) - int(start) + 7) % 7
	return day.AddDate(0, 0, -offset)
}

// rolloverTarget returns the date Rollover moves Tasks to for period. Week
// Rollover always lands on the next Monday, whatever day weeks start on.
func (s *Service) rolloverTarget(period RolloverPeriod) (string, error) {
	today, err := parseCalendarDate(s.today())
	if err != nil {
		return "", err
	}
	switch period {
	case RolloverWeek:
		return weekStartDate(today, time.Monday).AddDate(0, 0, 7).Format(dateLayout), nil
	case RolloverMonth:
		return time.Date(today.Year(), today.Month()+1, 1, 0, 0, 0, 0, time.UTC).Format(dateLayout), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidRolloverPeriod, period)
	}
}

// periodRange returns the first and last day of the period's current view.
func (s *Service) periodRange(ctx context.Context, period RolloverPeriod, today time.Time) (string, string, error) {
	switch period {
	case RolloverWeek:
		weekStart, err := s.weekStart(ctx)
		if err != nil {
			return "", "", err
		}
		start := weekStartDate(today, weekStart)
		return start.Format(dateLayout), start.AddDate(0, 0, 6).Format(dateLayout), nil
	case RolloverMonth:
		monthStart := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC)
		monthEnd := monthStart.AddDate(0, 1, -1)
		return monthStart.Format(dateLayout), monthEnd.Format(dateLayout), nil
	default:
		return "", "", fmt.Errorf("%w: %q", ErrInvalidRolloverPeriod, period)
	}
}
