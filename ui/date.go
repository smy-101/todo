package ui

import (
	"context"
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

func dateFieldText(kind dateKind, task core.Task) string {
	value := dateValue(task, kind)
	if value == "" {
		value = "未设置"
	}
	return dateKindLabel(kind) + "：" + value
}

// dateField is a date position showing a Task's Planned Date or Deadline. A
// click opens a calendar popover that sets or clears that date on its own,
// leaving the other date untouched.
func (a *App) dateField(taskID string, kind dateKind, label string) mui.Element {
	open := mui.NewSignal(false)
	anchor := mui.Button("").
		Label(label).
		Style(
			s.Padding(4, 8),
			s.FontSize(12),
			s.NoShrink(true),
			s.Dynamic(func() s.Attr {
				task, ok := a.taskByID(taskID)
				if ok && a.dateFieldOverdue(task, kind) {
					return s.TextColor(s.Palette.Danger)
				}
				return s.TextColor(s.Palette.Text)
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
					return dateKindLabel(kind) + "：未设置"
				}
				return dateFieldText(kind, task)
			})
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

func (a *App) rescheduleSelected(days int) {
	id := a.selected.Peek()
	if id == "" {
		return
	}
	if _, err := a.svc.Reschedule(context.Background(), id, days); err != nil {
		log.Printf("ui: reschedule task: %v", err)
		return
	}
	a.reload()
}

func (a *App) rescheduleOverdueToToday() {
	if _, err := a.svc.RescheduleOverdueToToday(context.Background()); err != nil {
		log.Printf("ui: reschedule overdue tasks: %v", err)
		return
	}
	a.reload()
}
