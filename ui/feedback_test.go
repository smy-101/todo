package ui_test

import (
	"testing"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

func TestCustomViewsDialogAddsRemovesAndPersists(t *testing.T) {
	h := newHarness(t)

	// Only Inbox, Today and Upcoming show by default.
	for _, label := range []string{"收件箱", "今天", "未来"} {
		if _, ok := h.tt.Find(label); !ok {
			t.Errorf("default sidebar is missing %q; texts %q", label, h.tt.Texts())
		}
	}
	if h.tt.HasText("本周") {
		t.Fatalf("本周 is in the sidebar before it was added; texts %q", h.tt.Texts())
	}

	// Add 本周 from the dialog.
	if err := h.tt.Click("自定义视图"); err != nil {
		t.Fatalf("open 自定义视图: %v", err)
	}
	for _, label := range []string{"收件箱", "今天", "本周", "本月", "未来", "随时", "周回顾", "已完成", "回收站"} {
		if info, ok := h.tt.AccessByRole(mui.RoleCheckBox, label); !ok {
			t.Errorf("dialog has no check box for %q; texts %q", label, h.tt.Texts())
		} else if label == "本周" && info.Checked {
			t.Errorf("本周 check box is checked before adding it")
		}
	}
	if err := h.tt.Click("本周"); err != nil {
		t.Fatalf("add 本周: %v", err)
	}
	if err := h.tt.Click("关闭"); err != nil {
		t.Fatalf("close 自定义视图: %v", err)
	}
	if got := h.settings().SidebarViews; !slicesEqual(got, []string{"inbox", "today", "week", "upcoming"}) {
		t.Fatalf("stored sidebar views = %v, want inbox,today,week,upcoming", got)
	}
	if err := h.tt.Click("本周"); err != nil {
		t.Fatalf("open 本周 from the sidebar: %v", err)
	}
	if !h.tt.HasText("本周没有任务") {
		t.Errorf("本周 view did not open; texts %q", h.tt.Texts())
	}

	// Removing the View shown moves to the first one left.
	if err := h.tt.Click("自定义视图"); err != nil {
		t.Fatalf("open 自定义视图 again: %v", err)
	}
	if err := h.tt.Click("本周"); err != nil {
		t.Fatalf("remove 本周: %v", err)
	}
	if err := h.tt.Click("关闭"); err != nil {
		t.Fatalf("close 自定义视图: %v", err)
	}
	if !h.tt.HasText("收件箱是空的") {
		t.Errorf("removing the chosen View did not move to the sidebar's first View; texts %q", h.tt.Texts())
	}
	h.restart()
	if h.tt.HasText("本周") {
		t.Errorf("removed View came back after restart; texts %q", h.tt.Texts())
	}

	// The last View cannot be unchecked: the box goes back and a toast says so.
	if err := h.tt.Click("自定义视图"); err != nil {
		t.Fatalf("open 自定义视图 for the last-view check: %v", err)
	}
	for _, label := range []string{"收件箱", "今天"} {
		if err := h.tt.Click(label); err != nil {
			t.Fatalf("remove %s: %v", label, err)
		}
	}
	if err := h.tt.Click("未来"); err != nil {
		t.Fatalf("try to remove the last View: %v", err)
	}
	if !h.tt.HasExactText("至少保留一个视图") {
		t.Errorf("toast for the last View missing; texts %q", h.tt.Texts())
	}
	if info, ok := h.tt.AccessByRole(mui.RoleCheckBox, "未来"); !ok || !info.Checked {
		t.Errorf("未来 check box = %+v, %v; want checked back", info, ok)
	}
	if err := h.tt.Click("关闭"); err != nil {
		t.Fatalf("close 自定义视图: %v", err)
	}
	h.noUntracked()
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestTaskRowControlsLineUpAndKeepLeftSpaceTight holds the row's check box,
// fold and drag handle to one line inside 24 by 24 hit boxes, with the title
// starting right after the check box on a leaf row and the drag handle at
// the row's end, so no empty control slots or handles sit before the title.
func TestTaskRowControlsLineUpAndDoNotOverlap(t *testing.T) {
	h := newHarness(t)
	parent := h.addTask("整理照片")
	h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: parent.ID}, "挑出模糊的")
	h.addTask("买牛奶")
	h.restart()

	check, ok := h.tt.Find("完成：整理照片")
	if !ok {
		t.Fatalf("check box not found; texts %q", h.tt.Texts())
	}
	fold, ok := h.tt.Find("折叠：整理照片")
	if !ok {
		t.Fatalf("fold toggle not found; texts %q", h.tt.Texts())
	}
	drag, ok := h.tt.Find("拖动：整理照片")
	if !ok {
		t.Fatalf("drag handle not found; texts %q", h.tt.Texts())
	}
	leafCheck, ok := h.tt.Find("完成：买牛奶")
	if !ok {
		t.Fatalf("leaf check box not found; texts %q", h.tt.Texts())
	}
	parentTitle := h.titleBounds("整理照片")
	leafTitle := h.titleBounds("买牛奶")
	if !(check.X < fold.X && fold.X < parentTitle.X) {
		t.Errorf("control X = check %v, fold %v, title %v; want check, fold, title left to right", check.X, fold.X, parentTitle.X)
	}
	if check.X+check.W > fold.X+0.5 {
		t.Errorf("check box right %v overlaps fold left %v", check.X+check.W, fold.X)
	}
	if fold.X+fold.W > parentTitle.X+0.5 {
		t.Errorf("fold right %v overlaps the title left %v", fold.X+fold.W, parentTitle.X)
	}
	if !(drag.X > leafTitle.X) || !(drag.X > parentTitle.X) {
		t.Errorf("drag handle X = %v, want at the row's end after the titles (leaf %v, parent %v)", drag.X, leafTitle.X, parentTitle.X)
	}
	for name, r := range map[string]mui.Rect{"drag": drag, "check": check, "fold": fold} {
		if r.W < 23.5 || r.H < 23.5 {
			t.Errorf("%s hit box = %vx%v, want at least 24x24", name, r.W, r.H)
		}
		center := r.Y + r.H/2
		if other := check.Y + check.H/2; center-other > 0.5 || other-center > 0.5 {
			t.Errorf("%s center Y = %v, check center Y = %v; want one line", name, center, other)
		}
	}
	// A leaf keeps the same check box column and starts its title right after
	// the check box, with no empty fold or drag slot before it.
	if leafCheck.X != check.X {
		t.Errorf("leaf check X = %v, want the same column as the parent's %v", leafCheck.X, check.X)
	}
	if gap := leafTitle.X - (leafCheck.X + leafCheck.W); gap < 0 || gap > 12 {
		t.Errorf("leaf title starts %v after its check box, want no more than 12 DIPs of space", gap)
	}
	if leafTitle.X >= parentTitle.X {
		t.Errorf("leaf title X = %v, want before the parent's folded title %v (no placeholder before a leaf title)", leafTitle.X, parentTitle.X)
	}
	h.noUntracked()
}

// titleBounds returns the box of the text a Task row shows for title.
func (h *harness) titleBounds(title string) mui.Rect {
	h.t.Helper()
	for _, info := range h.tt.AccessAll() {
		if info.Role == mui.RoleText && info.Name == title {
			return info.Bounds
		}
	}
	h.t.Fatalf("no title text %q; texts %q", title, h.tt.Texts())
	return mui.Rect{}
}

// TestInlineDraftRowSitsAboveListAndEmptyStateStaysOutOfTheRows: the draft
// row opens right under the page header, above the list, and the empty state
// goes away once a Task exists, so neither can overlap the first Task row.
func TestInlineDraftRowSitsAboveListAndEmptyStateStaysOutOfTheRows(t *testing.T) {
	h := newHarness(t)
	h.addTask("受打击啊")
	h.addTask("测试任务")
	h.restart()

	h.tt.Key(0, mui.KeyEnter)
	draft, ok := h.tt.Find("新任务标题")
	if !ok {
		t.Fatalf("inline draft is not shown; texts %q", h.tt.Texts())
	}
	first, ok := h.tt.Find("受打击啊")
	if !ok {
		t.Fatalf("first Task row is not shown; texts %q", h.tt.Texts())
	}
	if draft.Y+draft.H > first.Y+0.5 {
		t.Errorf("draft row bottom %v overlaps the first Task row top %v (draft %v, row %v)", draft.Y+draft.H, first.Y, draft, first)
	}
	if draft.Y >= first.Y {
		t.Errorf("draft row Y = %v, want above the first Task row Y = %v", draft.Y, first.Y)
	}
	if h.tt.HasText("收件箱是空的") {
		t.Errorf("empty state shows while the draft row is open; texts %q", h.tt.Texts())
	}
	h.tt.Key(0, mui.KeyEscape)

	// With a Task in the list, the empty state's hint and button are gone, so
	// nothing from them lies over the first row.
	if h.tt.HasText("收件箱是空的") {
		t.Errorf("empty state shows with Tasks in the list; texts %q", h.tt.Texts())
	}
	if got := exactCount(h.tt, "新建任务"); got != 1 {
		t.Errorf("新建任务 texts = %d, want the header's button alone; texts %q", got, h.tt.Texts())
	}
	h.noUntracked()
}
