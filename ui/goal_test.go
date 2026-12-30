package ui_test

import (
	"context"
	"math"
	"slices"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

func goalTarget(v float64) *float64 { return &v }

func (h *harness) createGoal(in core.NewGoal) core.Goal {
	h.t.Helper()
	if in.Title == "" {
		in.Title = "目标"
	}
	if in.TargetMonth == "" {
		in.TargetMonth = "2026-12"
	}
	goal, err := h.svc.CreateGoal(context.Background(), in)
	if err != nil {
		h.t.Fatalf("create goal %q: %v", in.Title, err)
	}
	return goal
}

func (h *harness) goals() []core.Goal {
	h.t.Helper()
	goals, err := h.svc.Goals(context.Background())
	if err != nil {
		h.t.Fatalf("goals: %v", err)
	}
	return goals
}

func (h *harness) archivedGoals() []core.Goal {
	h.t.Helper()
	goals, err := h.svc.ArchivedGoals(context.Background())
	if err != nil {
		h.t.Fatalf("archived goals: %v", err)
	}
	return goals
}

func (h *harness) goalLogs(goalID string) []core.GoalLog {
	h.t.Helper()
	logs, err := h.svc.GoalLogs(context.Background(), goalID)
	if err != nil {
		h.t.Fatalf("goal logs: %v", err)
	}
	return logs
}

func (h *harness) progress(goalID string) core.GoalProgress {
	h.t.Helper()
	progress, err := h.svc.GoalProgress(context.Background(), goalID)
	if err != nil {
		h.t.Fatalf("goal progress: %v", err)
	}
	return progress
}

func progressNow(t *testing.T, tt *mui.Tester, label string) float64 {
	t.Helper()
	info, ok := tt.AccessByRole(mui.RoleProgress, label)
	if !ok {
		t.Fatalf("progress bar %q not found; texts %q", label, tt.Texts())
	}
	return info.Now
}

func near(a, b float64) bool {
	return math.Abs(a-b) < 0.005
}

func TestSidebarCreatesEditsAndArchivesGoals(t *testing.T) {
	h := newHarness(t)

	if err := h.tt.Click("新建目标"); err != nil {
		t.Fatalf("click new goal action: %v", err)
	}
	if !h.tt.Focused("目标标题") {
		t.Fatalf("new goal title input not focused; texts %q", h.tt.Texts())
	}
	h.tt.Type("今年跑 500 公里")
	if err := h.tt.Click("目标年月"); err != nil {
		t.Fatalf("focus target month: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("2026-12")
	if err := h.tt.Click("目标值"); err != nil {
		t.Fatalf("focus target value: %v", err)
	}
	h.tt.Type("500")
	if err := h.tt.Click("单位"); err != nil {
		t.Fatalf("focus unit: %v", err)
	}
	h.tt.Type("km")
	if err := h.tt.Click("保存"); err != nil {
		t.Fatalf("save new goal: %v", err)
	}

	goals := h.goals()
	if len(goals) != 1 {
		t.Fatalf("goals after create = %+v, want 1", goals)
	}
	goal := goals[0]
	if goal.Title != "今年跑 500 公里" || goal.TargetMonth != "2026-12" || goal.Unit != "km" ||
		goal.TargetValue == nil || *goal.TargetValue != 500 || goal.CheckinCadence != core.CheckinMonthly {
		t.Fatalf("created goal = %+v", goal)
	}
	for _, want := range []string{
		"今年跑 500 公里",
		"目标年月：2026-12 · Check-in：每月",
		"进度：0 / 500 km（0%）",
		"子项完成：0/0（0%）",
		"记录历史",
	} {
		if !h.tt.HasText(want) {
			t.Errorf("goal view missing %q; texts %q", want, h.tt.Texts())
		}
	}

	// Right-click the sidebar goal and edit every field.
	if err := h.tt.RightClick("今年跑 500 公里"); err != nil {
		t.Fatalf("right-click goal: %v", err)
	}
	if menu := h.tt.Menu(); !slices.Contains(menu, "编辑") || !slices.Contains(menu, "归档") {
		t.Fatalf("goal menu = %v, want edit/archive", menu)
	}
	if err := h.tt.ChooseMenuItem("编辑"); err != nil {
		t.Fatalf("choose edit: %v", err)
	}
	if err := h.tt.Click("目标标题"); err != nil {
		t.Fatalf("focus title in edit dialog: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("今年跑 600 公里")
	if err := h.tt.Click("目标年月"); err != nil {
		t.Fatalf("focus target month in edit dialog: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("2027-03")
	if err := h.tt.Click("目标值"); err != nil {
		t.Fatalf("focus target value in edit dialog: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("600")
	if err := h.tt.Click("单位"); err != nil {
		t.Fatalf("focus unit in edit dialog: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("公里")
	if err := h.tt.Click("Check-in 节奏"); err != nil {
		t.Fatalf("open cadence select: %v", err)
	}
	if err := h.tt.Click("每季"); err != nil {
		t.Fatalf("choose quarterly cadence: %v", err)
	}
	if err := h.tt.Click("保存"); err != nil {
		t.Fatalf("save edited goal: %v", err)
	}
	goals = h.goals()
	if len(goals) != 1 {
		t.Fatalf("goals after edit = %+v, want 1", goals)
	}
	edited := goals[0]
	if edited.ID != goal.ID || edited.Title != "今年跑 600 公里" || edited.TargetMonth != "2027-03" ||
		edited.Unit != "公里" || edited.TargetValue == nil || *edited.TargetValue != 600 ||
		edited.CheckinCadence != core.CheckinQuarterly {
		t.Fatalf("edited goal = %+v", edited)
	}
	for _, want := range []string{
		"今年跑 600 公里",
		"目标年月：2027-03 · Check-in：每季",
		"进度：0 / 600 公里（0%）",
	} {
		if !h.tt.HasText(want) {
			t.Errorf("goal view after edit missing %q; texts %q", want, h.tt.Texts())
		}
	}

	// Archiving removes the goal from the active list and shows it under the
	// archived group.
	if err := h.tt.RightClick("今年跑 600 公里"); err != nil {
		t.Fatalf("right-click goal to archive: %v", err)
	}
	if err := h.tt.ChooseMenuItem("归档"); err != nil {
		t.Fatalf("choose archive: %v", err)
	}
	if got := h.goals(); len(got) != 0 {
		t.Fatalf("active goals after archive = %+v, want none", got)
	}
	if got := h.archivedGoals(); len(got) != 1 || got[0].ID != goal.ID {
		t.Fatalf("archived goals after archive = %+v, want %s", got, goal.ID)
	}
	if h.tt.HasText("今年跑 600 公里") {
		t.Errorf("archived goal still shown in active view; texts %q", h.tt.Texts())
	}
	if !h.tt.HasText("已归档目标") {
		t.Fatalf("archived goals group missing; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("已归档目标"); err != nil {
		t.Fatalf("expand archived goals: %v", err)
	}
	if !h.tt.HasText("今年跑 600 公里") {
		t.Fatalf("archived goal not shown after expanding group; texts %q", h.tt.Texts())
	}

	// Reopening the app keeps the archive.
	h.restart()
	if h.tt.HasText("今年跑 600 公里") {
		t.Errorf("archived goal shown in active list after restart; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("已归档目标"); err != nil {
		t.Fatalf("expand archived goals after restart: %v", err)
	}
	if !h.tt.HasText("今年跑 600 公里") {
		t.Fatalf("archived goal missing after restart; texts %q", h.tt.Texts())
	}
	if err := h.tt.RightClick("今年跑 600 公里"); err != nil {
		t.Fatalf("right-click archived goal: %v", err)
	}
	if err := h.tt.ChooseMenuItem("取消归档"); err != nil {
		t.Fatalf("choose unarchive: %v", err)
	}
	if got := h.goals(); len(got) != 1 || got[0].ID != goal.ID {
		t.Fatalf("active goals after unarchive = %+v, want %s", got, goal.ID)
	}
	h.noUntracked()
}

func TestGoalProgressBarUpdatesOnQuickLogAndNegativeValues(t *testing.T) {
	h := newHarness(t)
	goal := h.createGoal(core.NewGoal{
		Title:       "今年跑 10 公里",
		TargetMonth: "2026-12",
		TargetValue: goalTarget(10),
		Unit:        "km",
	})
	h.restart()

	if err := h.tt.Click("今年跑 10 公里"); err != nil {
		t.Fatalf("open goal view: %v", err)
	}
	if got := progressNow(t, h.tt, "目标进度"); !near(got, 0) {
		t.Errorf("initial progress bar = %v, want 0", got)
	}
	if !h.tt.HasText("进度：0 / 10 km（0%）") || !h.tt.HasText("暂无记录") {
		t.Errorf("initial goal detail texts = %q", h.tt.Texts())
	}

	// "+5" records 5 without a note and fills the bar halfway.
	if err := h.tt.Click("记一笔"); err != nil {
		t.Fatalf("focus quick log input: %v", err)
	}
	h.tt.Type("+5")
	h.tt.Key(0, mui.KeyEnter)
	if got := progressNow(t, h.tt, "目标进度"); !near(got, 0.5) {
		t.Errorf("progress bar after +5 = %v, want 0.5", got)
	}
	if !h.tt.HasText("进度：5 / 10 km（50%）") || !h.tt.HasText("+5 km") {
		t.Errorf("goal detail after +5 texts = %q", h.tt.Texts())
	}

	// "跑了 5 km" parses the number and keeps the whole line as the note.
	if err := h.tt.Click("记一笔"); err != nil {
		t.Fatalf("focus quick log input again: %v", err)
	}
	h.tt.Type("跑了 5 km")
	if err := h.tt.Click("记录目标进度"); err != nil {
		t.Fatalf("click record button: %v", err)
	}
	if got := progressNow(t, h.tt, "目标进度"); !near(got, 1) {
		t.Errorf("progress bar after second log = %v, want 1", got)
	}
	if !h.tt.HasText("进度：10 / 10 km（100%）") || !h.tt.HasText("+5 km 跑了 5 km") {
		t.Errorf("goal detail after second log texts = %q", h.tt.Texts())
	}

	// A negative increment subtracts from the sum.
	if err := h.tt.Click("记一笔"); err != nil {
		t.Fatalf("focus quick log input for negative: %v", err)
	}
	h.tt.Type("-3")
	h.tt.Key(0, mui.KeyEnter)
	if got := progressNow(t, h.tt, "目标进度"); !near(got, 0.7) {
		t.Errorf("progress bar after -3 = %v, want 0.7", got)
	}
	if !h.tt.HasText("进度：7 / 10 km（70%）") || !h.tt.HasText("-3 km") {
		t.Errorf("goal detail after negative log texts = %q", h.tt.Texts())
	}
	if got := h.progress(goal.ID); !near(got.Sum, 7) || got.LogCount != 3 {
		t.Errorf("core progress = %+v, want sum 7 and 3 logs", got)
	}

	// Changing the target value rescales the same sum.
	if err := h.tt.RightClick("今年跑 10 公里"); err != nil {
		t.Fatalf("right-click goal to edit target: %v", err)
	}
	if err := h.tt.ChooseMenuItem("编辑"); err != nil {
		t.Fatalf("choose edit: %v", err)
	}
	if err := h.tt.Click("目标值"); err != nil {
		t.Fatalf("focus target value: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("20")
	if err := h.tt.Click("保存"); err != nil {
		t.Fatalf("save target change: %v", err)
	}
	if got := progressNow(t, h.tt, "目标进度"); !near(got, 0.35) {
		t.Errorf("progress bar after target change = %v, want 0.35", got)
	}
	if !h.tt.HasText("进度：7 / 20 km（35%）") {
		t.Errorf("goal detail after target change texts = %q", h.tt.Texts())
	}
	h.noUntracked()

	// The logs and progress persist across a restart.
	h.restart()
	if err := h.tt.Click("今年跑 10 公里"); err != nil {
		t.Fatalf("open goal view after restart: %v", err)
	}
	if !h.tt.HasText("进度：7 / 20 km（35%）") {
		t.Errorf("goal detail after restart texts = %q", h.tt.Texts())
	}
}

func TestGoalLogHistoryOrdersAndDeletesRecords(t *testing.T) {
	h := newHarness(t)
	goal := h.createGoal(core.NewGoal{
		Title:       "今年跑 10 公里",
		TargetMonth: "2026-12",
		TargetValue: goalTarget(10),
		Unit:        "km",
	})
	if _, err := h.svc.AddGoalLog(context.Background(), goal.ID, 5, "跑了 5 km"); err != nil {
		t.Fatalf("add first log: %v", err)
	}
	h.now = h.now.Add(time.Minute)
	if _, err := h.svc.AddGoalLog(context.Background(), goal.ID, -2, "休息"); err != nil {
		t.Fatalf("add negative log: %v", err)
	}
	h.now = h.now.Add(time.Minute)
	if _, err := h.svc.AddGoalLog(context.Background(), goal.ID, 3, ""); err != nil {
		t.Fatalf("add third log: %v", err)
	}
	h.restart()

	if err := h.tt.Click("今年跑 10 公里"); err != nil {
		t.Fatalf("open goal view: %v", err)
	}
	for _, want := range []string{"+5 km 跑了 5 km", "-2 km 休息", "+3 km"} {
		if !h.tt.HasText(want) {
			t.Errorf("history missing %q; texts %q", want, h.tt.Texts())
		}
	}
	if !(h.top("+3 km") < h.top("-2 km 休息") && h.top("-2 km 休息") < h.top("+5 km 跑了 5 km")) {
		t.Errorf("history not ordered newest first: Y +3=%v -2=%v +5=%v",
			h.top("+3 km"), h.top("-2 km 休息"), h.top("+5 km 跑了 5 km"))
	}
	if got := progressNow(t, h.tt, "目标进度"); !near(got, 0.6) {
		t.Errorf("progress before delete = %v, want 0.6", got)
	}

	if err := h.tt.Click("删除记录：-2 km 休息"); err != nil {
		t.Fatalf("delete negative record: %v", err)
	}
	if h.tt.HasText("-2 km 休息") {
		t.Errorf("deleted record still shown; texts %q", h.tt.Texts())
	}
	if got := progressNow(t, h.tt, "目标进度"); !near(got, 0.8) {
		t.Errorf("progress after deleting -2 = %v, want 0.8", got)
	}
	if !h.tt.HasText("进度：8 / 10 km（80%）") {
		t.Errorf("goal detail after delete texts = %q", h.tt.Texts())
	}
	logs := h.goalLogs(goal.ID)
	if len(logs) != 2 {
		t.Fatalf("core logs after delete = %+v, want 2", logs)
	}
	for _, log := range logs {
		if log.Value == -2 {
			t.Errorf("deleted log still returned by core: %+v", log)
		}
	}
	h.noUntracked()

	h.restart()
	if err := h.tt.Click("今年跑 10 公里"); err != nil {
		t.Fatalf("open goal view after restart: %v", err)
	}
	if !h.tt.HasText("进度：8 / 10 km（80%）") || h.tt.HasText("-2 km 休息") {
		t.Errorf("goal detail after restart texts = %q", h.tt.Texts())
	}
}

func TestGoalChildrenProgressWithProjectAndTaskAssignment(t *testing.T) {
	h := newHarness(t)
	goal := h.createGoal(core.NewGoal{
		Title:       "今年读书",
		TargetMonth: "2026-12",
		TargetValue: goalTarget(12),
		Unit:        "本",
	})
	task := h.createTaskIn(core.TaskParent{}, "读第一本")
	h.restart()

	if err := h.tt.Click("今年读书"); err != nil {
		t.Fatalf("open goal view: %v", err)
	}
	if !h.tt.HasText("子项完成：0/0（0%）") {
		t.Errorf("empty goal child progress missing; texts %q", h.tt.Texts())
	}

	// Assign the Inbox Task to the Goal from the details panel.
	if err := h.tt.Click("收件箱"); err != nil {
		t.Fatalf("open Inbox: %v", err)
	}
	if err := h.tt.Click("读第一本"); err != nil {
		t.Fatalf("select task: %v", err)
	}
	if err := h.tt.Click("所属目标"); err != nil {
		t.Fatalf("open goal selector: %v", err)
	}
	if err := h.tt.Click("今年读书"); err != nil {
		t.Fatalf("choose goal in selector: %v", err)
	}
	stored := h.stored(task.ID)
	if stored.ParentType != core.ParentGoal || stored.ParentID != goal.ID {
		t.Fatalf("task parent after goal assignment = %s/%s, want goal/%s", stored.ParentType, stored.ParentID, goal.ID)
	}
	if got := titles(h.inbox()); len(got) != 0 {
		t.Errorf("inbox after assigning task to goal = %v, want empty", got)
	}

	if err := h.tt.Click("今年读书"); err != nil {
		t.Fatalf("open goal view after assignment: %v", err)
	}
	if !h.tt.HasText("读第一本") {
		t.Fatalf("goal task not listed in goal view; texts %q", h.tt.Texts())
	}
	if !h.tt.HasText("子项完成：0/1（0%）") {
		t.Errorf("goal child progress after task assignment texts = %q", h.tt.Texts())
	}
	if got := progressNow(t, h.tt, "子项进度"); !near(got, 0) {
		t.Errorf("child progress bar = %v, want 0", got)
	}

	// Completing the child Task updates the ratio and the bar.
	if err := h.tt.Click("读第一本"); err != nil {
		t.Fatalf("select goal task: %v", err)
	}
	h.tt.Key(0, mui.KeySpace)
	if !h.tt.HasText("子项完成：1/1（100%）") {
		t.Errorf("goal child progress after completing task texts = %q", h.tt.Texts())
	}
	if got := progressNow(t, h.tt, "子项进度"); !near(got, 1) {
		t.Errorf("child progress bar after completing task = %v, want 1", got)
	}

	// Create a Project from the sidebar and assign it to the Goal.
	if err := h.tt.Click("新建项目"); err != nil {
		t.Fatalf("new project action: %v", err)
	}
	h.tt.Type("读书计划")
	h.tt.Key(0, mui.KeyEnter)
	if got := projectNames(h.projects()); !slices.Equal(got, []string{"读书计划"}) {
		t.Fatalf("projects = %v, want 读书计划", got)
	}
	if err := h.tt.Click("读书计划"); err != nil {
		t.Fatalf("open project view: %v", err)
	}
	if err := h.tt.Click("项目所属目标"); err != nil {
		t.Fatalf("open project goal selector: %v", err)
	}
	if err := h.tt.Click("今年读书"); err != nil {
		t.Fatalf("choose goal for project: %v", err)
	}
	projects := h.projects()
	if len(projects) != 1 || projects[0].GoalID != goal.ID {
		t.Fatalf("project goal after assignment = %+v, want %s", projects, goal.ID)
	}

	if err := h.tt.Click("今年读书"); err != nil {
		t.Fatalf("open goal view after project assignment: %v", err)
	}
	if !h.tt.HasText("子项完成：1/2（50%）") {
		t.Errorf("goal child progress after project assignment texts = %q", h.tt.Texts())
	}
	if !h.tt.HasText("所属项目") {
		t.Errorf("goal detail missing related projects; texts %q", h.tt.Texts())
	}
	if _, ok := h.tt.Find("打开项目：读书计划"); !ok {
		t.Errorf("goal related project button missing; texts %q", h.tt.Texts())
	}
	if got := progressNow(t, h.tt, "子项进度"); !near(got, 0.5) {
		t.Errorf("child progress bar with project = %v, want 0.5", got)
	}

	// Moving the Task out of the Goal (无目标) updates the ratio again.
	if err := h.tt.Click("读第一本"); err != nil {
		t.Fatalf("select task in goal view: %v", err)
	}
	if err := h.tt.Click("所属目标"); err != nil {
		t.Fatalf("open goal selector to unassign: %v", err)
	}
	if err := h.tt.Click("无目标"); err != nil {
		t.Fatalf("choose no goal: %v", err)
	}
	if stored := h.stored(task.ID); stored.ParentType != "" || stored.ParentID != "" {
		t.Errorf("task parent after unassign = %s/%s, want root", stored.ParentType, stored.ParentID)
	}
	// The completion toast still names the Task until it goes.
	h.toastGone()
	if h.tt.HasText("读第一本") {
		t.Errorf("moved-out task still shown in goal view; texts %q", h.tt.Texts())
	}
	if !h.tt.HasText("子项完成：0/1（0%）") {
		t.Errorf("goal child progress after moving task out texts = %q", h.tt.Texts())
	}
	if got := h.progress(goal.ID); got.TotalChildren != 1 || got.TaskTotal != 0 || got.ProjectTotal != 1 {
		t.Errorf("core progress after moving task out = %+v, want only the project child", got)
	}

	// Completing the Project completes the Goal's remaining child item.
	if err := h.tt.RightClick("读书计划"); err != nil {
		t.Fatalf("right-click project to complete: %v", err)
	}
	if err := h.tt.ChooseMenuItem("完成项目"); err != nil {
		t.Fatalf("choose complete project: %v", err)
	}
	if !h.tt.HasText("子项完成：1/1（100%）") {
		t.Errorf("goal child progress after completing project texts = %q", h.tt.Texts())
	}
	if got := progressNow(t, h.tt, "子项进度"); !near(got, 1) {
		t.Errorf("child progress bar after completing project = %v, want 1", got)
	}
	h.noUntracked()
}

func TestGoalExpiredMarkerWithFixedClock(t *testing.T) {
	h := newHarness(t) // 2026-12-29
	past := h.createGoal(core.NewGoal{Title: "上个月目标", TargetMonth: "2026-11"})
	current := h.createGoal(core.NewGoal{Title: "本月目标", TargetMonth: "2026-12"})
	h.restart()

	if !h.svc.GoalExpired(past) {
		t.Fatal("core reports past goal as not expired")
	}
	if h.svc.GoalExpired(current) {
		t.Fatal("core reports current-month goal as expired")
	}
	// Only the past goal is marked in the sidebar.
	if got := exactCount(h.tt, "已过期"); got != 1 {
		t.Errorf("expired markers in sidebar = %d, want 1; texts %q", got, h.tt.Texts())
	}
	if err := h.tt.Click("上个月目标"); err != nil {
		t.Fatalf("open expired goal: %v", err)
	}
	if !h.tt.HasText("目标年月：2026-11 · Check-in：每月") {
		t.Errorf("expired goal detail missing; texts %q", h.tt.Texts())
	}
	if got := exactCount(h.tt, "已过期"); got != 2 {
		t.Errorf("expired markers with goal detail open = %d, want sidebar + detail; texts %q", got, h.tt.Texts())
	}
	// The expired Goal is still active: not completed or deleted.
	if got := h.goals(); len(got) != 2 {
		t.Errorf("active goals = %+v, want both still active", got)
	}
	if got := h.archivedGoals(); len(got) != 0 {
		t.Errorf("archived goals = %+v, want none", got)
	}

	// The current-month goal is not marked expired in its detail.
	if err := h.tt.Click("本月目标"); err != nil {
		t.Fatalf("open current goal: %v", err)
	}
	if !h.tt.HasText("目标年月：2026-12 · Check-in：每月") {
		t.Errorf("current goal detail missing; texts %q", h.tt.Texts())
	}
	if got := exactCount(h.tt, "已过期"); got != 1 {
		t.Errorf("expired markers with current goal open = %d, want only sidebar past goal", got)
	}
	h.noUntracked()
}

func TestGoalCheckInDueMarkerClearedByGoalLog(t *testing.T) {
	h := newHarness(t) // 2026-12-29 09:00 UTC
	goal := h.createGoal(core.NewGoal{
		Title:          "月度目标",
		TargetMonth:    "2027-12",
		TargetValue:    goalTarget(10),
		CheckinCadence: core.CheckinMonthly,
	})
	h.restart()
	if h.tt.HasText("待 Check-in") {
		t.Errorf("fresh goal marked due; texts %q", h.tt.Texts())
	}

	// One month later the Check-in is due and marked in sidebar and detail.
	h.now = time.Date(2027, 1, 29, 9, 0, 0, 0, time.UTC)
	h.restart()
	if got := exactCount(h.tt, "待 Check-in"); got != 1 {
		t.Errorf("due markers in sidebar = %d, want 1; texts %q", got, h.tt.Texts())
	}
	due, err := h.svc.DueCheckIns(context.Background())
	if err != nil || len(due) != 1 || due[0].ID != goal.ID {
		t.Fatalf("DueCheckIns = %+v, err %v, want goal %s", due, err, goal.ID)
	}
	if err := h.tt.Click("月度目标"); err != nil {
		t.Fatalf("open due goal: %v", err)
	}
	if got := exactCount(h.tt, "待 Check-in"); got != 2 {
		t.Errorf("due markers with goal detail open = %d, want sidebar + detail; texts %q", got, h.tt.Texts())
	}

	// Recording a Goal Log counts as a Check-in and clears the due marker.
	if err := h.tt.Click("记一笔"); err != nil {
		t.Fatalf("focus quick log input: %v", err)
	}
	h.tt.Type("+1")
	h.tt.Key(0, mui.KeyEnter)
	if got := exactCount(h.tt, "待 Check-in"); got != 0 {
		t.Errorf("due markers after Goal Log = %d, want 0; texts %q", got, h.tt.Texts())
	}
	due, err = h.svc.DueCheckIns(context.Background())
	if err != nil || len(due) != 0 {
		t.Errorf("DueCheckIns after Goal Log = %+v, err %v, want none", due, err)
	}
	checked, err := h.svc.Goals(context.Background())
	if err != nil || len(checked) != 1 || checked[0].LastCheckinAt == nil {
		t.Errorf("goal after log = %+v, err %v, want last_checkin_at stamped", checked, err)
	}
	h.noUntracked()
}
