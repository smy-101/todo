package ui_test

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
	appui "todo/ui"
)

// TestRenderScreenshots renders the window's pages with sample data in the
// light and the dark theme at the default and the minimum window size, and
// saves them as PNGs for a visual check. It runs only when TODO_UI_SHOTS_DIR
// names the directory to write to, so that a plain go test draws nothing:
//
//	TODO_UI_SHOTS_DIR=/tmp/todo-ui-shots go test -run TestRenderScreenshots -count=1 ./ui
//
// On Linux the Tester needs Pango and a CJK font for text to show; without
// them the pages render with their layout and colors and no glyphs.
func TestRenderScreenshots(t *testing.T) {
	dir := os.Getenv("TODO_UI_SHOTS_DIR")
	if dir == "" {
		t.Skip("TODO_UI_SHOTS_DIR not set: screenshots are drawn only on request")
	}
	h := newSampleHarness(t)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("make %s: %v", dir, err)
	}
	sizes := [][2]float32{{1060, 720}, {760, 480}}
	type page struct {
		name string
		open func(h *harness)
		// back undoes what open did, for the next page.
		back func(h *harness)
	}
	pages := []page{
		{"inbox", func(h *harness) { h.tt.Key(mui.Cmd, mui.Key1) }, nil},
		// The sidebar with the keyboard focus on its chosen item: the quiet
		// chosen look where mygo's own would fill the item with the accent.
		{"inbox-sidebar-focused", func(h *harness) {
			if err := h.tt.Focus("侧栏"); err != nil {
				t.Fatalf("focus the sidebar: %v", err)
			}
			h.tt.MoveTo(mui.Point{X: 1, Y: 300})
		}, nil},
		// The pointer over an item that is not chosen: the hover look.
		{"inbox-sidebar-hover", func(h *harness) {
			if err := h.tt.Hover("随时"); err != nil {
				t.Fatalf("hover: %v", err)
			}
		}, func(h *harness) { h.tt.MoveTo(mui.Point{X: 1, Y: 1}) }},
		{"inbox-selected", func(h *harness) {
			if err := h.tt.Click("回复张三的邮件"); err != nil {
				t.Fatalf("select: %v", err)
			}
			if err := h.tt.Hover("订机票"); err != nil {
				t.Fatalf("hover: %v", err)
			}
		}, func(h *harness) { h.tt.MoveTo(mui.Point{X: 1, Y: 1}) }},
		{"today", func(h *harness) { h.tt.Key(mui.Cmd, mui.Key2) }, nil},
		{"today-more-menu", func(h *harness) { h.openMore() }, func(h *harness) { h.tt.CloseMenu() }},
		{"week", func(h *harness) { h.tt.Key(mui.Cmd, mui.Key3) }, nil},
		{"month", func(h *harness) { h.tt.Key(mui.Cmd, mui.Key4) }, nil},
		{"upcoming", func(h *harness) { h.tt.Key(mui.Cmd, mui.Key5) }, nil},
		{"anytime", func(h *harness) { h.tt.Key(mui.Cmd, mui.Key6) }, nil},
		{"review", func(h *harness) { h.tt.Key(mui.Cmd, mui.Key1); click(t, h, "周回顾") }, nil},
		{"project", func(h *harness) { click(t, h, "个人网站改版") }, nil},
		{"goal", func(h *harness) { click(t, h, "今年跑 500 公里") }, nil},
		{"completed", func(h *harness) { h.tt.Key(mui.Cmd, mui.Key7) }, nil},
		{"trash", func(h *harness) { h.tt.Key(mui.Cmd, mui.Key1); click(t, h, "回收站") }, nil},
		{"custom-views", func(h *harness) { click(t, h, "自定义视图") }, func(h *harness) { click(t, h, "关闭") }},
		{"settings", func(h *harness) { h.tt.Key(mui.Cmd, mui.KeyComma) }, func(h *harness) { click(t, h, "关闭") }},
		{"shortcuts", func(h *harness) { h.tt.Key(mui.Shift, mui.KeySlash) }, func(h *harness) { click(t, h, "关闭") }},
		{"goal-form", func(h *harness) { click(t, h, "新建目标") }, func(h *harness) { click(t, h, "取消") }},
	}
	for _, size := range sizes {
		h.tt.Resize(size[0], size[1])
		for _, theme := range []string{"light", "dark"} {
			h.tt.SetDark(theme == "dark")
			for _, p := range pages {
				p.open(h)
				h.tt.Frame()
				savePNG(t, dir, p.name, size, theme, h.tt.Image())
				if p.back != nil {
					p.back(h)
				}
			}
			// The Quick Capture window in its own size.
			capture, err := appui.NewCapture(h.svc, func(core.Task) {}, func() {})
			if err != nil {
				t.Fatalf("new capture: %v", err)
			}
			tt := mui.NewTester(capture.View, 520, 108)
			tt.SetDark(theme == "dark")
			tt.Frame()
			savePNG(t, dir, "capture", [2]float32{520, 108}, theme, tt.Image())
			tt.Close()
		}
	}
}

// click clicks the element labeled or showing label, scrolling the sidebar
// to bring a sidebar item into view first when it is below the sidebar's
// visible end, as its last items are at the minimum window size, where the
// footer takes some of the height.
func click(t *testing.T, h *harness, label string) {
	t.Helper()
	if err := h.tt.Click(label); err != nil {
		h.tt.Scroll(mui.Point{X: 100, Y: 300}, 0, 200)
		if err := h.tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
		h.tt.Scroll(mui.Point{X: 100, Y: 300}, 0, -200)
		h.tt.MoveTo(mui.Point{X: 1, Y: 1})
	}
}

func savePNG(t *testing.T, dir, name string, size [2]float32, theme string, img *image.RGBA) {
	t.Helper()
	path := filepath.Join(dir, fmt.Sprintf("%s-%dx%d-%s.png", name, int(size[0]), int(size[1]), theme))
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create %s: %v", path, err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode %s: %v", path, err)
	}
	t.Logf("%s", path)
}

// newSampleHarness is a harness over a data directory filled like a real
// week: an Inbox with and without dates, some Overdue, Today, This Week,
// next week, a Project with Subtasks, a completed Project, two Goals with
// logs, a finished Task for the Weekly Review and a Trash with something
// in it.
func newSampleHarness(t *testing.T) *harness {
	t.Helper()
	h := newHarness(t)
	ctx := context.Background()
	create := func(title, planned, deadline, notes string) core.Task {
		t.Helper()
		task, err := h.svc.CreateTask(ctx, core.NewTask{Title: title, Notes: notes})
		if err != nil {
			t.Fatalf("create %q: %v", title, err)
		}
		patch := core.TaskPatch{}
		if planned != "" {
			patch.PlannedDate = &planned
		}
		if deadline != "" {
			patch.Deadline = &deadline
		}
		if planned != "" || deadline != "" {
			if _, err := h.svc.UpdateTask(ctx, task.ID, patch); err != nil {
				t.Fatalf("date %q: %v", title, err)
			}
		}
		return task
	}
	// Inbox: dateless, with a Deadline, one of each overdue.
	create("整理周报素材", "", "", "把本周的会议纪要和数据汇总到这里")
	reply := create("回复张三的邮件", "", "2026-12-28", "")
	h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: reply.ID}, "整理答复要点")
	h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: reply.ID}, "核对附件大小")
	create("订机票", "", "2026-12-20", "")
	done := create("买牛奶", "", "", "")
	// Today and This Week.
	create("写周报", "2026-12-29", "", "先列三件最重要的事\n再写数据部分")
	create("晨跑 5 km", "2026-12-28", "", "")
	create("复盘会议", "2026-12-29", "2026-12-27", "")
	review := create("整理会议纪要", "2026-12-29", "", "")
	// A dated Task's undated Subtask: in Anytime, where it names its parent.
	h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: review.ID}, "通知李四改期")
	create("准备分享", "2026-12-30", "", "讲 mygo 的列表虚拟化")
	create("体检预约", "2026-12-31", "", "")
	create("跨年聚餐", "2027-01-03", "", "")
	create("下周同步会", "2027-01-04", "", "")
	// Beyond This Month, where only Upcoming lists them.
	create("下周三去西湖", "2027-01-06", "", "")
	create("换护照", "2027-02-10", "", "")
	create("交材料", "2026-12-21", "", "")
	// A finished Task for the Weekly Review, and a completed one in the Inbox.
	h.now = time.Date(2026, 12, 28, 18, 0, 0, 0, time.UTC)
	stretched := create("晨间拉伸", "2026-12-28", "", "")
	for _, task := range []core.Task{stretched, done} {
		if _, err := h.svc.CompleteTask(ctx, task.ID); err != nil {
			t.Fatalf("complete %q: %v", task.Title, err)
		}
	}
	h.now = time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	// A Project with Subtasks and a Deadline, assigned to a Goal.
	site := h.createProject("个人网站改版")
	h.setProjectDeadline(site.ID, "2027-01-15")
	wire := h.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: site.ID}, "画线框图")
	h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: wire.ID}, "收集参考站点")
	h.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: site.ID}, "选配色")
	h.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: site.ID}, "写第一版文案")
	running := h.createGoal(core.NewGoal{Title: "今年跑 500 公里", TargetMonth: "2026-12", TargetValue: goalTarget(500), Unit: "km", CheckinCadence: core.CheckinMonthly})
	h.createGoal(core.NewGoal{Title: "读 24 本书", TargetMonth: "2027-06", CheckinCadence: core.CheckinQuarterly})
	if _, err := h.svc.UpdateProject(ctx, site.ID, core.ProjectPatch{GoalID: &running.ID}); err != nil {
		t.Fatalf("assign project to goal: %v", err)
	}
	for _, text := range []string{"+5", "跑了 10 km", "+3"} {
		if _, err := h.svc.LogGoalText(ctx, running.ID, text); err != nil {
			t.Fatalf("log %q: %v", text, err)
		}
	}
	old := h.createProject("旧电脑清理")
	h.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: old.ID}, "备份硬盘")
	if _, err := h.svc.CompleteProject(ctx, old.ID); err != nil {
		t.Fatalf("complete project: %v", err)
	}
	// The Trash: a Task and a Project.
	trashed := create("过期任务", "2026-12-01", "", "")
	if _, err := h.svc.DeleteTask(ctx, trashed.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	abandoned := h.createProject("废弃项目")
	if _, err := h.svc.DeleteProject(ctx, abandoned.ID); err != nil {
		t.Fatalf("delete project: %v", err)
	}
	// An Attachment on the Task the screenshots select, so the details
	// show one.
	src := writeTestFile(t, t.TempDir(), "邮件要点.md", "- 周五前给答复\n- 抄送李四")
	mail, _ := h.taskByTitle("回复张三的邮件")
	if _, err := h.svc.AddAttachment(ctx, mail.ID, core.NewAttachment{Path: src}); err != nil {
		t.Fatalf("add attachment: %v", err)
	}
	// The screenshots show every View in the sidebar, not just the default
	// three, so the sample data of each View is reachable from it.
	if _, err := h.svc.SetSidebarViews(ctx, allViewIDs); err != nil {
		t.Fatalf("set sidebar views: %v", err)
	}
	h.restart()
	return h
}
