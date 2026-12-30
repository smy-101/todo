package ui_test

import (
	"slices"
	"testing"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

func TestCheckBoxCompletesTheTaskAndUnchecksToReopen(t *testing.T) {
	h := newHarness(t)
	h.addTask("买牛奶")

	info, ok := h.tt.AccessByRole(mui.RoleCheckBox, "完成：买牛奶")
	if !ok {
		t.Fatalf("the row has no check box; texts %q", h.tt.Texts())
	}
	if info.Checked {
		t.Error("the check box of an unfinished Task reads checked")
	}
	clickControl(t, h.tt, mui.RoleCheckBox, "完成：买牛奶")
	if got, want := titles(h.completed()), []string{"买牛奶"}; !slices.Equal(got, want) {
		t.Fatalf("completed = %v, want %v", got, want)
	}
	if !h.tt.HasExactText("已完成：买牛奶") {
		t.Errorf("completion toast missing; texts %q", h.tt.Texts())
	}
	// The row stays in place, as Space leaves it, and its box reads checked.
	if !h.tt.HasExactText("买牛奶") {
		t.Errorf("the completed row left the list; texts %q", h.tt.Texts())
	}
	if info, ok := h.tt.AccessByRole(mui.RoleCheckBox, "完成：买牛奶"); !ok || !info.Checked {
		t.Errorf("check box after completing = %+v, %v; want checked", info, ok)
	}
	h.toastGone()

	// A click on the filled box clears the completion: the Task is unfinished
	// again, back in the Inbox, and the box reads unchecked.
	clickControl(t, h.tt, mui.RoleCheckBox, "完成：买牛奶")
	if got := titles(h.completed()); len(got) != 0 {
		t.Errorf("completed after clicking the filled box = %v, want empty", got)
	}
	if got, want := titles(h.inbox()), []string{"买牛奶"}; !slices.Equal(got, want) {
		t.Errorf("inbox after clicking the filled box = %v, want %v", got, want)
	}
	if !h.tt.HasExactText("已取消完成：买牛奶") {
		t.Errorf("reopen toast missing; texts %q", h.tt.Texts())
	}
	if info, ok := h.tt.AccessByRole(mui.RoleCheckBox, "完成：买牛奶"); !ok || info.Checked {
		t.Errorf("check box after clicking it again = %+v, %v; want unchecked", info, ok)
	}
	h.toastGone()

	// Space on a completed Task reopens it too.
	h.tt.Key(0, mui.KeySpace)
	if len(h.completed()) != 0 {
		t.Fatalf("task completed by Space, want unchanged")
	}
	clickControl(t, h.tt, mui.RoleCheckBox, "完成：买牛奶")
	if got, want := titles(h.completed()), []string{"买牛奶"}; !slices.Equal(got, want) {
		t.Fatalf("completed = %v, want %v", got, want)
	}
	if err := h.tt.Click("买牛奶"); err != nil {
		t.Fatalf("select the completed task: %v", err)
	}
	h.tt.Key(0, mui.KeySpace)
	if got := titles(h.completed()); len(got) != 0 {
		t.Errorf("completed after Space = %v, want empty", got)
	}
	if got, want := titles(h.inbox()), []string{"买牛奶"}; !slices.Equal(got, want) {
		t.Errorf("inbox after Space reopen = %v, want %v", got, want)
	}
	h.noUntracked()
}

// TestCompletedSubtaskCanBeUnchecked: a Subtask's filled box reopens it too,
// in the Inbox tree and in the details panel's Subtask list.
func TestCompletedSubtaskCanBeUnchecked(t *testing.T) {
	h := newHarness(t)
	parent := h.addTask("整理照片")
	child := h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: parent.ID}, "挑出模糊的")
	h.restart()

	clickControl(t, h.tt, mui.RoleCheckBox, "完成：挑出模糊的")
	if got := h.stored(child.ID); got.CompletedAt == nil {
		t.Fatalf("child was not completed")
	}
	clickControl(t, h.tt, mui.RoleCheckBox, "完成：挑出模糊的")
	if got := h.stored(child.ID); got.CompletedAt != nil {
		t.Fatalf("child still completed after unchecking; completed_at = %v", got.CompletedAt)
	}
	if info, ok := h.tt.AccessByRole(mui.RoleCheckBox, "完成：挑出模糊的"); !ok || info.Checked {
		t.Errorf("child's check box = %+v, %v; want unchecked", info, ok)
	}
	h.noUntracked()

	// The details panel's Subtask row toggles completion the same way.
	if err := h.tt.Click("整理照片"); err != nil {
		t.Fatalf("select the parent: %v", err)
	}
	clickControl(t, h.tt, mui.RoleCheckBox, "完成：挑出模糊的")
	if got := h.stored(child.ID); got.CompletedAt == nil {
		t.Fatalf("child was not completed from the details panel")
	}
	clickControl(t, h.tt, mui.RoleCheckBox, "完成：挑出模糊的")
	if got := h.stored(child.ID); got.CompletedAt != nil {
		t.Fatalf("child still completed after unchecking in the details panel")
	}
	h.restart()
	if got := h.stored(child.ID); got.CompletedAt != nil {
		t.Errorf("reopened Subtask came back completed after restart; completed_at = %v", got.CompletedAt)
	}
	h.noUntracked()
}

func TestInboxListsSubtasksUnderTheirTask(t *testing.T) {
	h := newHarness(t)
	parent := h.addTask("整理照片")
	child := h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: parent.ID}, "挑出模糊的")
	h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: parent.ID}, "按年份归档")
	h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: child.ID}, "删除重复的")
	h.addTask("买牛奶")
	h.restart()

	for _, title := range []string{"整理照片", "挑出模糊的", "按年份归档", "删除重复的", "买牛奶"} {
		if !h.tt.HasExactText(title) {
			t.Fatalf("Inbox is missing %q; texts %q", title, h.tt.Texts())
		}
	}
	parentCheck, _ := h.tt.Find("完成：整理照片")
	childCheck, _ := h.tt.Find("完成：挑出模糊的")
	grandCheck, _ := h.tt.Find("完成：删除重复的")
	otherCheck, _ := h.tt.Find("完成：买牛奶")
	if !(parentCheck.X < childCheck.X && childCheck.X < grandCheck.X) {
		t.Errorf("indent X = %v, %v, %v; want increasing per level", parentCheck.X, childCheck.X, grandCheck.X)
	}
	if childCheck.X-parentCheck.X != grandCheck.X-childCheck.X {
		t.Errorf("indent steps = %v and %v, want equal", childCheck.X-parentCheck.X, grandCheck.X-childCheck.X)
	}
	if otherCheck.X != parentCheck.X {
		t.Errorf("another Inbox Task's X = %v, want the root's %v", otherCheck.X, parentCheck.X)
	}
	if !(parentCheck.Y < childCheck.Y && childCheck.Y < grandCheck.Y && grandCheck.Y < h.top("按年份归档") && h.top("按年份归档") < otherCheck.Y) {
		t.Errorf("rows are not parent, subtree, sibling, other; texts %q", h.tt.Texts())
	}
	// A Task with Subtasks folds; a Task without has no toggle.
	for _, title := range []string{"整理照片", "挑出模糊的"} {
		if !h.tt.HasExactText("折叠：" + title) {
			t.Errorf("%q has Subtasks but no fold; texts %q", title, h.tt.Texts())
		}
	}
	if h.tt.HasExactText("折叠：按年份归档") || h.tt.HasExactText("折叠：买牛奶") {
		t.Errorf("a Task without Subtasks has a fold; texts %q", h.tt.Texts())
	}

	if err := h.tt.Click("折叠：整理照片"); err != nil {
		t.Fatalf("fold the parent: %v", err)
	}
	for _, title := range []string{"挑出模糊的", "按年份归档", "删除重复的"} {
		if h.tt.HasText(title) {
			t.Errorf("folded Subtask %q still shows; texts %q", title, h.tt.Texts())
		}
	}
	if err := h.tt.Click("展开：整理照片"); err != nil {
		t.Fatalf("unfold the parent: %v", err)
	}
	if !h.tt.HasExactText("删除重复的") {
		t.Errorf("unfolded subtree missing; texts %q", h.tt.Texts())
	}

	// A Subtask is completed from its own box, in place.
	clickControl(t, h.tt, mui.RoleCheckBox, "完成：挑出模糊的")
	if got, want := titles(h.completed()), []string{"挑出模糊的"}; !slices.Equal(got, want) {
		t.Errorf("completed = %v, want %v", got, want)
	}
	if !h.tt.HasExactText("删除重复的") {
		t.Errorf("the completed Subtask's own Subtask left the list; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestDetailsPanelListsSubtasksAndNamesTheParentTask(t *testing.T) {
	h := newHarness(t)
	parent := h.addTask("整理照片")
	h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: parent.ID}, "挑出模糊的")
	h.restart()

	if err := h.tt.Click("整理照片"); err != nil {
		t.Fatalf("select the parent: %v", err)
	}
	// The parent's panel lists its Subtasks (once in the list's row and its
	// title, once in the panel); a Task without shows it has none.
	if got := exactCount(h.tt, "挑出模糊的"); got != 2 {
		t.Errorf("挑出模糊的 texts = %d, want the list's and the details panel's; texts %q", got, h.tt.Texts())
	}
	if h.tt.HasExactText("还没有子任务") {
		t.Errorf("the parent's panel says it has no Subtasks; texts %q", h.tt.Texts())
	}
	if h.tt.HasExactText("所属任务") {
		t.Errorf("a Task that is not a Subtask says 所属任务; texts %q", h.tt.Texts())
	}

	// One added from the panel is listed there at once, nested in the list,
	// and chosen: its panel says whose it is.
	if err := h.tt.Click("添加子任务"); err != nil {
		t.Fatalf("focus add-subtask field: %v", err)
	}
	h.tt.Type("按年份归档")
	h.tt.Key(0, mui.KeyEnter)
	if got := exactCount(h.tt, "按年份归档"); got != 3 {
		t.Errorf("按年份归档 texts = %d, want the list's and the panel's; texts %q", got, h.tt.Texts())
	}
	if !h.tt.HasExactText("所属任务") || !h.tt.HasExactText("整理照片") {
		t.Errorf("the new Subtask's panel does not name its parent; texts %q", h.tt.Texts())
	}
	if info, ok := h.tt.AccessByRole(mui.RoleCheckBox, "完成：按年份归档"); !ok {
		t.Errorf("the panel's Subtask row has no check box; texts %q", h.tt.Texts())
	} else if _, ok := h.tt.AccessByRole(mui.RoleCheckBox, "完成：挑出模糊的"); !ok {
		t.Errorf("the panel's other Subtask row has no check box; texts %q", h.tt.Texts())
	} else {
		_ = info
	}
	// Choosing the other Subtask's row shows a panel that names the parent
	// and lists no Subtasks of its own (so 按年份归档 is only in the list).
	if err := h.tt.Click("挑出模糊的"); err != nil {
		t.Fatalf("select the subtask: %v", err)
	}
	if !h.tt.HasExactText("所属任务") {
		t.Errorf("a Subtask's panel does not name its parent; texts %q", h.tt.Texts())
	}
	if got := exactCount(h.tt, "按年份归档"); got != 1 {
		t.Errorf("按年份归档 texts = %d, want the list's title alone; texts %q", got, h.tt.Texts())
	}
	if !h.tt.HasExactText("还没有子任务") {
		t.Errorf("a Subtask without Subtasks does not say so; texts %q", h.tt.Texts())
	}

	// Renaming a Subtask from the panel renames it in the list too.
	if err := h.tt.Click("整理照片"); err != nil {
		t.Fatalf("select the parent again: %v", err)
	}
	rect, ok := h.tt.Find("挑出模糊的")
	if !ok {
		t.Fatalf("the subtask is not listed; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("挑出模糊的"); err != nil {
		t.Fatalf("select the subtask to rename it: %v", err)
	}
	h.tt.ClickCount(rect.Center(), 2)
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("挑出糊的")
	h.tt.Key(0, mui.KeyEnter)
	if got := exactCount(h.tt, "挑出糊的"); got != 3 || h.tt.HasText("挑出模糊的") {
		t.Errorf("renamed Subtask texts: 挑出糊的 %d times, old name still %v; texts %q", got, h.tt.HasText("挑出模糊的"), h.tt.Texts())
	}
	h.noUntracked()
}

func TestSubtaskRowsNameTheirParentInTheFlatViews(t *testing.T) {
	h := newHarness(t)
	parent := h.createDated("整理照片", "2026-12-29", "")
	h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: parent.ID}, "挑出模糊的")
	h.restart()

	// Anytime lists the Subtask, whose parent is not in it, with a chip
	// naming the parent before its title.
	h.tt.Key(mui.Cmd, mui.Key6)
	if !h.tt.HasExactText("挑出模糊的") {
		t.Fatalf("Anytime is missing the Subtask; texts %q", h.tt.Texts())
	}
	if !h.tt.HasExactText("整理照片") {
		t.Errorf("the Subtask's row does not name its parent; texts %q", h.tt.Texts())
	}
	if h.tt.HasExactText("完成：整理照片") {
		t.Errorf("the parent's row is in Anytime although it has a Planned Date; texts %q", h.tt.Texts())
	}
	if got := exactCount(h.tt, "整理照片"); got != 1 {
		t.Errorf("整理照片 texts = %d, want the chip's alone; texts %q", got, h.tt.Texts())
	}
	chip, _ := h.tt.Find("整理照片")
	title, _ := h.tt.Find("挑出模糊的")
	if !(chip.X < title.X+title.W/2) {
		t.Errorf("parent chip X = %v, want before the title %v", chip.X, title)
	}
	// The parent, renamed in Today, is renamed on the Subtask's chip in
	// Anytime too once that View is loaded again.
	h.tt.Key(mui.Cmd, mui.Key2)
	if h.tt.HasExactText("挑出模糊的") {
		t.Errorf("an undated Subtask is listed in Today; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("整理照片"); err != nil {
		t.Fatalf("select the parent in Today: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyE)
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("整理相册")
	h.tt.Key(0, mui.KeyEnter)
	h.tt.Key(mui.Cmd, mui.Key6)
	if !h.tt.HasExactText("整理相册") || h.tt.HasExactText("整理照片") {
		t.Errorf("the chip does not follow the parent's new title; texts %q", h.tt.Texts())
	}

	// In a tree View the Subtask sits under its parent and needs no chip.
	h.createTaskIn(core.TaskParent{}, "收件箱任务")
	inboxParent, _ := h.taskByTitle("收件箱任务")
	h.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: inboxParent.ID}, "收件箱子任务")
	h.restart()
	if got := exactCount(h.tt, "收件箱任务"); got != 1 {
		t.Errorf("收件箱任务 texts = %d, want the row's title alone, no chip under it; texts %q", got, h.tt.Texts())
	}
	h.noUntracked()
}

func TestSubtaskAddedFromDetailsTakesItsParentsPlannedDate(t *testing.T) {
	h := newHarness(t)
	parent := h.createDated("整理照片", "2026-12-29", "")
	h.restart()

	// In Today: the Subtask is planned today too, so it stays in Today under
	// its parent's eye instead of leaving for Anytime.
	h.tt.Key(mui.Cmd, mui.Key2)
	if err := h.tt.Click("整理照片"); err != nil {
		t.Fatalf("select the parent in Today: %v", err)
	}
	if err := h.tt.Click("添加子任务"); err != nil {
		t.Fatalf("focus add-subtask field: %v", err)
	}
	h.tt.Type("挑出模糊的")
	h.tt.Key(0, mui.KeyEnter)
	sub, ok := h.taskByTitle("挑出模糊的")
	if !ok {
		t.Fatalf("the Subtask is neither in Today nor in the Inbox; texts %q", h.tt.Texts())
	}
	if sub.PlannedDate != "2026-12-29" || sub.ParentType != core.ParentTask || sub.ParentID != parent.ID {
		t.Errorf("Subtask = planned %q parent %s/%s, planned 2026-12-29 under %s", sub.PlannedDate, sub.ParentType, sub.ParentID, parent.ID)
	}
	if !h.tt.HasExactText("所属任务") {
		t.Errorf("the chosen Subtask's panel does not name its parent; texts %q", h.tt.Texts())
	}
	if got := exactCount(h.tt, "挑出模糊的"); got != 3 {
		t.Errorf("挑出模糊的 texts = %d, want Today's row and the panel's; texts %q", got, h.tt.Texts())
	}

	// In the Inbox the Subtask of a dateless Task has no date either.
	h.addTask("买菜")
	h.tt.Key(mui.Cmd, mui.Key1)
	if err := h.tt.Click("买菜"); err != nil {
		t.Fatalf("select the inbox task: %v", err)
	}
	if err := h.tt.Click("添加子任务"); err != nil {
		t.Fatalf("focus add-subtask field: %v", err)
	}
	h.tt.Type("买葱")
	h.tt.Key(0, mui.KeyEnter)
	if stored := h.stored(h.unfinishedByTitleInInbox("买葱")); stored.PlannedDate != "" {
		t.Errorf("Subtask of a dateless Task is planned %q, want no date", stored.PlannedDate)
	}
	h.noUntracked()
}

// unfinishedByTitleInInbox returns the id of the Subtask of an Inbox Task
// titled title.
func (h *harness) unfinishedByTitleInInbox(title string) string {
	h.t.Helper()
	tasks, err := h.svc.InboxWithCompleted(h.t.Context())
	if err != nil {
		h.t.Fatalf("inbox: %v", err)
	}
	for _, task := range tasks {
		if task.Title == title {
			return task.ID
		}
	}
	h.t.Fatalf("Inbox task %q not found", title)
	return ""
}
