package ui

import (
	"context"
	"log"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// repeatNone is the repeat-kind option for a Task with no Repeat Rule.
const repeatNone = "none"

// repeatNoneDescription is what the details say of a Task with no Repeat
// Rule; the select shows it, so no line of the details repeats it.
const repeatNoneDescription = "不重复"

var repeatKindOptions = []string{
	repeatNone,
	string(core.RepeatDaily),
	string(core.RepeatEveryNDays),
	string(core.RepeatWeekly),
	string(core.RepeatMonthly),
}

// repeatWeekdayLabels are the seven weekday check boxes in Monday-first
// order, matching repeatWeekdays.
var repeatWeekdayLabels = [...]string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"}

func repeatKindName(kind string) string {
	switch kind {
	case string(core.RepeatDaily):
		return "每天"
	case string(core.RepeatEveryNDays):
		return "每隔 N 天"
	case string(core.RepeatWeekly):
		return "每周几"
	case string(core.RepeatMonthly):
		return "每月几号"
	default:
		return repeatNoneDescription
	}
}

func weekdayAt(index int) time.Weekday {
	return time.Weekday((int(time.Monday) + index) % 7)
}

// repeatEditor is the details panel's Repeat Rule section: choosing the kind,
// the controls that kind needs, and the Chinese description of the rule the
// Task stores.
func (a *App) repeatEditor() {
	mui.Row().Style(fieldRowStyle).Children(func() {
		mui.SelectNamed(a.repeatKind, repeatKindOptions, repeatKindName).
			Label("重复规则").
			OnChange(a.onRepeatKindChange).
			Style(s.Grow(1), s.MinWidth(0))
	})
	mui.Show(func() bool { return a.repeatKind.Get() == string(core.RepeatEveryNDays) }, func() {
		mui.TextInput(a.repeatInterval).
			Placeholder("N").
			OnSubmit(a.persistRepeat).
			OnFocusLeave(a.persistRepeat).
			Label("每隔几天").
			Style(s.Width(s.Fill))
	})
	mui.Show(func() bool { return a.repeatKind.Get() == string(core.RepeatMonthly) }, func() {
		mui.TextInput(a.repeatDayOfMonth).
			Placeholder("1–31").
			OnSubmit(a.persistRepeat).
			OnFocusLeave(a.persistRepeat).
			Label("每月第几天").
			Style(s.Width(s.Fill))
	})
	mui.Show(func() bool { return a.repeatKind.Get() == string(core.RepeatWeekly) }, func() {
		mui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Wrap(true), s.Gap(space2)).Children(func() {
			for i, signal := range a.repeatWeekdays {
				mui.Checkbox(signal, repeatWeekdayLabels[i]).OnChange(a.persistRepeat)
			}
		})
	})
}

// repeatDescription is the Chinese description of the Task's Repeat Rule,
// e.g. "每周一、三、五".
func (a *App) repeatDescription(id string) string {
	task, ok := a.taskByID(id)
	if !ok || task.RepeatRule == "" {
		return repeatNoneDescription
	}
	rule, err := core.ParseRepeatRule(task.RepeatRule)
	if err != nil {
		log.Printf("ui: parse repeat rule: %v", err)
		return "规则无效"
	}
	return rule.Description()
}

// loadRepeatFor fills the repeat controls from the selected Task's stored
// rule, so editing starts from what the Task actually repeats by.
func (a *App) loadRepeatFor(id string) {
	rule := core.RepeatRule{}
	if id != "" {
		if task, ok := a.taskByID(id); ok && task.RepeatRule != "" {
			if parsed, err := core.ParseRepeatRule(task.RepeatRule); err == nil {
				rule = parsed
			} else {
				log.Printf("ui: parse repeat rule: %v", err)
			}
		}
	}
	kind := repeatNone
	if rule.Kind != "" {
		kind = string(rule.Kind)
	}
	a.repeatKind.Set(kind)
	interval := ""
	if rule.Kind == core.RepeatEveryNDays {
		interval = strconv.Itoa(rule.Interval)
	}
	a.repeatInterval.Set(interval)
	day := ""
	if rule.Kind == core.RepeatMonthly {
		day = strconv.Itoa(rule.DayOfMonth)
	}
	a.repeatDayOfMonth.Set(day)
	chosen := make(map[time.Weekday]bool, len(rule.Weekdays))
	for _, weekday := range rule.Weekdays {
		chosen[weekday] = true
	}
	for i, signal := range a.repeatWeekdays {
		signal.Set(chosen[weekdayAt(i)])
	}
}

// repeatSpec reads the repeat controls into a RepeatRule. It reports false
// while the chosen kind is still missing a value it needs (no weekday picked,
// no number entered), so nothing invalid reaches core.
func (a *App) repeatSpec() (core.RepeatRule, bool) {
	switch a.repeatKind.Peek() {
	case string(core.RepeatDaily):
		return core.RepeatRule{Kind: core.RepeatDaily}, true
	case string(core.RepeatEveryNDays):
		interval, err := strconv.Atoi(strings.TrimSpace(a.repeatInterval.Peek()))
		if err != nil || interval < 1 {
			return core.RepeatRule{}, false
		}
		return core.RepeatRule{Kind: core.RepeatEveryNDays, Interval: interval}, true
	case string(core.RepeatWeekly):
		var weekdays []time.Weekday
		for i, signal := range a.repeatWeekdays {
			if signal.Peek() {
				weekdays = append(weekdays, weekdayAt(i))
			}
		}
		if len(weekdays) == 0 {
			return core.RepeatRule{}, false
		}
		return core.RepeatRule{Kind: core.RepeatWeekly, Weekdays: weekdays}, true
	case string(core.RepeatMonthly):
		day, err := strconv.Atoi(strings.TrimSpace(a.repeatDayOfMonth.Peek()))
		if err != nil || day < 1 || day > 31 {
			return core.RepeatRule{}, false
		}
		return core.RepeatRule{Kind: core.RepeatMonthly, DayOfMonth: day}, true
	default:
		return core.RepeatRule{}, true
	}
}

// onRepeatKindChange clears the controls the newly chosen kind does not use,
// so values typed for an earlier rule cannot leak into the new one, and then
// stores the chosen kind when it needs nothing more (每天 / 不重复).
func (a *App) onRepeatKindChange() {
	rule := core.RepeatRule{}
	if id := a.selected.Peek(); id != "" {
		if task, ok := a.peekTaskByID(id); ok && task.RepeatRule != "" {
			if parsed, err := core.ParseRepeatRule(task.RepeatRule); err == nil {
				rule = parsed
			}
		}
	}
	kind := a.repeatKind.Peek()
	if kind != string(core.RepeatEveryNDays) || rule.Kind != core.RepeatEveryNDays {
		a.repeatInterval.Set("")
	}
	if kind != string(core.RepeatMonthly) || rule.Kind != core.RepeatMonthly {
		a.repeatDayOfMonth.Set("")
	}
	if kind != string(core.RepeatWeekly) || rule.Kind != core.RepeatWeekly {
		for _, signal := range a.repeatWeekdays {
			signal.Set(false)
		}
	}
	a.persistRepeat()
}

// persistRepeat stores the Repeat Rule the repeat controls describe on the
// selected Task through core, which owns validation and the RRULE format.
func (a *App) persistRepeat() {
	id := a.selected.Peek()
	if id == "" {
		return
	}
	task, ok := a.peekTaskByID(id)
	if !ok {
		return
	}
	rule, valid := a.repeatSpec()
	if !valid {
		return
	}
	rrule, err := rule.RRULE()
	if err != nil {
		log.Printf("ui: format repeat rule: %v", err)
		return
	}
	if rrule == task.RepeatRule {
		return
	}
	updated, err := a.svc.UpdateTask(context.Background(), id, core.TaskPatch{RepeatRule: &rrule})
	if err != nil {
		log.Printf("ui: set repeat rule: %v", err)
		return
	}
	a.replaceTask(updated)
}
