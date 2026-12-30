package ui_test

import (
	"context"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

func (h *harness) completeOn(at time.Time, title string) core.Task {
	h.t.Helper()
	h.now = at
	task, err := h.svc.CreateTask(context.Background(), core.NewTask{Title: title})
	if err != nil {
		h.t.Fatalf("create task %q: %v", title, err)
	}
	if _, err := h.svc.CompleteTask(context.Background(), task.ID); err != nil {
		h.t.Fatalf("complete task %q: %v", title, err)
	}
	return task
}

func TestWeeklyReviewRendersThreeBlocksByDayAndNextWeekDays(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()

	h.completeOn(time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC), "上周完成")
	h.completeOn(time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC), "周一完成")
	h.now = time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	h.completeOn(time.Date(2026, 12, 29, 9, 30, 0, 0, time.UTC), "今天完成")
	h.createDated("逾期任务", "2026-12-28", "")
	h.createDated("下周任务", "2027-01-05", "")
	h.now = time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	h.restart()

	if err := h.tt.Click("周回顾"); err != nil {
		t.Fatalf("open Weekly Review from sidebar: %v", err)
	}
	if got := exactCount(h.tt, "周回顾"); got != 2 {
		t.Errorf("周回顾 texts = %d, want sidebar item and heading; texts %q", got, h.tt.Texts())
	}
	for _, block := range []string{"本周完成", "逾期待 Rollover", "下周计划"} {
		if !h.tt.HasExactText(block) {
			t.Errorf("Weekly Review is missing block heading %q; texts %q", block, h.tt.Texts())
		}
	}
	for _, header := range []string{"12月28日 周一", "12月29日 周二"} {
		if !h.tt.HasExactText(header) {
			t.Errorf("Weekly Review is missing completed day header %q; texts %q", header, h.tt.Texts())
		}
	}
	for _, title := range []string{"周一完成", "今天完成", "逾期任务", "下周任务"} {
		if !h.tt.HasExactText(title) {
			t.Errorf("Weekly Review is missing %q; texts %q", title, h.tt.Texts())
		}
	}
	if h.tt.HasText("上周完成") {
		t.Errorf("last week's completed task leaked into this week; texts %q", h.tt.Texts())
	}
	if h.top("12月28日 周一") >= h.top("周一完成") {
		t.Errorf("day header not above its completed task: header Y=%v task Y=%v",
			h.top("12月28日 周一"), h.top("周一完成"))
	}
	if h.top("周一完成") >= h.top("12月29日 周二") {
		t.Errorf("Monday's task Y=%v, want above Tuesday's header Y=%v",
			h.top("周一完成"), h.top("12月29日 周二"))
	}
	if h.top("12月29日 周二") >= h.top("今天完成") {
		t.Errorf("Tuesday header Y=%v, want above its completed task Y=%v",
			h.top("12月29日 周二"), h.top("今天完成"))
	}
	if _, ok := h.tt.Find("顺延：逾期任务"); ok {
		t.Errorf("per-row Rollover shows without the pointer over the row; texts %q", h.tt.Texts())
	}
	if err := h.tt.Hover("逾期任务"); err != nil {
		t.Fatalf("hover the overdue task: %v", err)
	}
	if _, ok := h.tt.Find("顺延：逾期任务"); !ok {
		t.Errorf("hovered overdue task is missing its per-row Rollover button; texts %q", h.tt.Texts())
	}
	if !h.tt.HasExactText("全部顺延到下周一") {
		t.Errorf("Weekly Review is missing the one-click Rollover button; texts %q", h.tt.Texts())
	}

	// Next week's seven days follow the configured Monday week start.
	for _, day := range []string{
		"1月4日 周一", "1月5日 周二", "1月6日 周三", "1月7日 周四",
		"1月8日 周五", "1月9日 周六", "1月10日 周日",
	} {
		if !h.tt.HasExactText(day) {
			t.Errorf("next week is missing day target %q; texts %q", day, h.tt.Texts())
		}
	}
	if h.top("1月5日 周二") >= h.top("下周任务") {
		t.Errorf("Jan 5 header Y=%v, want above its planned task Y=%v",
			h.top("1月5日 周二"), h.top("下周任务"))
	}
	if h.top("下周任务") >= h.top("1月6日 周三") {
		t.Errorf("Jan 5 task Y=%v, want above Jan 6 header Y=%v",
			h.top("下周任务"), h.top("1月6日 周三"))
	}
	h.noUntracked()
}

func TestWeeklyReviewRolloverSingleAndAllRemoveFromOverdue(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()
	single := h.createDated("逾期一", "2026-12-28", "")
	remaining := h.createDated("逾期二", "2026-12-20", "")
	future := h.createDated("未来任务", "2026-12-30", "")
	h.restart()

	if err := h.tt.Click("周回顾"); err != nil {
		t.Fatalf("open Weekly Review: %v", err)
	}

	// Per-row Rollover moves one Task to next Monday and counts it; the
	// row's 顺延 shows as the row is hovered.
	if err := h.tt.Hover("逾期一"); err != nil {
		t.Fatalf("hover the overdue row: %v", err)
	}
	if err := h.tt.Click("顺延：逾期一"); err != nil {
		t.Fatalf("rollover one task: %v", err)
	}
	got := h.stored(single.ID)
	if got.PlannedDate != "2027-01-04" || got.RolloverCount != 1 {
		t.Fatalf("single-rolled task = planned %q count %d, want 2027-01-04 and 1", got.PlannedDate, got.RolloverCount)
	}
	if _, ok := h.tt.Find("顺延：逾期一"); ok {
		t.Errorf("rolled task still has an Overdue Rollover button; texts %q", h.tt.Texts())
	}
	if h.top("1月4日 周一") >= h.top("逾期一") {
		t.Errorf("Jan 4 header Y=%v, want above its rolled task Y=%v", h.top("1月4日 周一"), h.top("逾期一"))
	}
	if !h.tt.HasExactText("已顺延 1 次") {
		t.Errorf("rolled task is missing its rollover count; texts %q", h.tt.Texts())
	}

	// Rollover all moves every remaining Overdue Task to next Monday.
	if err := h.tt.Click("全部顺延到下周一"); err != nil {
		t.Fatalf("rollover all overdue: %v", err)
	}
	got = h.stored(remaining.ID)
	if got.PlannedDate != "2027-01-04" || got.RolloverCount != 1 {
		t.Errorf("remaining task after Rollover all = planned %q count %d, want 2027-01-04 and 1", got.PlannedDate, got.RolloverCount)
	}
	if got := h.stored(single.ID); got.PlannedDate != "2027-01-04" || got.RolloverCount != 1 {
		t.Errorf("already rolled task changed = planned %q count %d, want unchanged", got.PlannedDate, got.RolloverCount)
	}
	if got := h.stored(future.ID); got.PlannedDate != "2026-12-30" || got.RolloverCount != 0 {
		t.Errorf("future task changed = planned %q count %d, want unchanged 2026-12-30 and 0", got.PlannedDate, got.RolloverCount)
	}
	if h.tt.HasExactText("全部顺延到下周一") {
		t.Errorf("one-click Rollover still shown without Overdue tasks; texts %q", h.tt.Texts())
	}
	if _, ok := h.tt.Find("顺延：逾期二"); ok {
		t.Errorf("rolled task still has an Overdue Rollover button; texts %q", h.tt.Texts())
	}
	for _, title := range []string{"逾期一", "逾期二"} {
		if h.top("1月4日 周一") >= h.top(title) {
			t.Errorf("Jan 4 header Y=%v, want above rolled task %q Y=%v",
				h.top("1月4日 周一"), title, h.top(title))
		}
	}
	if !h.tt.HasText("没有逾期的任务") {
		t.Errorf("Overdue empty state missing; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestWeeklyReviewDragIntoNextWeekWritesPlannedDate(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()
	overdue := h.createDated("拖拽任务", "2026-12-28", "")
	planned := h.createDated("已排任务", "2027-01-05", "")
	h.restart()

	if err := h.tt.Click("周回顾"); err != nil {
		t.Fatalf("open Weekly Review: %v", err)
	}

	// Drag an Overdue Task onto Wednesday next week.
	handle, ok := h.tt.Find("拖动：拖拽任务")
	if !ok {
		t.Fatalf("drag handle for overdue task missing; texts %q", h.tt.Texts())
	}
	target, ok := h.tt.Find("1月6日 周三")
	if !ok {
		t.Fatalf("next week Wednesday target missing; texts %q", h.tt.Texts())
	}
	h.tt.Drag(handle.Center(), target.Center())
	got := h.stored(overdue.ID)
	if got.PlannedDate != "2027-01-06" {
		t.Fatalf("planned_date after dragging into next week = %q, want 2027-01-06", got.PlannedDate)
	}
	if got.RolloverCount != 0 {
		t.Errorf("rollover_count after dragging = %d, want unchanged 0 (a Reschedule, not a Rollover)", got.RolloverCount)
	}
	if _, ok := h.tt.Find("顺延：拖拽任务"); ok {
		t.Errorf("dragged task still has an Overdue Rollover button; texts %q", h.tt.Texts())
	}
	if h.top("1月6日 周三") >= h.top("拖拽任务") {
		t.Errorf("Jan 6 header Y=%v, want above dragged task Y=%v", h.top("1月6日 周三"), h.top("拖拽任务"))
	}

	// Drag an already planned Task from Tuesday to Friday next week.
	handle2, ok := h.tt.Find("拖动：已排任务")
	if !ok {
		t.Fatalf("drag handle for planned task missing; texts %q", h.tt.Texts())
	}
	target2, ok := h.tt.Find("1月8日 周五")
	if !ok {
		t.Fatalf("next week Friday target missing; texts %q", h.tt.Texts())
	}
	h.tt.Drag(handle2.Center(), target2.Center())
	if got := h.stored(planned.ID); got.PlannedDate != "2027-01-08" {
		t.Errorf("planned_date after moving between next week days = %q, want 2027-01-08", got.PlannedDate)
	}
	if h.top("1月8日 周五") >= h.top("已排任务") {
		t.Errorf("Jan 8 header Y=%v, want above moved task Y=%v", h.top("1月8日 周五"), h.top("已排任务"))
	}
	h.noUntracked()

	// The dates persist across a restart.
	h.restart()
	if err := h.tt.Click("周回顾"); err != nil {
		t.Fatalf("reopen Weekly Review after restart: %v", err)
	}
	if h.top("1月8日 周五") >= h.top("已排任务") {
		t.Errorf("Jan 8 header Y=%v, want above persisted task Y=%v", h.top("1月8日 周五"), h.top("已排任务"))
	}
	if got := h.stored(overdue.ID); got.PlannedDate != "2027-01-06" {
		t.Errorf("persisted planned_date = %q, want 2027-01-06", got.PlannedDate)
	}
}

func TestWeeklyReviewDragArbitraryTaskIntoNextWeekWritesPlannedDate(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()
	inbox, err := h.svc.CreateTask(context.Background(), core.NewTask{Title: "收件箱任务"})
	if err != nil {
		t.Fatalf("create inbox task: %v", err)
	}
	today := h.createDated("今天任务", "2026-12-29", "")
	h.restart()

	if err := h.tt.Click("周回顾"); err != nil {
		t.Fatalf("open Weekly Review: %v", err)
	}
	if !h.tt.HasExactText("可排入下周的任务") {
		t.Errorf("Weekly Review is missing the plannable Tasks block; texts %q", h.tt.Texts())
	}
	for _, title := range []string{"收件箱任务", "今天任务"} {
		if !h.tt.HasExactText(title) {
			t.Errorf("plannable block is missing %q; texts %q", title, h.tt.Texts())
		}
	}
	if _, ok := h.tt.Find("拖动：收件箱任务"); !ok {
		t.Fatalf("inbox task has no drag handle on Weekly Review; texts %q", h.tt.Texts())
	}
	if !h.tt.HasExactText("无日期") {
		t.Errorf("inbox task is not marked as dateless; texts %q", h.tt.Texts())
	}

	// Drag a dateless Inbox Task onto Thursday next week.
	handle, ok := h.tt.Find("拖动：收件箱任务")
	if !ok {
		t.Fatalf("drag handle for inbox task missing; texts %q", h.tt.Texts())
	}
	target, ok := h.tt.Find("1月7日 周四")
	if !ok {
		t.Fatalf("next week Thursday target missing; texts %q", h.tt.Texts())
	}
	h.tt.Drag(handle.Center(), target.Center())
	got := h.stored(inbox.ID)
	if got.PlannedDate != "2027-01-07" {
		t.Fatalf("planned_date after dragging inbox task into next week = %q, want 2027-01-07", got.PlannedDate)
	}
	if got.RolloverCount != 0 {
		t.Errorf("rollover_count after dragging inbox task = %d, want unchanged 0", got.RolloverCount)
	}
	if h.top("1月7日 周四") >= h.top("收件箱任务") {
		t.Errorf("Jan 7 header Y=%v, want above dragged inbox task Y=%v",
			h.top("1月7日 周四"), h.top("收件箱任务"))
	}
	if h.tt.HasExactText("无日期") {
		t.Errorf("dateless inbox task still in the plannable block after drag; texts %q", h.tt.Texts())
	}

	// A Today Task can also be dragged into next week from the same block.
	handle2, ok := h.tt.Find("拖动：今天任务")
	if !ok {
		t.Fatalf("drag handle for today task missing; texts %q", h.tt.Texts())
	}
	target2, ok := h.tt.Find("1月9日 周六")
	if !ok {
		t.Fatalf("next week Saturday target missing; texts %q", h.tt.Texts())
	}
	h.tt.Drag(handle2.Center(), target2.Center())
	if got := h.stored(today.ID); got.PlannedDate != "2027-01-09" || got.RolloverCount != 0 {
		t.Errorf("today task after drag = planned %q count %d, want 2027-01-09 and 0", got.PlannedDate, got.RolloverCount)
	}
	if h.top("1月9日 周六") >= h.top("今天任务") {
		t.Errorf("Jan 9 header Y=%v, want above dragged today task Y=%v",
			h.top("1月9日 周六"), h.top("今天任务"))
	}
	if !h.tt.HasText("没有其他可排入下周的任务") {
		t.Errorf("plannable empty state missing after dragging all plannable tasks; texts %q", h.tt.Texts())
	}
	h.noUntracked()

	// The dates persist across a restart.
	h.restart()
	if err := h.tt.Click("周回顾"); err != nil {
		t.Fatalf("reopen Weekly Review after restart: %v", err)
	}
	if h.top("1月7日 周四") >= h.top("收件箱任务") {
		t.Errorf("Jan 7 header Y=%v, want above persisted inbox task Y=%v",
			h.top("1月7日 周四"), h.top("收件箱任务"))
	}
	if h.top("1月9日 周六") >= h.top("今天任务") {
		t.Errorf("Jan 9 header Y=%v, want above persisted today task Y=%v",
			h.top("1月9日 周六"), h.top("今天任务"))
	}
}

func TestWeeklyReviewDueCheckInsJumpToGoalAndClearAfterLogging(t *testing.T) {
	h := newHarness(t) // 2026-12-29 09:00 UTC
	h.showAllViews()
	goal := h.createGoal(core.NewGoal{
		Title:          "月度目标",
		TargetMonth:    "2027-12",
		TargetValue:    goalTarget(10),
		Unit:           "km",
		CheckinCadence: core.CheckinMonthly,
	})
	h.now = time.Date(2027, 1, 29, 9, 0, 0, 0, time.UTC)
	h.restart()

	if err := h.tt.Click("周回顾"); err != nil {
		t.Fatalf("open Weekly Review: %v", err)
	}
	if !h.tt.HasExactText("到期 Check-in") {
		t.Errorf("Weekly Review is missing the Check-in section; texts %q", h.tt.Texts())
	}
	if got := exactCount(h.tt, "月度目标"); got != 2 {
		t.Errorf("月度目标 texts = %d, want sidebar goal and review Check-in row; texts %q", got, h.tt.Texts())
	}
	if !h.tt.HasText("目标年月：2027-12 · Check-in：每月") {
		t.Errorf("Check-in row is missing the target month and cadence; texts %q", h.tt.Texts())
	}
	if _, ok := h.tt.Find("打开目标：月度目标"); !ok {
		t.Fatalf("Check-in row is missing its open-goal action; texts %q", h.tt.Texts())
	}

	// Jump to the Goal view and record a Goal Log there.
	if err := h.tt.Click("打开目标：月度目标"); err != nil {
		t.Fatalf("open goal from Weekly Review: %v", err)
	}
	if !h.tt.HasText("目标年月：2027-12 · Check-in：每月") {
		t.Errorf("Goal view missing its detail; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("记一笔"); err != nil {
		t.Fatalf("focus Goal Log input: %v", err)
	}
	h.tt.Type("+1")
	h.tt.Key(0, mui.KeyEnter)
	if got := exactCount(h.tt, "待 Check-in"); got != 0 {
		t.Errorf("pending Check-in markers after Goal Log = %d, want 0; texts %q", got, h.tt.Texts())
	}
	checked, err := h.svc.Goals(context.Background())
	if err != nil || len(checked) != 1 || checked[0].ID != goal.ID || checked[0].LastCheckinAt == nil {
		t.Fatalf("goal after Goal Log = %+v, err %v, want last_checkin_at stamped", checked, err)
	}

	// Going back to Weekly Review no longer shows the due Check-in row.
	if err := h.tt.Click("周回顾"); err != nil {
		t.Fatalf("return to Weekly Review: %v", err)
	}
	if h.tt.HasExactText("到期 Check-in") {
		t.Errorf("cleared Check-in still shown on Weekly Review; texts %q", h.tt.Texts())
	}
	if h.tt.HasText("目标年月：2027-12 · Check-in：每月") {
		t.Errorf("cleared Check-in row still shows its metadata; texts %q", h.tt.Texts())
	}
	if !h.tt.HasText("月度目标") {
		t.Errorf("goal disappeared from the sidebar; texts %q", h.tt.Texts())
	}
	h.noUntracked()

	h.restart()
	if err := h.tt.Click("周回顾"); err != nil {
		t.Fatalf("reopen Weekly Review after restart: %v", err)
	}
	if h.tt.HasExactText("到期 Check-in") {
		t.Errorf("cleared Check-in came back after restart; texts %q", h.tt.Texts())
	}
}
