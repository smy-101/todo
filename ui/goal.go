package ui

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

const goalViewPrefix = "goal:"

func goalViewID(id string) string {
	return goalViewPrefix + id
}

func goalIDFromView(view string) (string, bool) {
	id, ok := strings.CutPrefix(view, goalViewPrefix)
	return id, ok && id != ""
}

func goalsEqual(a, b []core.Goal) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}

func goalLogsEqual(a, b []core.GoalLog) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}

var goalCadenceOptions = []string{
	string(core.CheckinMonthly),
	string(core.CheckinQuarterly),
}

func goalCadenceName(value string) string {
	return core.CheckinCadence(value).Label()
}

func (a *App) goalByID(id string) (core.Goal, bool) {
	for _, goal := range a.goals.Get() {
		if goal.ID == id {
			return goal, true
		}
	}
	for _, goal := range a.archivedGoals.Get() {
		if goal.ID == id {
			return goal, true
		}
	}
	return core.Goal{}, false
}

func (a *App) peekGoalByID(id string) (core.Goal, bool) {
	for _, goal := range a.goals.Peek() {
		if goal.ID == id {
			return goal, true
		}
	}
	for _, goal := range a.archivedGoals.Peek() {
		if goal.ID == id {
			return goal, true
		}
	}
	return core.Goal{}, false
}

func (a *App) reloadGoals() {
	ctx := context.Background()
	goals, err := a.svc.Goals(ctx)
	if err != nil {
		log.Printf("ui: load goals: %v", err)
		return
	}
	archived, err := a.svc.ArchivedGoals(ctx)
	if err != nil {
		log.Printf("ui: load archived goals: %v", err)
		return
	}
	a.goals.Set(goals)
	a.archivedGoals.Set(archived)
}

func (a *App) goalSection() {
	active := mui.NewMemoFunc(func() []core.Goal { return a.goals.Get() }, goalsEqual)
	mui.For(active, func(goal core.Goal) string { return goal.ID }, a.goalItem)
	archived := mui.NewMemoFunc(func() []core.Goal { return a.archivedGoals.Get() }, goalsEqual)
	mui.Show(func() bool { return len(archived.Get()) > 0 }, func() {
		mui.SidebarSection("已归档目标", a.archivedGoalsOpen, func() {
			mui.For(archived, func(goal core.Goal) string { return goal.ID }, a.goalItem)
		})
	})
}

func (a *App) goalItem(goal core.Goal) {
	item := mui.SidebarItem(goalViewID(goal.ID), nil, goal.Title)
	item.ContextMenu(func(m *mui.Menu) {
		m.Item("编辑").OnClick(func() { a.startEditingGoal(goal.ID) })
		if goal.ArchivedAt == nil {
			m.Item("归档").OnClick(func() { a.archiveGoal(goal.ID) })
		} else {
			m.Item("取消归档").OnClick(func() { a.unarchiveGoal(goal.ID) })
		}
		m.Separator()
		m.Item("删除目标").Danger().OnClick(func() { a.deleteGoal(goal.ID) })
	})
	item.OnDrop(func(v any, _ mui.Point) {
		taskID := a.lastDraggedTask
		if drag, ok := v.(taskDrag); ok {
			taskID = drag.ID
		}
		if taskID != "" {
			a.assignTaskToGoal(taskID, goal.ID)
		}
	})
	a.quietChosen(item, goalViewID(goal.ID))
	switch {
	// The markers take the item's own text color, a little faded, so that
	// they read on the accent of the chosen item too; 已过期 is a Danger
	// chip, which carries its own fill.
	case goal.ArchivedAt != nil:
		item.Children(func() {
			mui.Text("已归档").Style(s.FontSize(fontMicro), s.NoShrink(true), s.Opacity(0.65))
		})
	case a.svc.GoalExpired(goal):
		item.Children(func() {
			mui.Box().Style(dangerChipStyle, s.Padding(0, space1+2), s.FontSize(fontMicro)).
				Children(func() { mui.Text("已过期") })
		})
	case a.svc.GoalCheckInDue(goal):
		item.Children(func() {
			mui.Text("待 Check-in").Style(s.FontSize(fontMicro), s.NoShrink(true), s.Opacity(0.65))
		})
	}
}

// goalFormDialog creates or edits a Goal: title, target month, optional
// target value and unit, and Check-in cadence.
func (a *App) goalFormDialog() {
	mui.Dialog(a.goalFormOpen, func(panel mui.Element) {
		mui.Column().Style(s.Width(s.Fill), s.Gap(space3)).Children(func() {
			mui.Text(func() string {
				if a.goalFormID.Get() == "" {
					return "新建目标"
				}
				return "编辑目标"
			}).Style(s.FontSize(fontSubtitle), s.FontWeight(s.Bold))
			mui.TextInput(a.goalFormTitle).
				Placeholder("目标标题").
				AutoFocus().
				Label("目标标题").
				Style(s.Width(s.Fill))
			// The month is typed, with an example as its placeholder, a dash
			// put in as the year is typed, and its format checked as it is.
			mui.TextInput(a.goalFormMonth).
				Placeholder("如 2027-01").
				Label("目标年月").
				OnChange(a.formatGoalMonth).
				Error(func() string { return goalMonthError(a.goalFormMonth.Get()) }).
				Style(s.Width(s.Fill))
			mui.Show(func() bool { return goalMonthError(a.goalFormMonth.Get()) != "" }, func() {
				mui.Text("目标年月格式应为 YYYY-MM，如 2027-01").
					Style(s.FontSize(fontCaption), s.TextColor(s.Palette.Danger))
			})
			mui.Row().Style(s.Direction(s.Horizontal), s.Gap(space2)).Children(func() {
				mui.TextInput(a.goalFormValue).
					Placeholder("可选，如 500").
					Label("目标值").
					Style(s.Grow(1), s.MinWidth(0))
				mui.TextInput(a.goalFormUnit).
					Placeholder("可选，如 km").
					Label("单位").
					Style(s.Width(120))
			})
			mui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space2)).Children(func() {
				mui.Text("Check-in 节奏").Style(mutedStyle)
				mui.SelectNamed(a.goalFormCadence, goalCadenceOptions, goalCadenceName).
					Label("Check-in 节奏").
					Style(s.Grow(1), s.MinWidth(0))
			})
			mui.Show(func() bool { return a.goalFormError.Get() != "" }, func() {
				mui.Text(func() string { return a.goalFormError.Get() }).
					Style(s.FontSize(fontCaption), s.TextColor(s.Palette.Danger))
			})
			mui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(space2)).Children(func() {
				mui.Button("取消").OnClick(func() { a.goalFormOpen.Set(false) })
				mui.PrimaryButton("保存").OnClick(a.submitGoalForm)
			})
		})
	})
}

func (a *App) startCreatingGoal() {
	a.goalFormID.Set("")
	a.goalFormTitle.Set("")
	a.goalFormMonth.Set(currentMonth(a.svc.TodayDate()))
	a.goalFormValue.Set("")
	a.goalFormUnit.Set("")
	a.goalFormCadence.Set(string(core.CheckinMonthly))
	a.goalFormError.Set("")
	a.goalFormOpen.Set(true)
}

func currentMonth(today string) string {
	if len(today) >= 7 {
		return today[:7]
	}
	return today
}

// goalMonthError says what is wrong with a typed target month, "" while
// it is empty or still being typed (under seven characters: a hint shows
// the form instead) and for a YYYY-MM month.
func goalMonthError(month string) string {
	month = strings.TrimSpace(month)
	if len(month) < 7 {
		return ""
	}
	if len(month) != 7 || month[4] != '-' || !isDigits(month[:4]) || !isDigits(month[5:]) {
		return "目标年月格式应为 YYYY-MM"
	}
	mon, _ := strconv.Atoi(month[5:])
	if month[:4] == "0000" || mon < 1 || mon > 12 {
		return "目标年月格式应为 YYYY-MM"
	}
	return ""
}

func isDigits(text string) bool {
	for _, r := range text {
		if r < '0' || r > '9' {
			return false
		}
	}
	return text != ""
}

// formatGoalMonth runs as the user types the target month: it puts the
// dash in after the year when it is left out, so 20271 becomes 2027-1, and
// clears what an earlier save said about the month, which the new text
// answers.
func (a *App) formatGoalMonth() {
	a.goalFormError.Set("")
	typed := a.goalFormMonth.Peek()
	digits := strings.ReplaceAll(typed, "-", "")
	if len(digits) < 5 {
		return
	}
	formatted := digits[:4] + "-" + digits[4:]
	if formatted != typed {
		a.goalFormMonth.Set(formatted)
	}
}

func (a *App) startEditingGoal(id string) {
	goal, ok := a.peekGoalByID(id)
	if !ok {
		return
	}
	a.goalFormID.Set(goal.ID)
	a.goalFormTitle.Set(goal.Title)
	a.goalFormMonth.Set(goal.TargetMonth)
	if goal.TargetValue != nil {
		a.goalFormValue.Set(formatGoalNumber(*goal.TargetValue))
	} else {
		a.goalFormValue.Set("")
	}
	a.goalFormUnit.Set(goal.Unit)
	a.goalFormCadence.Set(string(goal.CheckinCadence))
	a.goalFormError.Set("")
	a.goalFormOpen.Set(true)
}

func (a *App) submitGoalForm() {
	ctx := context.Background()
	title := a.goalFormTitle.Peek()
	month := a.goalFormMonth.Peek()
	// A wrong month is already said under its field as it was typed; the
	// form says nothing more, and saves nothing.
	if goalMonthError(month) != "" {
		a.goalFormError.Set("")
		return
	}
	unit := a.goalFormUnit.Peek()
	cadence := core.CheckinCadence(a.goalFormCadence.Peek())
	valueText := strings.TrimSpace(a.goalFormValue.Peek())
	var target *float64
	if valueText != "" {
		value, err := strconv.ParseFloat(valueText, 64)
		if err != nil {
			a.goalFormError.Set("目标值必须是数字")
			return
		}
		target = &value
	}
	if id := a.goalFormID.Peek(); id == "" {
		goal, err := a.svc.CreateGoal(ctx, core.NewGoal{
			Title:          title,
			TargetMonth:    month,
			TargetValue:    target,
			Unit:           unit,
			CheckinCadence: cadence,
		})
		if err != nil {
			a.goalFormError.Set(goalFormErrorText(err))
			return
		}
		a.goalFormOpen.Set(false)
		a.reloadGoals()
		a.view.Set(goalViewID(goal.ID))
		return
	}
	patch := core.GoalPatch{
		Title:          &title,
		TargetMonth:    &month,
		Unit:           &unit,
		CheckinCadence: &cadence,
	}
	if target != nil {
		patch.TargetValue = target
	} else {
		patch.ClearTargetValue = true
	}
	id := a.goalFormID.Peek()
	if _, err := a.svc.UpdateGoal(ctx, id, patch); err != nil {
		a.goalFormError.Set(goalFormErrorText(err))
		return
	}
	a.goalFormOpen.Set(false)
	a.reloadGoals()
	if goalID, ok := goalIDFromView(a.view.Peek()); ok && goalID == id {
		a.loadGoalDetail(id)
	}
}

func goalFormErrorText(err error) string {
	switch {
	case errors.Is(err, core.ErrEmptyTitle):
		return "标题不能为空"
	case errors.Is(err, core.ErrInvalidTargetMonth):
		return "目标年月格式应为 YYYY-MM，如 2027-01"
	case errors.Is(err, core.ErrInvalidTargetValue):
		return "目标值必须是非零数字"
	case errors.Is(err, core.ErrInvalidCheckinCadence):
		return "Check-in 节奏无效"
	default:
		return "保存失败：" + err.Error()
	}
}

func (a *App) archiveGoal(id string) {
	if _, err := a.svc.ArchiveGoal(context.Background(), id); err != nil {
		log.Printf("ui: archive goal: %v", err)
		return
	}
	if a.view.Peek() == goalViewID(id) {
		a.selected.Set("")
		a.view.Set(viewInbox)
	}
	a.reloadGoals()
}

func (a *App) unarchiveGoal(id string) {
	if _, err := a.svc.UnarchiveGoal(context.Background(), id); err != nil {
		log.Printf("ui: unarchive goal: %v", err)
		return
	}
	a.reloadGoals()
}

func (a *App) deleteGoal(id string) {
	if _, err := a.svc.DeleteGoal(context.Background(), id); err != nil {
		log.Printf("ui: delete goal: %v", err)
		return
	}
	if a.view.Peek() == goalViewID(id) {
		a.selected.Set("")
		a.view.Set(viewInbox)
	} else {
		a.reload()
	}
	a.reloadGoals()
}

func (a *App) assignTaskToGoal(taskID, goalID string) {
	if _, err := a.svc.MoveTask(context.Background(), taskID, core.TaskParent{
		Type: core.ParentGoal,
		ID:   goalID,
	}); err != nil {
		log.Printf("ui: assign task to goal: %v", err)
		return
	}
	a.reload()
	a.reloadGoals()
}

// loadGoalDetail reads the Goal's computed progress, logs and assigned
// Projects for the Goal view and builds them into signals for rendering.
func (a *App) loadGoalDetail(goalID string) {
	a.goalLogError.Set("")
	ctx := context.Background()
	progress, err := a.svc.GoalProgress(ctx, goalID)
	if err != nil {
		log.Printf("ui: load goal progress: %v", err)
		a.goalProgress.Set(core.GoalProgress{GoalID: goalID})
	} else {
		a.goalProgress.Set(progress)
	}
	logs, err := a.svc.GoalLogs(ctx, goalID)
	if err != nil {
		log.Printf("ui: load goal logs: %v", err)
		a.goalLogs.Set(nil)
	} else {
		a.goalLogs.Set(logs)
	}
	projects, err := a.svc.GoalProjects(ctx, goalID)
	if err != nil {
		log.Printf("ui: load goal projects: %v", err)
		a.goalProjects.Set(nil)
	} else {
		a.goalProjects.Set(projects)
	}
}

func (a *App) goalDetail(goalID string) {
	related := mui.NewMemoFunc(func() []core.Project { return a.goalProjects.Get() }, projectsEqual)
	logs := mui.NewMemoFunc(func() []core.GoalLog { return a.goalLogs.Get() }, goalLogsEqual)
	mui.Column().
		Style(s.Width(s.Fill), cardStyle).
		Children(func() {
			mui.Row().
				Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space2), s.Wrap(true)).
				Children(func() {
					mui.Text(func() string {
						goal, ok := a.goalByID(goalID)
						if !ok {
							return ""
						}
						return fmt.Sprintf("目标年月：%s · Check-in：%s", goal.TargetMonth, goal.CheckinCadence.Label())
					}).Style(mutedStyle)
					mui.Show(func() bool {
						goal, ok := a.goalByID(goalID)
						return ok && a.svc.GoalExpired(goal)
					}, func() {
						mui.Text("已过期").Style(
							s.FontSize(fontCaption), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Danger),
						)
					})
					mui.Show(func() bool {
						goal, ok := a.goalByID(goalID)
						return ok && a.svc.GoalCheckInDue(goal)
					}, func() {
						mui.Text("待 Check-in").Style(
							s.FontSize(fontCaption), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted),
						)
					})
					mui.Show(func() bool {
						goal, ok := a.goalByID(goalID)
						return ok && goal.ArchivedAt != nil
					}, func() {
						mui.Text("已归档").Style(s.FontSize(fontCaption), s.TextColor(s.Palette.TextMuted))
					})
					mui.Spacer()
					mui.Button("编辑目标").
						Label("编辑目标：" + a.goalTitle(goalID)).
						OnClick(func() { a.startEditingGoal(goalID) }).
						Style(quietButtonStyle)
					mui.Show(func() bool {
						goal, ok := a.goalByID(goalID)
						return ok && goal.ArchivedAt == nil
					}, func() {
						mui.Button("归档目标").
							Label("归档目标：" + a.goalTitle(goalID)).
							OnClick(func() { a.archiveGoal(goalID) }).
							Style(quietButtonStyle)
					})
					mui.Show(func() bool {
						goal, ok := a.goalByID(goalID)
						return ok && goal.ArchivedAt != nil
					}, func() {
						mui.Button("取消归档目标").
							Label("取消归档目标：" + a.goalTitle(goalID)).
							OnClick(func() { a.unarchiveGoal(goalID) }).
							Style(quietButtonStyle)
					})
				})

			mui.Show(func() bool {
				goal, ok := a.goalByID(goalID)
				return ok && goal.TargetValue != nil
			}, func() {
				mui.Text(func() string { return a.goalProgressText(goalID) }).
					Style(s.FontSize(fontSmall), s.FontWeight(s.Semibold))
				mui.ProgressBar(func() float64 {
					return clampProgress(a.goalProgress.Get().Fraction)
				}).
					Label("目标进度").
					Style(s.Width(s.Fill), s.Height(8))
			})
			mui.Show(func() bool {
				goal, ok := a.goalByID(goalID)
				return ok && goal.TargetValue == nil
			}, func() {
				mui.Text(func() string {
					progress := a.goalProgress.Get()
					goal, _ := a.goalByID(goalID)
					return fmt.Sprintf("累计：%s%s（%d 笔记录，未设目标值）",
						formatGoalNumber(progress.Sum), goalUnitSuffix(goal.Unit), progress.LogCount)
				}).Style(s.FontSize(fontSmall), s.FontWeight(s.Semibold))
			})

			mui.Text(func() string { return a.goalChildProgressText() }).Style(mutedStyle)
			mui.Show(func() bool {
				progress := a.goalProgress.Get()
				return progress.TotalChildren > 0
			}, func() {
				mui.ProgressBar(func() float64 {
					return clampProgress(a.goalProgress.Get().ChildFraction)
				}).
					Label("子项进度").
					Style(s.Width(s.Fill), s.Height(6))
			})

			mui.Show(func() bool { return len(related.Get()) > 0 }, func() {
				mui.Row().
					Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space2), s.Wrap(true)).
					Children(func() {
						mui.Text("所属项目").Style(mutedStyle)
						mui.For(related, func(project core.Project) string { return project.ID }, func(project core.Project) {
							label := project.Title
							if project.CompletedAt != nil {
								label += "（已完成）"
							}
							mui.Button(label).
								Label("打开项目：" + project.Title).
								OnClick(func() { a.view.Set(projectViewID(project.ID)) }).
								Style(chipStyle)
						})
					})
			})

			mui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space2)).Children(func() {
				mui.Text("记一笔").Style(mutedStyle)
				mui.TextInput(a.goalLogDraft).
					Placeholder("记一笔，如 +5 或 跑了 5 km").
					OnSubmit(func() { a.commitGoalLog(goalID) }).
					Label("记一笔").
					Style(s.Grow(1), s.MinWidth(0))
				mui.Button("记录").
					Label("记录目标进度").
					OnClick(func() { a.commitGoalLog(goalID) })
			})
			mui.Show(func() bool { return a.goalLogError.Get() != "" }, func() {
				mui.Text(func() string { return a.goalLogError.Get() }).
					Style(s.FontSize(fontCaption), s.TextColor(s.Palette.Danger))
			})

			mui.Text("记录历史").Style(groupTitleStyle, s.Padding(space2, 0, 0, 0))
			mui.Show(func() bool { return len(logs.Get()) == 0 }, func() {
				mui.Text("暂无记录").Style(mutedStyle)
			})
			mui.For(logs, func(log core.GoalLog) string { return log.ID }, func(log core.GoalLog) {
				a.goalLogRow(goalID, log)
			})
		})
}

func (a *App) goalTitle(goalID string) string {
	if goal, ok := a.peekGoalByID(goalID); ok {
		return goal.Title
	}
	return "目标"
}

func (a *App) peekGoalUnit(goalID string) string {
	if goal, ok := a.peekGoalByID(goalID); ok {
		return goal.Unit
	}
	return ""
}

func goalUnitSuffix(unit string) string {
	if unit == "" {
		return ""
	}
	return " " + unit
}

func clampProgress(value float64) float64 {
	if math.IsNaN(value) {
		return 0
	}
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}

func formatGoalNumber(value float64) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return "0"
	}
	rounded := math.Round(value*1e6) / 1e6
	if rounded == 0 {
		rounded = 0
	}
	return strconv.FormatFloat(rounded, 'f', -1, 64)
}

func formatGoalPercent(fraction float64) int {
	if math.IsNaN(fraction) || math.IsInf(fraction, 0) {
		return 0
	}
	return int(math.Round(fraction * 100))
}

func (a *App) goalProgressText(goalID string) string {
	progress := a.goalProgress.Get()
	goal, _ := a.goalByID(goalID)
	unit := goalUnitSuffix(goal.Unit)
	if progress.Target == nil {
		return fmt.Sprintf("累计：%s%s（%d 笔记录，未设目标值）",
			formatGoalNumber(progress.Sum), unit, progress.LogCount)
	}
	return fmt.Sprintf("进度：%s / %s%s（%d%%）",
		formatGoalNumber(progress.Sum), formatGoalNumber(*progress.Target), unit,
		formatGoalPercent(progress.Fraction))
}

func (a *App) goalChildProgressText() string {
	progress := a.goalProgress.Get()
	return fmt.Sprintf("子项完成：%d/%d（%d%%）",
		progress.CompletedChildren, progress.TotalChildren,
		formatGoalPercent(progress.ChildFraction))
}

func goalLogDisplay(goal core.Goal, log core.GoalLog) string {
	value := formatGoalNumber(log.Value)
	if log.Value > 0 {
		value = "+" + value
	}
	text := value + goalUnitSuffix(goal.Unit)
	if log.Notes != "" {
		text += " " + log.Notes
	}
	return text
}

func (a *App) goalLogRow(goalID string, log core.GoalLog) {
	mui.Row().
		Style(hoverRowStyle).
		Children(func() {
			mui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				mui.Text(func() string {
					goal, _ := a.goalByID(goalID)
					return goalLogDisplay(goal, log)
				}).Style(s.FontSize(fontSmall), s.NoWrap(true))
				mui.Text(log.LoggedAt.Local().Format("2006-01-02 15:04")).
					Style(s.FontSize(fontMicro), s.TextColor(s.Palette.TextMuted))
			})
			mui.Button("删除记录").
				Label(func() string {
					goal, _ := a.goalByID(goalID)
					return "删除记录：" + goalLogDisplay(goal, log)
				}).
				OnClick(func() { a.deleteGoalLog(goalID, log.ID) }).
				Style(compactButtonStyle, s.FontSize(fontMicro), s.NoShrink(true))
		})
}

func (a *App) commitGoalLog(goalID string) {
	text := a.goalLogDraft.Peek()
	a.goalLogError.Set("")
	if strings.TrimSpace(text) == "" {
		return
	}
	if _, err := a.svc.LogGoalText(context.Background(), goalID, text); err != nil {
		if errors.Is(err, core.ErrInvalidGoalLogInput) {
			a.goalLogError.Set("请输入数字，如 +5 或 跑了 5 km")
		} else {
			log.Printf("ui: log goal: %v", err)
		}
		return
	}
	a.goalLogDraft.Set("")
	a.loadGoalDetail(goalID)
	a.reloadGoals()
}

func (a *App) deleteGoalLog(goalID, logID string) {
	if _, err := a.svc.DeleteGoalLog(context.Background(), logID); err != nil {
		log.Printf("ui: delete goal log: %v", err)
		return
	}
	a.loadGoalDetail(goalID)
}

// goalSelect assigns the selected Task to a Goal (or removes it when the Task
// is directly under a Goal).
func (a *App) goalSelect() mui.Element {
	options := func() []string {
		all := a.goals.Peek()
		archived := a.archivedGoals.Peek()
		out := make([]string, 0, len(all)+len(archived)+1)
		out = append(out, "")
		for _, goal := range all {
			out = append(out, goal.ID)
		}
		for _, goal := range archived {
			out = append(out, goal.ID)
		}
		if selected := a.selectedGoal.Peek(); selected != "" && !containsString(out, selected) {
			out = append(out, selected)
		}
		return out
	}
	name := func(id string) string {
		if id == "" {
			return "无目标"
		}
		if goal, ok := a.peekGoalByID(id); ok {
			return goal.Title
		}
		return "已归档目标"
	}
	return mui.SelectNamed(a.selectedGoal, options, name).
		Label("所属目标").
		Style(s.Grow(1), s.MinWidth(0))
}

func containsString(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func (a *App) loadTaskGoal(id, _ string) {
	if id == "" {
		a.selectedGoal.Set("")
		return
	}
	goal, ok, err := a.svc.GoalForTask(context.Background(), id)
	if err != nil {
		log.Printf("ui: find goal of task: %v", err)
		return
	}
	target := ""
	if ok {
		target = goal.ID
	}
	a.selectedGoal.Set(target)
}

func (a *App) persistSelectedGoal(goalID string) {
	id := a.selected.Peek()
	if id == "" {
		return
	}
	current := ""
	if goal, ok, err := a.svc.GoalForTask(context.Background(), id); err == nil && ok {
		current = goal.ID
	}
	if goalID == current {
		return
	}
	var parent core.TaskParent
	if goalID != "" {
		parent = core.TaskParent{Type: core.ParentGoal, ID: goalID}
	} else {
		task, ok := a.peekTaskByID(id)
		if !ok || task.ParentType != core.ParentGoal {
			// A Task inside a Project or another Task keeps that parent;
			// remove the Goal from there instead of orphaning it.
			a.loadTaskGoal(id, "")
			return
		}
	}
	if _, err := a.svc.MoveTask(context.Background(), id, parent); err != nil {
		log.Printf("ui: move task to goal: %v", err)
		a.loadTaskGoal(id, "")
		return
	}
	a.reload()
	a.reloadGoals()
}

// projectGoalSelect assigns the open Project to a Goal.
func (a *App) projectGoalSelect(projectID string) mui.Element {
	options := func() []string {
		all := a.goals.Peek()
		archived := a.archivedGoals.Peek()
		out := make([]string, 0, len(all)+len(archived)+1)
		out = append(out, "")
		for _, goal := range all {
			out = append(out, goal.ID)
		}
		for _, goal := range archived {
			out = append(out, goal.ID)
		}
		if selected := a.selectedProjectGoal.Peek(); selected != "" && !containsString(out, selected) {
			out = append(out, selected)
		}
		return out
	}
	name := func(id string) string {
		if id == "" {
			return "无目标"
		}
		if goal, ok := a.peekGoalByID(id); ok {
			return goal.Title
		}
		return "已归档目标"
	}
	return mui.SelectNamed(a.selectedProjectGoal, options, name).
		Label("项目所属目标").
		Style(s.MinWidth(0))
}

func (a *App) loadProjectGoal(projectID string) {
	project, ok := a.peekProjectByID(projectID)
	if !ok {
		a.selectedProjectGoal.Set("")
		return
	}
	a.selectedProjectGoal.Set(project.GoalID)
}

func (a *App) persistProjectGoal(goalID string) {
	projectID, ok := projectIDFromView(a.view.Peek())
	if !ok {
		return
	}
	project, ok := a.peekProjectByID(projectID)
	if !ok || project.GoalID == goalID {
		return
	}
	if _, err := a.svc.UpdateProject(context.Background(), projectID, core.ProjectPatch{GoalID: &goalID}); err != nil {
		log.Printf("ui: move project to goal: %v", err)
		a.loadProjectGoal(projectID)
		return
	}
	a.reloadProjects()
	if id, ok := goalIDFromView(a.view.Peek()); ok {
		a.loadGoalDetail(id)
	}
}
