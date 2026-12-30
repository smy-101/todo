package ui_test

import (
	"context"
	"slices"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

func (h *harness) settings() core.Settings {
	h.t.Helper()
	settings, err := h.svc.Settings(context.Background())
	if err != nil {
		h.t.Fatalf("settings: %v", err)
	}
	return settings
}

func TestThisWeekViewShowsDaySectionsAndPinsOverdueFirst(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()
	h.createDated("周一逾期", "2026-12-28", "")
	h.createDated("今天任务", "2026-12-29", "")
	h.createDated("周三任务", "2026-12-30", "")
	h.createDated("跨年任务", "2027-01-03", "")
	h.createDated("下周任务", "2027-01-04", "")
	completed := h.createDated("已完成任务", "2026-12-29", "")
	if _, err := h.svc.CompleteTask(context.Background(), completed.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	h.restart()

	h.tt.Key(mui.Cmd, mui.Key3)
	if got := exactCount(h.tt, "本周"); got != 2 {
		t.Errorf("本周 texts = %d, want sidebar item and heading; texts %q", got, h.tt.Texts())
	}
	for _, title := range []string{"周一逾期", "今天任务", "周三任务", "跨年任务", "已完成任务"} {
		if !h.tt.HasExactText(title) {
			t.Errorf("This Week is missing %q; texts %q", title, h.tt.Texts())
		}
	}
	if h.tt.HasText("下周任务") {
		t.Errorf("This Week unexpectedly shows 下周任务; texts %q", h.tt.Texts())
	}
	// Hiding completed Tasks takes the completed row out of its day.
	h.chooseMore("显示已完成")
	if h.tt.HasText("已完成任务") {
		t.Errorf("This Week still shows 已完成任务 after hiding completed; texts %q", h.tt.Texts())
	}
	h.chooseMore("显示已完成")
	for _, header := range []string{"逾期", "12月29日 周二", "12月30日 周三", "1月3日 周日"} {
		if !h.tt.HasExactText(header) {
			t.Errorf("This Week is missing section header %q; texts %q", header, h.tt.Texts())
		}
	}
	if got := h.top("周一逾期"); got >= h.top("12月29日 周二") {
		t.Errorf("overdue row Y=%v, want above the today section header Y=%v", got, h.top("12月29日 周二"))
	}
	if got := h.top("12月29日 周二"); got >= h.top("今天任务") {
		t.Errorf("today header Y=%v, want above today task Y=%v", got, h.top("今天任务"))
	}
	if got := h.top("今天任务"); got >= h.top("12月30日 周三") {
		t.Errorf("today task Y=%v, want above next day header Y=%v", got, h.top("12月30日 周三"))
	}
	// The one-click Rollover is in the header's more menu while an Overdue
	// section shows.
	if items := h.moreMenuItems(); !slices.Contains(items, "全部顺延到下周一") {
		t.Errorf("This Week's more menu is missing the one-click Rollover: %v", items)
	}
	h.noUntracked()
}

func TestThisMonthViewShowsWeekSectionsAndPinsOverdueFirst(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()
	h.now = time.Date(2026, 12, 15, 9, 0, 0, 0, time.UTC)
	h.createDated("月初逾期", "2026-12-01", "")
	h.createDated("昨天逾期", "2026-12-14", "")
	h.createDated("十六号任务", "2026-12-16", "")
	h.createDated("二十号任务", "2026-12-20", "")
	h.createDated("二十一号任务", "2026-12-21", "")
	h.createDated("三十一号任务", "2026-12-31", "")
	h.createDated("下月任务", "2027-01-01", "")
	h.restart()

	h.tt.Key(mui.Cmd, mui.Key4)
	if got := exactCount(h.tt, "本月"); got != 2 {
		t.Errorf("本月 texts = %d, want sidebar item and heading; texts %q", got, h.tt.Texts())
	}
	for _, title := range []string{"月初逾期", "昨天逾期", "十六号任务", "二十号任务", "二十一号任务", "三十一号任务"} {
		if !h.tt.HasExactText(title) {
			t.Errorf("This Month is missing %q; texts %q", title, h.tt.Texts())
		}
	}
	if h.tt.HasText("下月任务") {
		t.Errorf("next month's task leaked into This Month; texts %q", h.tt.Texts())
	}
	for _, header := range []string{"逾期", "12月14日 – 12月20日", "12月21日 – 12月27日", "12月28日 – 12月31日"} {
		if !h.tt.HasExactText(header) {
			t.Errorf("This Month is missing section header %q; texts %q", header, h.tt.Texts())
		}
	}
	if got := h.top("昨天逾期"); got >= h.top("12月14日 – 12月20日") {
		t.Errorf("overdue row Y=%v, want above the first week header Y=%v", got, h.top("12月14日 – 12月20日"))
	}
	if got := h.top("十六号任务"); got >= h.top("二十号任务") {
		t.Errorf("sixteenth Y=%v, want above twentieth Y=%v", got, h.top("二十号任务"))
	}
	if got := h.top("二十号任务"); got >= h.top("12月21日 – 12月27日") {
		t.Errorf("twentieth Y=%v, want above next week header Y=%v", got, h.top("12月21日 – 12月27日"))
	}
	if items := h.moreMenuItems(); !slices.Contains(items, "全部顺延到下月 1 号") {
		t.Errorf("This Month's more menu is missing the one-click Rollover: %v", items)
	}
	h.noUntracked()
}

func TestAnytimeShowsOnlyClassifiedDatelessUnfinishedTasks(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()
	project := h.createProject("项目甲")
	projectParent := core.TaskParent{Type: core.ParentProject, ID: project.ID}

	projectDateless := h.createTaskIn(projectParent, "项目无日期")
	h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: projectDateless.ID}, "子任务无日期")
	projectPlanned := h.createTaskIn(projectParent, "项目有计划日")
	h.setDates(projectPlanned.ID, "2026-12-30", "")
	h.createTaskIn(core.TaskParent{}, "收件箱无日期")
	completed := h.createTaskIn(projectParent, "项目已完成")
	if _, err := h.svc.CompleteTask(context.Background(), completed.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	deleted := h.createTaskIn(projectParent, "项目已删除")
	if _, err := h.svc.DeleteTask(context.Background(), deleted.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	h.restart()

	h.tt.Key(mui.Cmd, mui.Key6)
	if got := exactCount(h.tt, "随时"); got != 2 {
		t.Errorf("随时 texts = %d, want sidebar item and heading; texts %q", got, h.tt.Texts())
	}
	for _, title := range []string{"项目无日期", "子任务无日期", "项目已完成"} {
		if !h.tt.HasExactText(title) {
			t.Errorf("Anytime is missing %q; texts %q", title, h.tt.Texts())
		}
	}
	for _, title := range []string{"项目有计划日", "收件箱无日期", "项目已删除"} {
		if h.tt.HasText(title) {
			t.Errorf("Anytime unexpectedly shows %q; texts %q", title, h.tt.Texts())
		}
	}
	// 显示已完成 off hides the completed Task in Anytime too.
	h.chooseMore("显示已完成")
	if h.tt.HasText("项目已完成") {
		t.Errorf("Anytime still shows the completed Task after hiding completed; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestRolloverWeekAndMonthUpdatesDatesAndRowCounts(t *testing.T) {
	h := newHarness(t)
	project := h.createProject("项目甲")
	projectParent := core.TaskParent{Type: core.ParentProject, ID: project.ID}
	weekTask := h.createTaskIn(projectParent, "本周逾期")
	h.setDates(weekTask.ID, "2026-12-28", "")
	monthTask := h.createTaskIn(projectParent, "本月逾期")
	h.setDates(monthTask.ID, "2026-12-27", "")
	h.restart()

	h.tt.Key(mui.Cmd, mui.Key3)
	if !h.tt.HasExactText("本周逾期") {
		t.Fatalf("overdue week task not shown; texts %q", h.tt.Texts())
	}
	// The row's 顺延 shows as the row is hovered.
	if err := h.tt.Hover("本周逾期"); err != nil {
		t.Fatalf("hover the overdue row: %v", err)
	}
	if err := h.tt.Click("顺延：本周逾期"); err != nil {
		t.Fatalf("rollover week task: %v", err)
	}
	got := h.stored(weekTask.ID)
	if got.PlannedDate != "2027-01-04" || got.RolloverCount != 1 {
		t.Errorf("week task after rollover = planned %q count %d, want 2027-01-04 and 1", got.PlannedDate, got.RolloverCount)
	}
	if h.tt.HasExactText("本周逾期") {
		t.Errorf("rolled task still shown in This Week; texts %q", h.tt.Texts())
	}
	if !h.tt.HasExactText("已顺延到下周一") {
		t.Errorf("rollover toast missing; texts %q", h.tt.Texts())
	}
	if items := h.moreMenuItems(); slices.Contains(items, "全部顺延到下周一") {
		t.Errorf("one-click Rollover still offered without overdue tasks: %v", items)
	}

	// The row shows the Rollover count when the Task appears in another view.
	if err := h.tt.Click("项目甲"); err != nil {
		t.Fatalf("open project view: %v", err)
	}
	if !h.tt.HasExactText("本周逾期") || !h.tt.HasExactText("已顺延 1 次") {
		t.Errorf("project row missing the task or its rollover count; texts %q", h.tt.Texts())
	}

	h.tt.Key(mui.Cmd, mui.Key4)
	if !h.tt.HasExactText("本月逾期") {
		t.Fatalf("overdue month task not shown; texts %q", h.tt.Texts())
	}
	if err := h.tt.Hover("本月逾期"); err != nil {
		t.Fatalf("hover the overdue month row: %v", err)
	}
	if err := h.tt.Click("顺延：本月逾期"); err != nil {
		t.Fatalf("rollover month task: %v", err)
	}
	got = h.stored(monthTask.ID)
	if got.PlannedDate != "2027-01-01" || got.RolloverCount != 1 {
		t.Errorf("month task after rollover = planned %q count %d, want 2027-01-01 and 1", got.PlannedDate, got.RolloverCount)
	}
	if h.tt.HasExactText("本月逾期") {
		t.Errorf("rolled month task still shown in This Month; texts %q", h.tt.Texts())
	}

	// Advancing to the next week shows the rolled Task with its count on the
	// row in This Week.
	h.now = time.Date(2027, 1, 4, 9, 0, 0, 0, time.UTC)
	h.restart()
	h.tt.Key(mui.Cmd, mui.Key3)
	if !h.tt.HasExactText("本周逾期") || !h.tt.HasExactText("已顺延 1 次") {
		t.Errorf("rolled task or its count not shown in the next week; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestRolloverAllOverdueInWeekView(t *testing.T) {
	h := newHarness(t)
	first := h.createDated("逾期一", "2026-12-28", "")
	second := h.createDated("截止逾期", "2026-12-31", "2026-12-28")
	future := h.createDated("未来任务", "2026-12-30", "")
	h.restart()

	h.tt.Key(mui.Cmd, mui.Key3)
	h.chooseMore("全部顺延到下周一")
	for _, task := range []core.Task{first, second} {
		got := h.stored(task.ID)
		if got.PlannedDate != "2027-01-04" || got.RolloverCount != 1 {
			t.Errorf("%q after rollover all = planned %q count %d, want 2027-01-04 and 1",
				task.Title, got.PlannedDate, got.RolloverCount)
		}
	}
	if got := h.stored(future.ID); got.PlannedDate != "2026-12-30" || got.RolloverCount != 0 {
		t.Errorf("future task changed = planned %q count %d, want unchanged", got.PlannedDate, got.RolloverCount)
	}
	if h.tt.HasText("逾期一") || h.tt.HasText("截止逾期") {
		t.Errorf("rolled tasks still shown; texts %q", h.tt.Texts())
	}
	if !h.tt.HasExactText("未来任务") {
		t.Errorf("future task disappeared; texts %q", h.tt.Texts())
	}
	if !h.tt.HasExactText("已顺延 2 个任务到下周一") {
		t.Errorf("rollover-all toast missing; texts %q", h.tt.Texts())
	}
	if items := h.moreMenuItems(); slices.Contains(items, "全部顺延到下周一") {
		t.Errorf("rollover-all still offered with no overdue tasks: %v", items)
	}
	h.noUntracked()
}

func TestWeekStartSwitchChangesWeekSegmentationAndPersists(t *testing.T) {
	h := newHarness(t)
	h.createDated("周日任务", "2026-12-27", "")
	h.createDated("今天任务", "2026-12-29", "")
	h.createDated("周六任务", "2027-01-02", "")
	h.createDated("下周日任务", "2027-01-03", "")
	h.restart()

	h.tt.Key(mui.Cmd, mui.Key3)
	if h.tt.HasExactText("周日任务") {
		t.Fatalf("Sunday task shown in a Monday-started week; texts %q", h.tt.Texts())
	}
	for _, header := range []string{"12月29日 周二", "1月2日 周六", "1月3日 周日"} {
		if !h.tt.HasExactText(header) {
			t.Errorf("Monday-started week is missing header %q; texts %q", header, h.tt.Texts())
		}
	}

	// The week start is set in the settings window now, not in the header.
	h.setWeekStart("周日")
	if got := h.settings().WeekStart; got != core.WeekStartSunday {
		t.Fatalf("settings week start = %q, want sunday", got)
	}
	if !h.tt.HasExactText("周日任务") {
		t.Errorf("Sunday task missing after switching to Sunday-started week; texts %q", h.tt.Texts())
	}
	if h.tt.HasExactText("下周日任务") {
		t.Errorf("next Sunday's task still shown in a Sunday-started week; texts %q", h.tt.Texts())
	}
	for _, header := range []string{"逾期", "12月29日 周二", "1月2日 周六"} {
		if !h.tt.HasExactText(header) {
			t.Errorf("Sunday-started week is missing header %q; texts %q", header, h.tt.Texts())
		}
	}
	if h.tt.HasExactText("1月3日 周日") {
		t.Errorf("Monday-started last day header still shown; texts %q", h.tt.Texts())
	}
	if items := h.moreMenuItems(); !slices.Contains(items, "全部顺延到下周一") {
		t.Errorf("rollover-all should still target next Monday: %v", items)
	}

	// The setting and the Sunday-started membership survive a restart.
	h.restart()
	if got := h.settings().WeekStart; got != core.WeekStartSunday {
		t.Fatalf("settings week start after restart = %q, want sunday", got)
	}
	h.tt.Key(mui.Cmd, mui.Key3)
	if !h.tt.HasExactText("周日任务") || h.tt.HasExactText("下周日任务") {
		t.Errorf("week membership after restart is not Sunday-started; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestNewViewsEmptyStatesAndShortcuts(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()

	h.tt.Key(mui.Cmd, mui.Key3)
	if !h.tt.HasText("本周没有任务") {
		t.Errorf("This Week empty state missing; texts %q", h.tt.Texts())
	}
	h.tt.Key(mui.Cmd, mui.Key4)
	if !h.tt.HasText("本月没有任务") {
		t.Errorf("This Month empty state missing; texts %q", h.tt.Texts())
	}
	h.tt.Key(mui.Cmd, mui.Key5)
	if !h.tt.HasText("还没有计划到未来的任务") {
		t.Errorf("Upcoming empty state missing; texts %q", h.tt.Texts())
	}
	h.tt.Key(mui.Cmd, mui.Key6)
	if !h.tt.HasText("随时没有任务") {
		t.Errorf("Anytime empty state missing; texts %q", h.tt.Texts())
	}

	for _, item := range []struct{ view, empty string }{
		{"收件箱", "收件箱是空的"},
		{"本周", "本周没有任务"},
		{"本月", "本月没有任务"},
		{"未来", "还没有计划到未来的任务"},
		{"随时", "随时没有任务"},
	} {
		if err := h.tt.Click(item.view); err != nil {
			t.Fatalf("open %s from sidebar: %v", item.view, err)
		}
		if !h.tt.HasText(item.empty) {
			t.Errorf("after opening %s, texts %q do not contain %q", item.view, h.tt.Texts(), item.empty)
		}
	}
	h.noUntracked()
}
