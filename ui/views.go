package ui

import (
	"context"
	"fmt"
	"log"
	"time"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

var weekStartOptions = []string{
	string(core.WeekStartMonday),
	string(core.WeekStartSunday),
	string(core.WeekStartSaturday),
}

var weekdayLabels = [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}

func weekStartName(value string) string {
	weekStart, err := core.ParseWeekStart(value)
	if err != nil {
		return value
	}
	return weekStart.Label()
}

func weekdayLabel(weekday time.Weekday) string {
	return weekdayLabels[weekday]
}

// daySectionLabel names a day section of This Week, e.g. "12月29日 周二".
func daySectionLabel(date string) string {
	day, err := time.Parse(calendarDateLayout, date)
	if err != nil {
		return date
	}
	return fmt.Sprintf("%d月%d日 %s", int(day.Month()), day.Day(), weekdayLabel(day.Weekday()))
}

// weekSectionLabel names a week section of This Month, e.g.
// "12月1日 – 12月6日".
func weekSectionLabel(start, end string) string {
	startDay, startErr := time.Parse(calendarDateLayout, start)
	endDay, endErr := time.Parse(calendarDateLayout, end)
	if startErr != nil || endErr != nil {
		return start + " – " + end
	}
	return fmt.Sprintf("%d月%d日 – %d月%d日",
		int(startDay.Month()), startDay.Day(), int(endDay.Month()), endDay.Day())
}

// monthSectionLabel names a month section of Upcoming: "1月" in the
// current year, "2027年1月" in another, which the day alone could not place.
func monthSectionLabel(start, today string) string {
	month, err := time.Parse(calendarDateLayout, start)
	if err != nil {
		return start
	}
	if len(today) >= 4 && today[:4] == start[:4] {
		return fmt.Sprintf("%d月", int(month.Month()))
	}
	return fmt.Sprintf("%d年%d月", month.Year(), int(month.Month()))
}

func (a *App) sectionHeader(view string, section core.TaskSection) string {
	if section.Overdue {
		return "逾期"
	}
	if view == viewWeek || isCustomView(view) {
		return daySectionLabel(section.Start)
	}
	if view == viewUpcoming {
		return monthSectionLabel(section.Start, a.today())
	}
	return weekSectionLabel(section.Start, section.End)
}

// today is core's today, as the views of this file read it.
func (a *App) today() string {
	return a.svc.TodayDate()
}

func sectionKey(section core.TaskSection) string {
	if section.Overdue {
		return "section:overdue"
	}
	return "section:" + section.Start + ":" + section.End
}

// sectionRows flattens a periodic view's sections into list rows: one header
// row per section followed by its Tasks.
func (a *App) sectionRows(view string, sections []core.TaskSection) []taskRowItem {
	var out []taskRowItem
	for _, section := range sections {
		if len(section.Tasks) == 0 {
			continue
		}
		out = append(out, taskRowItem{
			Key:           sectionKey(section),
			Header:        a.sectionHeader(view, section),
			HeaderOverdue: section.Overdue,
		})
		for _, task := range section.Tasks {
			// A custom dated View pins Overdue Tasks but offers no Rollover:
			// rolling to next Monday would usually move them out of the
			// user's own range, so they are rescheduled with the date
			// shortcuts instead.
			out = append(out, taskRowItem{Task: task, Rollover: section.Overdue && !isCustomView(view)})
		}
	}
	return out
}

// filterSectionsCompleted keeps only unfinished Tasks while showCompleted is
// false, dropping sections left without any Task.
func filterSectionsCompleted(sections []core.TaskSection, showCompleted bool) []core.TaskSection {
	if showCompleted {
		return sections
	}
	out := make([]core.TaskSection, 0, len(sections))
	for _, section := range sections {
		tasks := make([]core.Task, 0, len(section.Tasks))
		for _, task := range section.Tasks {
			if task.CompletedAt == nil {
				tasks = append(tasks, task)
			}
		}
		if len(tasks) == 0 {
			continue
		}
		section.Tasks = tasks
		out = append(out, section)
	}
	return out
}

func sectionsEqual(a, b []core.TaskSection) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Start != b[i].Start ||
			a[i].End != b[i].End ||
			a[i].Overdue != b[i].Overdue ||
			!tasksEqual(a[i].Tasks, b[i].Tasks) {
			return false
		}
	}
	return true
}

func flattenSections(sections []core.TaskSection) []core.Task {
	var tasks []core.Task
	for _, section := range sections {
		tasks = append(tasks, section.Tasks...)
	}
	return tasks
}

// hasOverdue reports whether the periodic view currently has an overdue
// section.
func (a *App) hasOverdue() bool {
	for _, section := range a.sections.Get() {
		if section.Overdue && len(section.Tasks) > 0 {
			return true
		}
	}
	return false
}

// rolloverPeriod is the period the current week or month view rolls over to.
func (a *App) rolloverPeriod() core.RolloverPeriod {
	if a.view.Peek() == viewMonth {
		return core.RolloverMonth
	}
	return core.RolloverWeek
}

// rolloverAllLabel names the one-click Rollover button of the current
// periodic view, e.g. "全部顺延到下周一" or "全部顺延到下月 1 号".
func (a *App) rolloverAllLabel() string {
	if a.view.Get() == viewMonth {
		return "全部顺延到下月 1 号"
	}
	return "全部顺延到下周一"
}

func (a *App) rolloverTask(id string) {
	if _, err := a.svc.Rollover(context.Background(), id, a.rolloverPeriod()); err != nil {
		log.Printf("ui: rollover task: %v", err)
		return
	}
	a.reload()
	a.toast("已顺延到" + a.rolloverTargetName())
}

// rolloverOverdue rolls every Overdue Task of the view over (the page
// header's menu and the Weekly Review's button), and says how many did.
func (a *App) rolloverOverdue() {
	ctx := context.Background()
	if a.view.Peek() == viewReview {
		moved, err := a.svc.RolloverAllOverdue(ctx)
		if err != nil {
			log.Printf("ui: rollover all overdue tasks: %v", err)
			return
		}
		a.reload()
		a.toast(fmt.Sprintf("已顺延 %d 个任务到%s", len(moved), a.rolloverTargetName()))
		return
	}
	moved, err := a.svc.RolloverOverdue(ctx, a.rolloverPeriod())
	if err != nil {
		log.Printf("ui: rollover overdue tasks: %v", err)
		return
	}
	a.reload()
	a.toast(fmt.Sprintf("已顺延 %d 个任务到%s", len(moved), a.rolloverTargetName()))
}

// weekStartSelect is the week-start setting control in the settings
// window; a change takes effect at once.
func (a *App) weekStartSelect() mui.Element {
	return mui.SelectNamed(a.weekStart, weekStartOptions, weekStartName).
		Label("周起始日").
		OnChange(a.onWeekStartChange).
		Style(s.MinWidth(0))
}

func (a *App) onWeekStartChange() {
	weekStart, err := core.ParseWeekStart(a.weekStart.Peek())
	if err != nil {
		log.Printf("ui: parse week start: %v", err)
		return
	}
	if _, err := a.svc.SetWeekStart(context.Background(), weekStart); err != nil {
		log.Printf("ui: set week start: %v", err)
		return
	}
	a.reload()
}
