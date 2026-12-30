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

const calendarDateLayout = "2006-01-02"

type dateKind int

const (
	datePlanned dateKind = iota
	dateDeadline
)

func dateKindLabel(kind dateKind) string {
	if kind == dateDeadline {
		return "截止日"
	}
	return "计划日"
}

func dateValue(task core.Task, kind dateKind) string {
	if kind == dateDeadline {
		return task.Deadline
	}
	return task.PlannedDate
}

func dateFieldLabel(kind dateKind, task core.Task) string {
	return dateKindLabel(kind) + "：" + task.Title
}

// dateFieldText is what the details panel's date button shows: the date,
// or that none is set.
func dateFieldText(kind dateKind, task core.Task) string {
	value := dateValue(task, kind)
	if value == "" {
		value = "未设置"
	}
	return dateKindLabel(kind) + "：" + value
}

// shortDate is a YYYY-MM-DD day as MM-DD; in another year than today's,
// the whole date, as a date too far off to read as the day alone.
func shortDate(value, today string) string {
	day, err := time.Parse(calendarDateLayout, value)
	if err != nil || len(today) < 4 || len(value) < 4 || today[:4] != value[:4] {
		return value
	}
	return fmt.Sprintf("%d-%d", int(day.Month()), day.Day())
}

// dateChipLabel is the short name of a date on a row: 计划 or 截止.
func dateChipLabel(kind dateKind) string {
	if kind == dateDeadline {
		return "截止"
	}
	return "计划"
}

// dateChipText is what a row's date chip shows: the kind and the day,
// 计划 12-29; in another year than today's, the whole date, 计划 2027-01-04.
func dateChipText(kind dateKind, value, today string) string {
	return dateChipLabel(kind) + " " + shortDate(value, today)
}

// dateField is the details panel's date button: the Planned Date or the
// Deadline with its name, in full. A click opens a calendar popover that
// sets or clears that date on its own, leaving the other date untouched.
func (a *App) dateField(taskID string, kind dateKind, label string) mui.Element {
	return a.dateAnchor(taskID, kind, label, s.Of(s.Padding(space1, space2), s.FontSize(fontCaption), s.NoShrink(true)), func(task core.Task) string {
		return dateFieldText(kind, task)
	})
}

// rowDateField is a task row's date: while the Task has the date, a quiet
// chip naming it, in the Danger color once it is past; until then, a
// "+ 计划日" action that shows while show says so (the row hovered or
// chosen), so that a row without dates shows no button saying so and
// keeps its room. Both open the calendar.
func (a *App) rowDateField(task core.Task, kind dateKind, show func() bool) {
	set := func() bool {
		current, ok := a.taskByID(task.ID)
		return ok && dateValue(current, kind) != ""
	}
	label := dateFieldLabel(kind, task)
	mui.Show(set, func() {
		a.dateAnchor(task.ID, kind, label, chipStyle, func(current core.Task) string {
			return dateChipText(kind, dateValue(current, kind), a.svc.TodayDate())
		})
	}, func() {
		mui.Show(show, func() {
			a.dateAnchor(task.ID, kind, label, s.Of(compactButtonStyle, s.FontSize(fontCaption), s.NoShrink(true)),
				func(core.Task) string { return "+ " + dateKindLabel(kind) })
		})
	})
}

// dateAnchor is the button that opens a Task's date popover, named label,
// looking as look has it and showing what text says of the Task; a past
// date shows in the Danger color.
func (a *App) dateAnchor(taskID string, kind dateKind, label string, look s.Attr, text func(core.Task) string) mui.Element {
	open := mui.NewSignal(false)
	anchor := mui.Button("").
		Label(label).
		Style(
			look,
			s.Dynamic(func() s.Attr {
				task, ok := a.taskByID(taskID)
				if ok && a.dateFieldOverdue(task, kind) {
					return s.TextColor(s.Palette.Danger)
				}
				return s.Attr{}
			}),
		).
		OnClick(func() {
			a.selected.Set(taskID)
			open.Set(!open.Peek())
		}).
		Children(func() {
			mui.Text(func() string {
				task, ok := a.taskByID(taskID)
				if !ok {
					return ""
				}
				return text(task)
			}).Style(s.NoWrap(true))
		})
	mui.Popover(anchor, open, func(mui.Element) {
		day := mui.NewSignal(a.pickerDay(taskID, kind))
		mui.Calendar(day).
			Browse().
			OnChoose(func(chosen time.Time) {
				open.Set(false)
				a.setDate(taskID, kind, chosen.Format(calendarDateLayout))
			}).
			Focus()
		mui.Button("清除").OnClick(func() {
			open.Set(false)
			a.setDate(taskID, kind, "")
		})
	})
	return anchor
}

func (a *App) dateFieldOverdue(task core.Task, kind dateKind) bool {
	if kind == dateDeadline {
		return a.svc.TaskDeadlineOverdue(task)
	}
	return a.svc.TaskPlannedOverdue(task)
}

func (a *App) pickerDay(taskID string, kind dateKind) time.Time {
	if task, ok := a.peekTaskByID(taskID); ok {
		if raw := dateValue(task, kind); raw != "" {
			if day, err := time.Parse(calendarDateLayout, raw); err == nil {
				return day
			}
		}
	}
	day, err := time.Parse(calendarDateLayout, a.svc.TodayDate())
	if err != nil {
		return time.Now()
	}
	return day
}

func (a *App) setDate(taskID string, kind dateKind, value string) {
	var patch core.TaskPatch
	if kind == dateDeadline {
		patch.Deadline = &value
	} else {
		patch.PlannedDate = &value
	}
	if _, err := a.svc.UpdateTask(context.Background(), taskID, patch); err != nil {
		log.Printf("ui: set task date: %v", err)
		return
	}
	a.reload()
}

// dayOffset is n days from the YYYY-MM-DD day, in the same layout; the
// day itself when it does not parse.
func dayOffset(day string, n int) string {
	parsed, err := time.Parse(calendarDateLayout, day)
	if err != nil {
		return day
	}
	return parsed.AddDate(0, 0, n).Format(calendarDateLayout)
}

// dateShortcuts fills a row menu's submenu for one of a Task's dates:
// today, tomorrow, a week on, or none.
func (a *App) dateShortcuts(m *mui.Menu, taskID string, kind dateKind) {
	today := a.svc.TodayDate()
	for _, choice := range []struct {
		label string
		days  int
	}{
		{"今天", 0},
		{"明天", 1},
		{"一周后", 7},
	} {
		value := dayOffset(today, choice.days)
		m.Item(choice.label).OnClick(func() { a.setDate(taskID, kind, value) })
	}
	m.Separator()
	m.Item("清除").OnClick(func() { a.setDate(taskID, kind, "") })
}

func (a *App) rescheduleSelected(days int) {
	id := a.selected.Peek()
	if id == "" {
		return
	}
	updated, err := a.svc.Reschedule(context.Background(), id, days)
	if err != nil {
		log.Printf("ui: reschedule task: %v", err)
		return
	}
	a.reload()
	a.toast("计划日改为 " + shortDate(updated.PlannedDate, a.svc.TodayDate()))
}

func (a *App) rescheduleOverdueToToday() {
	moved, err := a.svc.RescheduleOverdueToToday(context.Background())
	if err != nil {
		log.Printf("ui: reschedule overdue tasks: %v", err)
		return
	}
	a.reload()
	a.toast(fmt.Sprintf("已把 %d 个逾期的任务改到今天", len(moved)))
}
