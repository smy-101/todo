package ui

import (
	"context"
	"fmt"
	"log"
	"slices"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

func weeklyReviewEqual(a, b core.WeeklyReview) bool {
	return sectionsEqual(a.Completed, b.Completed) &&
		tasksEqual(a.Overdue, b.Overdue) &&
		sectionsEqual(a.NextWeek, b.NextWeek) &&
		tasksEqual(a.Plannable, b.Plannable) &&
		goalsEqual(a.DueCheckIns, b.DueCheckIns)
}

var (
	reviewPaneStyle = s.Of(
		s.Grow(1),
		s.MinHeight(0),
		s.Overflow(s.Scroll),
		s.Gap(10),
	)
	reviewBlockStyle = s.Of(
		s.FontSize(14),
		s.FontWeight(s.Semibold),
		s.Padding(4, 0),
	)
	reviewDayStyle = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.TextMuted),
		s.Padding(2, 0),
	)
	reviewTaskStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(4, 8),
		s.Radius(6),
	)
	reviewDayBlockStyle = s.Of(
		s.Width(s.Fill),
		s.Gap(4),
		s.Padding(6, 8),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Radius(6),
	)
	reviewCheckInStyle = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(6, 8),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Radius(6),
	)
	reviewDragHandleStyle = s.Of(
		s.Width(14),
		s.Height(18),
		s.NoShrink(true),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Radius(3),
		s.Cursor(s.CursorMove),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
	)
)

// reviewHasOverdue reports whether the Weekly Review page currently has
// Overdue Tasks waiting for a Rollover.
func (a *App) reviewHasOverdue() bool {
	return len(a.review.Get().Overdue) > 0
}

// loadWeeklyReview reads the Weekly Review from core and clears the details
// of the view that was open before.
func (a *App) loadWeeklyReview() {
	review, err := a.svc.WeeklyReview(context.Background())
	if err != nil {
		log.Printf("ui: load weekly review: %v", err)
		return
	}
	a.review.Set(review)
	a.sections.Set(nil)
	tasks := make([]core.Task, 0, len(review.Overdue)+len(review.Plannable))
	for _, section := range review.Completed {
		tasks = append(tasks, section.Tasks...)
	}
	tasks = append(tasks, review.Overdue...)
	for _, section := range review.NextWeek {
		tasks = append(tasks, section.Tasks...)
	}
	tasks = append(tasks, review.Plannable...)
	a.tasks.Set(tasks)
	a.goalProgress.Set(core.GoalProgress{})
	a.goalLogs.Set(nil)
	a.goalProjects.Set(nil)
	a.selectedProjectGoal.Set("")
	if selected := a.selected.Peek(); selected != "" &&
		!slices.ContainsFunc(tasks, func(task core.Task) bool { return task.ID == selected }) {
		a.selected.Set("")
	}
}

// reviewPane renders the Weekly Review page: Tasks completed this week by
// day, every Overdue Task with per-row and one-click Rollover, next week's
// seven days as drop targets for setting a Planned Date, the remaining
// unfinished Tasks as additional drag sources, and the Goals whose Check-in
// is due.
func (a *App) reviewPane() {
	completed := mui.NewMemoFunc(func() []core.TaskSection { return a.review.Get().Completed }, sectionsEqual)
	overdue := mui.NewMemoFunc(func() []core.Task { return a.review.Get().Overdue }, tasksEqual)
	nextWeek := mui.NewMemoFunc(func() []core.TaskSection { return a.review.Get().NextWeek }, sectionsEqual)
	plannable := mui.NewMemoFunc(func() []core.Task { return a.review.Get().Plannable }, tasksEqual)
	dueCheckIns := mui.NewMemoFunc(func() []core.Goal { return a.review.Get().DueCheckIns }, goalsEqual)
	mui.Column().Style(reviewPaneStyle).Children(func() {
		mui.Text("本周完成").Style(reviewBlockStyle)
		mui.Show(func() bool { return len(completed.Get()) == 0 }, func() {
			mui.Text("本周还没有完成的任务").Style(emptyStyle)
		})
		mui.For(completed, func(section core.TaskSection) string { return "completed:" + section.Start }, func(section core.TaskSection) {
			mui.Text(daySectionLabel(section.Start)).Style(reviewDayStyle)
			mui.For(section.Tasks, func(task core.Task) string { return task.ID }, a.reviewCompletedRow)
		})

		mui.Text("逾期待 Rollover").Style(reviewBlockStyle)
		mui.Show(func() bool { return len(overdue.Get()) == 0 }, func() {
			mui.Text("没有逾期的任务").Style(emptyStyle)
		})
		mui.For(overdue, func(task core.Task) string { return task.ID }, a.reviewOverdueRow)

		mui.Text("下周计划").Style(reviewBlockStyle)
		mui.For(nextWeek, func(section core.TaskSection) string { return "next:" + section.Start }, func(section core.TaskSection) {
			a.reviewNextWeekDay(section)
		})

		mui.Show(func() bool { return len(dueCheckIns.Get()) > 0 }, func() {
			mui.Text("到期 Check-in").Style(reviewBlockStyle)
			mui.For(dueCheckIns, func(goal core.Goal) string { return goal.ID }, a.reviewCheckInRow)
		})

		mui.Text("可排入下周的任务").Style(reviewBlockStyle)
		mui.Show(func() bool { return len(plannable.Get()) == 0 }, func() {
			mui.Text("没有其他可排入下周的任务").Style(emptyStyle)
		})
		mui.For(plannable, func(task core.Task) string { return task.ID }, a.reviewPlannableRow)
	})
}

func (a *App) reviewCompletedRow(task core.Task) {
	mui.Row().Style(reviewTaskStyle).Children(func() {
		mui.Box().Style(s.Width(14), s.NoShrink(true))
		mui.Text(task.Title).Style(
			s.FontSize(13),
			s.Strikethrough(true),
			s.TextColor(s.Palette.TextMuted),
		)
	})
}

func (a *App) reviewOverdueRow(task core.Task) {
	mui.Row().Style(reviewTaskStyle).Children(func() {
		a.reviewDragHandle(task)
		mui.Text(task.Title).Style(
			s.FontSize(13),
			s.Grow(1),
			s.MinWidth(0),
			s.TextColor(s.Palette.Danger),
		)
		mui.Text("逾期").Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.NoShrink(true))
		mui.Button("顺延").
			Label("顺延："+task.Title).
			OnClick(func() { a.rolloverTask(task.ID) }).
			Style(s.Padding(2, 6), s.FontSize(12), s.NoShrink(true))
		if task.RolloverCount > 0 {
			mui.Text(fmt.Sprintf("已顺延 %d 次", task.RolloverCount)).
				Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		}
	})
}

func (a *App) reviewPlannedRow(task core.Task) {
	mui.Row().Style(reviewTaskStyle).Children(func() {
		a.reviewDragHandle(task)
		mui.Text(task.Title).Style(s.FontSize(13), s.Grow(1), s.MinWidth(0))
		if task.RolloverCount > 0 {
			mui.Text(fmt.Sprintf("已顺延 %d 次", task.RolloverCount)).
				Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		}
	})
}

func (a *App) reviewPlannableRow(task core.Task) {
	mui.Row().Style(reviewTaskStyle).Children(func() {
		a.reviewDragHandle(task)
		mui.Text(task.Title).Style(s.FontSize(13), s.Grow(1), s.MinWidth(0))
		if task.PlannedDate == "" {
			mui.Text("无日期").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		} else {
			mui.Text("计划日："+task.PlannedDate).Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		}
		if task.RolloverCount > 0 {
			mui.Text(fmt.Sprintf("已顺延 %d 次", task.RolloverCount)).
				Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		}
	})
}

func (a *App) reviewDragHandle(task core.Task) mui.Element {
	return mui.Box().
		Style(reviewDragHandleStyle).
		Label("拖动：" + task.Title).
		Tooltip("拖动到下周某天设定计划日").
		Drag(taskDrag{ID: task.ID}).
		OnDragging(func(on bool) {
			if on {
				a.lastDraggedTask = task.ID
			}
		}).
		Children(func() {
			mui.Text("⋮").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
}

// reviewNextWeekDay renders one day of next week as a drop target: dropping
// any Task on it sets that Task's Planned Date to the day.
func (a *App) reviewNextWeekDay(section core.TaskSection) {
	date := section.Start
	mui.Column().
		Style(reviewDayBlockStyle).
		Label("下周计划：" + daySectionLabel(date)).
		OnDrop(func(drag taskDrag, _ mui.Point) {
			a.planTaskOnReviewDay(drag.ID, date)
		}).
		Children(func() {
			mui.Text(daySectionLabel(date)).Style(reviewDayStyle)
			if len(section.Tasks) == 0 {
				mui.Text("拖任务到这里").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			}
			mui.For(section.Tasks, func(task core.Task) string { return task.ID }, a.reviewPlannedRow)
		})
}

func (a *App) planTaskOnReviewDay(taskID, date string) {
	if taskID == "" {
		return
	}
	if _, err := a.svc.UpdateTask(context.Background(), taskID, core.TaskPatch{PlannedDate: &date}); err != nil {
		log.Printf("ui: plan task on weekly review day: %v", err)
		return
	}
	a.reload()
}

func (a *App) reviewCheckInRow(goal core.Goal) {
	mui.Row().Style(reviewCheckInStyle).Children(func() {
		mui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			mui.Text(goal.Title).Style(s.FontSize(13), s.FontWeight(s.Semibold))
			mui.Text(fmt.Sprintf("目标年月：%s · Check-in：%s", goal.TargetMonth, goal.CheckinCadence.Label())).
				Style(mutedStyle)
		})
		mui.Show(func() bool { return a.svc.GoalExpired(goal) }, func() {
			mui.Text("已过期").Style(
				s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Danger),
			)
		})
		mui.Text("待 Check-in").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		mui.Button("查看目标").
			Label("打开目标："+goal.Title).
			OnClick(func() { a.view.Set(goalViewID(goal.ID)) }).
			Style(s.Padding(2, 6), s.FontSize(12), s.NoShrink(true))
	})
}
