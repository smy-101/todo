package ui_test

import (
	"context"
	"testing"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// TestCustomDateRangeViewCreatesWithFreeDatesFiltersAndPersists walks the
// whole custom dated View flow: a named free start-to-end date range picked
// from the range calendar, persisted in settings, shown in the sidebar,
// filtering Tasks by Planned Date like the fixed dated Views, editable with
// a preset shortcut, and deletable.
func TestCustomDateRangeViewCreatesWithFreeDatesFiltersAndPersists(t *testing.T) {
	h := newHarness(t)
	h.createDated("今天事项", "2026-12-29", "")
	h.createDated("范围首日", "2026-12-30", "")
	h.createDated("范围中段", "2027-01-02", "")
	h.createDated("范围末日", "2027-01-05", "")
	h.createDated("范围后", "2027-01-06", "")
	completed := h.createDated("范围内完成", "2027-01-02", "")
	if _, err := h.svc.CompleteTask(context.Background(), completed.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	h.restart()

	if err := h.tt.Click("自定义视图"); err != nil {
		t.Fatalf("open 自定义视图: %v", err)
	}
	if !h.tt.HasText("新建日期视图") {
		t.Fatalf("custom date-range form missing; texts %q", h.tt.Texts())
	}
	// The name is required.
	if err := h.tt.Click("添加视图"); err != nil {
		t.Fatalf("submit empty form: %v", err)
	}
	if !h.tt.HasExactText("请输入视图名称") {
		t.Errorf("empty name validation missing; texts %q", h.tt.Texts())
	}

	if err := h.tt.Click("视图名称"); err != nil {
		t.Fatalf("focus 视图名称: %v", err)
	}
	h.tt.Type("年底冲刺")

	// Pick a free range, not just a preset: 2026-12-30 to 2027-01-05.
	clickControl(t, h.tt, mui.RolePopUpButton, "日期范围")
	if err := h.tt.Click("December 30, 2026"); err != nil {
		t.Fatalf("pick range start: %v", err)
	}
	if err := h.tt.Click("January 5, 2027"); err != nil {
		t.Fatalf("pick range end: %v", err)
	}
	if err := h.tt.Click("添加视图"); err != nil {
		t.Fatalf("add custom view: %v", err)
	}
	if !h.tt.HasText("年底冲刺") {
		t.Fatalf("new view not listed in dialog; texts %q", h.tt.Texts())
	}
	if !h.tt.HasText("2026-12-30 – 2027-01-05 · 7 天") {
		t.Errorf("custom view range summary missing; texts %q", h.tt.Texts())
	}
	settings := h.settings()
	if len(settings.CustomViews) != 1 {
		t.Fatalf("stored custom views = %+v, want 1", settings.CustomViews)
	}
	got := settings.CustomViews[0]
	if got.Name != "年底冲刺" || got.Start != "2026-12-30" || got.End != "2027-01-05" {
		t.Errorf("stored custom view = %+v, want 年底冲刺 2026-12-30..2027-01-05", got)
	}
	if err := h.tt.Click("关闭"); err != nil {
		t.Fatalf("close 自定义视图: %v", err)
	}

	// The view opens from the sidebar and filters by Planned Date, both ends
	// included, with the same 显示已完成 switch as the fixed dated Views.
	if err := h.tt.Click("年底冲刺"); err != nil {
		t.Fatalf("open 年底冲刺: %v", err)
	}
	for _, title := range []string{"范围首日", "范围中段", "范围末日", "范围内完成"} {
		if !h.tt.HasText(title) {
			t.Errorf("custom range missing %q; texts %q", title, h.tt.Texts())
		}
	}
	for _, title := range []string{"今天事项", "范围后"} {
		if h.tt.HasText(title) {
			t.Errorf("custom range shows out-of-range task %q; texts %q", title, h.tt.Texts())
		}
	}
	if !h.tt.HasExactText("3 项") {
		t.Errorf("custom range summary missing 3 项; texts %q", h.tt.Texts())
	}
	h.chooseMore("显示已完成")
	if h.tt.HasText("范围内完成") {
		t.Errorf("hiding completed left 范围内完成 in the custom range; texts %q", h.tt.Texts())
	}
	h.chooseMore("显示已完成")
	if !h.tt.HasText("范围内完成") {
		t.Errorf("showing completed did not bring 范围内完成 back; texts %q", h.tt.Texts())
	}

	// The view and its range survive a restart.
	h.restart()
	if !h.tt.HasText("年底冲刺") {
		t.Fatalf("custom view missing from sidebar after restart; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("年底冲刺"); err != nil {
		t.Fatalf("reopen 年底冲刺 after restart: %v", err)
	}
	if !h.tt.HasText("范围首日") || h.tt.HasText("今天事项") {
		t.Errorf("custom range after restart texts %q", h.tt.Texts())
	}

	// Editing renames it and uses a preset as a quick range, still editable.
	if err := h.tt.Click("自定义视图"); err != nil {
		t.Fatalf("open 自定义视图 to edit: %v", err)
	}
	if err := h.tt.Click("编辑视图：年底冲刺"); err != nil {
		t.Fatalf("edit custom view: %v", err)
	}
	if err := h.tt.Click("视图名称"); err != nil {
		t.Fatalf("focus name to rename: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("今天要做")
	if err := h.tt.Click("快捷范围：今天"); err != nil {
		t.Fatalf("use 今天 preset: %v", err)
	}
	if err := h.tt.Click("保存修改"); err != nil {
		t.Fatalf("save edited custom view: %v", err)
	}
	settings = h.settings()
	if len(settings.CustomViews) != 1 {
		t.Fatalf("stored custom views after edit = %+v, want 1", settings.CustomViews)
	}
	got = settings.CustomViews[0]
	if got.Name != "今天要做" || got.Start != "2026-12-29" || got.End != "2026-12-29" {
		t.Errorf("edited custom view = %+v, want 今天要做 2026-12-29..2026-12-29", got)
	}
	if err := h.tt.Click("关闭"); err != nil {
		t.Fatalf("close after edit: %v", err)
	}
	// The open view followed the edit at once: only today's Task falls in it.
	if !h.tt.HasText("今天事项") || h.tt.HasText("范围首日") || h.tt.HasText("范围末日") {
		t.Errorf("edited custom range texts %q, want only 今天事项", h.tt.Texts())
	}

	// Deleting the open view removes it from the sidebar and falls back to
	// the sidebar's first fixed view.
	if err := h.tt.Click("自定义视图"); err != nil {
		t.Fatalf("open 自定义视图 to delete: %v", err)
	}
	if err := h.tt.Click("删除视图：今天要做"); err != nil {
		t.Fatalf("delete custom view: %v", err)
	}
	if err := h.tt.Click("关闭"); err != nil {
		t.Fatalf("close after delete: %v", err)
	}
	if _, ok := h.tt.AccessByRole(mui.RoleTreeItem, "今天要做"); ok {
		t.Errorf("deleted custom view still shown in the sidebar; texts %q", h.tt.Texts())
	}
	if len(h.settings().CustomViews) != 0 {
		t.Errorf("stored custom views after delete = %+v, want none", h.settings().CustomViews)
	}
	if !h.tt.HasExactText("收件箱是空的，按 Enter 新建任务") {
		t.Errorf("deleting the open custom view did not fall back to Inbox; texts %q", h.tt.Texts())
	}
	h.restart()
	if h.tt.HasText("今天要做") {
		t.Errorf("deleted custom view came back after restart; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

// TestCustomDateRangeViewValidatesDuplicateAndEmptyRange guards the form's
// duplicate name message and creating a Task inside a custom range.
func TestCustomDateRangeViewValidatesDuplicateAndEmptyRange(t *testing.T) {
	h := newHarness(t)
	if _, err := h.svc.AddCustomView(context.Background(), core.NewCustomView{
		Name: "月底", Start: "2026-12-29", End: "2026-12-31",
	}); err != nil {
		t.Fatalf("seed custom view: %v", err)
	}
	h.restart()
	if err := h.tt.Click("月底"); err != nil {
		t.Fatalf("open custom view: %v", err)
	}
	if !h.tt.HasText("「月底」范围内没有任务，按 Enter 新建任务") {
		t.Errorf("custom range empty text missing; texts %q", h.tt.Texts())
	}
	// A Task made here starts on today, inside the range, and stays.
	h.tt.Key(0, mui.KeyEnter)
	h.tt.Type("月底交稿")
	h.tt.Key(0, mui.KeyEnter)
	if !h.tt.HasText("月底交稿") {
		t.Errorf("new Task missing from custom range; texts %q", h.tt.Texts())
	}
	stored := h.stored(h.unfinishedByTitle("月底交稿"))
	if stored.PlannedDate != "2026-12-29" {
		t.Errorf("new Task planned_date = %q, want today 2026-12-29", stored.PlannedDate)
	}

	// A duplicate name is refused in the dialog with a message.
	if err := h.tt.Click("自定义视图"); err != nil {
		t.Fatalf("open 自定义视图: %v", err)
	}
	if err := h.tt.Click("视图名称"); err != nil {
		t.Fatalf("focus name: %v", err)
	}
	h.tt.Type("月底")
	if err := h.tt.Click("添加视图"); err != nil {
		t.Fatalf("submit duplicate: %v", err)
	}
	if !h.tt.HasText("无法保存：视图名称不能重复，且结束日期不能早于开始日期") {
		t.Errorf("duplicate name error missing; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("关闭"); err != nil {
		t.Fatalf("close dialog: %v", err)
	}
	h.noUntracked()
}
