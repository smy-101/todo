package ui_test

import (
	"context"
	"math"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
	appui "todo/ui"
)

// luminance is WCAG's relative luminance of an opaque sRGB color.
func luminance(c s.Color) float64 {
	linear := func(v uint8) float64 {
		f := float64(v) / 255
		if f <= 0.03928 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

// contrast is WCAG's contrast ratio of two opaque colors, 1 to 21.
func contrast(a, b s.Color) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// TestAppThemesMeetContrastAA computes the contrast table of the light and
// dark themes and holds every text pair the window paints with to WCAG AA
// (4.5:1): text and muted text on the background, the surface and the
// layer, white on the accent and its hover and press, and Danger on the
// background and on its soft badge fill.
func TestAppThemesMeetContrastAA(t *testing.T) {
	type pair struct {
		name     string
		fore, bg s.Color
	}
	themes := []struct {
		name  string
		theme *mui.Theme
		extra appui.ExtraColors
	}{
		{"light", appui.LightAppTheme(), appui.LightExtras},
		{"dark", appui.DarkAppTheme(), appui.DarkExtras},
	}
	for _, th := range themes {
		t.Run(th.name, func(t *testing.T) {
			bg, surface := th.theme.Background, th.theme.Surface
			pairs := []pair{
				{"Text / Background", th.theme.Text, bg},
				{"TextMuted / Background", th.theme.TextMuted, bg},
				{"TextMuted / Surface", th.theme.TextMuted, surface},
				{"TextMuted / Layer", th.theme.TextMuted, th.extra.Layer},
				{"TextMuted / Chip", th.theme.TextMuted, th.extra.Chip},
				{"AccentText / Accent", th.theme.AccentText, th.theme.Accent},
				{"AccentText / AccentHover", th.theme.AccentText, th.theme.AccentHover},
				{"AccentText / AccentPressed", th.theme.AccentText, th.theme.AccentPressed},
				{"Danger / Background", th.theme.Danger, bg},
				{"Danger / Surface", th.theme.Danger, surface},
				{"Danger / DangerSoft", th.theme.Danger, th.extra.DangerSoft},
				{"AccentOnSoft / AccentSoft (sidebar chosen, list chosen)", th.extra.AccentOnSoft, th.extra.AccentSoft},
				{"Warning / Background", th.theme.Warning, bg},
				{"Success / Background", th.theme.Success, bg},
			}
			for _, p := range pairs {
				ratio := contrast(p.fore, p.bg)
				t.Logf("%-28s %.2f:1", p.name, ratio)
				if ratio < 4.5 {
					t.Errorf("%s: %s contrast %.2f:1, want at least 4.5:1", th.name, p.name, ratio)
				}
			}
			if th.theme.Radius != 8 {
				t.Errorf("%s: Radius = %v, want 8", th.name, th.theme.Radius)
			}
			if th.theme.Spacing != 4 || th.theme.FontSize != 14 {
				t.Errorf("%s: Spacing = %v FontSize = %v, want 4 and 14", th.name, th.theme.Spacing, th.theme.FontSize)
			}
		})
	}
}

// TestWindowFollowsLightAndDarkAppThemes shows the window taking the app's
// two themes as the desktop's appearance changes: the list pane in the warm
// white of the light theme and the near black of the dark one, the sidebar
// a layer over it in both.
func TestWindowFollowsLightAndDarkAppThemes(t *testing.T) {
	h := newHarness(t)
	pixel := func(x, y int) [3]int { return pixelAt(h.tt, x, y) }
	near := nearHex

	list, ok := h.tt.Find("任务列表")
	if !ok {
		t.Fatal("task list not shown")
	}
	h.tt.SetDark(false)
	if got := pixel(int(list.X)+4, int(list.Y)+int(list.H)-4); !near(got, "#FAFAF8") {
		t.Errorf("light list pane pixel = %v, want the light Background #FAFAF8", got)
	}
	if got := pixel(2, 60); !near(got, "#F3F2EE") {
		t.Errorf("light sidebar pixel = %v, want the light Layer #F3F2EE", got)
	}

	h.tt.SetDark(true)
	if got := pixel(int(list.X)+4, int(list.Y)+int(list.H)-4); !near(got, "#16161A") {
		t.Errorf("dark list pane pixel = %v, want the dark Background #16161A", got)
	}
	if got := pixel(2, 60); !near(got, "#1A1A1F") {
		t.Errorf("dark sidebar pixel = %v, want the dark Layer #1A1A1F", got)
	}
	h.noUntracked()
}

// bareBadges returns the sidebar's bare-number badges in tree order: a
// badge is a bare number, where a heading's count is "N 项".
func bareBadges(tt *mui.Tester) []string {
	var out []string
	for _, text := range tt.Texts() {
		if len(text) <= 2 && text[0] >= '0' && text[0] <= '9' && !slices.Contains([]string{"⋮", "…"}, text) {
			out = append(out, text)
		}
	}
	return out
}

// TestSidebarCountsUnfinishedTasksPerView shows a badge with the number of
// unfinished Tasks of each fixed View, Today with its Overdue count in
// Danger, and none at zero; the counts follow a completion.
func TestSidebarCountsUnfinishedTasksPerView(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()
	h.createDated("收件箱一", "", "")
	h.createDated("收件箱二", "", "")
	h.createDated("今天逾期", "2026-12-28", "")
	h.createDated("今天正常", "2026-12-29", "")
	h.createDated("本周任务", "2026-12-30", "")
	h.createDated("下周任务", "2027-01-04", "")
	project := h.createProject("项目甲")
	h.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "随时任务")
	completed := h.createDated("已完成任务", "2026-12-29", "")
	if _, err := h.svc.CompleteTask(context.Background(), completed.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	h.restart()

	// 收件箱 2 (the completed one does not count), 今天 2 with 1 逾期,
	// 本周 3 (the two today's and tomorrow's), 本月 3, 未来 2 (tomorrow's
	// and next week's), 随时 1.
	if got, want := bareBadges(h.tt), []string{"2", "2", "3", "3", "2", "1"}; !slices.Equal(got, want) {
		t.Errorf("sidebar badges = %v, want %v (收件箱 2, 今天 2, 本周 3, 本月 3, 未来 2, 随时 1); texts %q", got, want, h.tt.Texts())
	}
	if !h.tt.HasExactText("1 逾期") {
		t.Errorf("Today's overdue badge missing; texts %q", h.tt.Texts())
	}

	// Completing Today's overdue Task updates Today's badges at once.
	if err := h.tt.Click("今天"); err != nil {
		t.Fatalf("open Today: %v", err)
	}
	if err := h.tt.Click("今天逾期"); err != nil {
		t.Fatalf("select the overdue task: %v", err)
	}
	h.tt.Key(0, mui.KeySpace)
	// Both completed at the harness's one clock time, so core may list them
	// in either order.
	got := titles(h.completed())
	slices.Sort(got)
	if want := []string{"今天逾期", "已完成任务"}; !slices.Equal(got, want) {
		t.Fatalf("completed = %v, want %v", got, want)
	}
	if got, want := bareBadges(h.tt), []string{"2", "1", "2", "2", "2", "1"}; !slices.Equal(got, want) {
		t.Errorf("sidebar badges after completing = %v, want %v; texts %q", got, want, h.tt.Texts())
	}
	if h.tt.HasExactText("1 逾期") {
		t.Errorf("Today still shows an overdue badge without an overdue Task; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

// TestPageHeaderSummarizesCountAndOverdue shows the heading followed by the
// View's count and its Overdue count in Danger, and a Project's deadline
// and goal under the header.
func TestPageHeaderSummarizesCountAndOverdue(t *testing.T) {
	h := newHarness(t)
	h.createDated("昨天", "2026-12-28", "")
	h.createDated("今天", "2026-12-29", "")
	h.createDated("前天", "2026-12-20", "")
	h.restart()

	h.tt.Key(mui.Cmd, mui.Key2)
	if !h.tt.HasExactText("3 项") || !h.tt.HasExactText("2 逾期") {
		t.Errorf("Today's summary = %q, want 3 项 · 2 逾期", h.tt.Texts())
	}
	// The summary sits in the header row, centered like its buttons.
	summary, _ := h.tt.Find("3 项")
	search, _ := h.tt.Find("搜索当前列表")
	if got, want := summary.Y+summary.H/2, search.Y+search.H/2; got < want-2 || got > want+2 {
		t.Errorf("summary center Y=%v is not in the header row (center Y=%v)", got, want)
	}
	h.tt.Key(mui.Cmd, mui.Key1)
	// The dated Tasks left the Inbox: the heading shows no count and no
	// Overdue summary (the sidebar's own badges are not the heading's).
	list, _ := h.tt.Find("任务列表")
	for _, text := range h.tt.Texts() {
		if strings.HasSuffix(text, " 项") || strings.HasSuffix(text, " 逾期") {
			if rect, ok := h.tt.Find(text); ok && rect.X > list.X-1 && rect.Y < list.Y {
				t.Errorf("empty Inbox shows a summary %q in its header; texts %q", text, h.tt.Texts())
			}
		}
	}

	project := h.createProject("截止项目")
	h.setProjectDeadline(project.ID, "2027-01-15")
	h.restart()
	if err := h.tt.Click("截止项目"); err != nil {
		t.Fatalf("open the project: %v", err)
	}
	if !h.tt.HasExactText("截止日：2027-01-15") || !h.tt.HasText("项目所属目标") {
		t.Errorf("project deadline and goal are not under the header; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

// TestRowMenuReordersWithoutDragging gives the row's menu 上移 and 下移 in
// the Inbox, moving the Task among its siblings as dragging does, and
// Alt+Up / Alt+Down the same from the keyboard; the periodic Views, which
// list by date, offer neither.
func TestRowMenuReordersWithoutDragging(t *testing.T) {
	h := newHarness(t)
	h.addTask("甲")
	h.addTask("乙")
	h.addTask("丙")

	if err := h.tt.RightClick("丙"); err != nil {
		t.Fatalf("right-click the last task: %v", err)
	}
	menu := h.tt.Menu()
	for _, item := range []string{"上移", "下移", "完成", "删除"} {
		if !slices.Contains(menu, item) {
			t.Errorf("row menu = %v, want %q", menu, item)
		}
	}
	if err := h.tt.ChooseMenuItem("上移"); err != nil {
		t.Fatalf("choose 上移: %v", err)
	}
	if got, want := titles(h.inbox()), []string{"甲", "丙", "乙"}; !slices.Equal(got, want) {
		t.Fatalf("inbox after 上移 = %v, want %v", got, want)
	}
	if !h.tt.HasExactText("甲") || h.top("甲") >= h.top("丙") || h.top("丙") >= h.top("乙") {
		t.Errorf("rows not redrawn in the new order; texts %q", h.tt.Texts())
	}

	// Alt+Down moves the chosen Task down; Alt+Up moves it back.
	if err := h.tt.Click("丙"); err != nil {
		t.Fatalf("select 丙: %v", err)
	}
	h.tt.Key(mui.Alt, mui.KeyDown)
	if got, want := titles(h.inbox()), []string{"甲", "乙", "丙"}; !slices.Equal(got, want) {
		t.Fatalf("inbox after Alt+Down = %v, want %v", got, want)
	}
	h.tt.Key(mui.Alt, mui.KeyUp)
	if got, want := titles(h.inbox()), []string{"甲", "丙", "乙"}; !slices.Equal(got, want) {
		t.Fatalf("inbox after Alt+Up = %v, want %v", got, want)
	}

	// The first Task cannot move further up: nothing changes.
	if err := h.tt.Click("甲"); err != nil {
		t.Fatalf("select 甲: %v", err)
	}
	h.tt.Key(mui.Alt, mui.KeyUp)
	if got, want := titles(h.inbox()), []string{"甲", "丙", "乙"}; !slices.Equal(got, want) {
		t.Errorf("inbox after moving the first up = %v, want unchanged %v", got, want)
	}

	// A periodic View lists by date: no 上移 / 下移.
	h.createDated("有日期", "2026-12-29", "")
	h.restart()
	h.tt.Key(mui.Cmd, mui.Key2)
	if err := h.tt.RightClick("有日期"); err != nil {
		t.Fatalf("right-click the dated task: %v", err)
	}
	menu = h.tt.Menu()
	if slices.Contains(menu, "上移") || slices.Contains(menu, "下移") {
		t.Errorf("Today's row menu offers reordering: %v", menu)
	}
	if !slices.Contains(menu, "完成") {
		t.Errorf("Today's row menu = %v, want 完成", menu)
	}
	h.tt.CloseMenu()
	h.noUntracked()
}

// TestRowDateActionsShowOnHoverOrSelectionAndSetDates: a Task with no dates
// shows no text saying so, only actions that take a click once the row is
// hovered or chosen; either opens the calendar and the date becomes a chip.
func TestRowDateActionsShowOnHoverOrSelectionAndSetDates(t *testing.T) {
	h := newHarness(t)
	task := h.addTask("买牛奶")

	// Not hovered, not chosen: the action is there but takes no click.
	h.tt.MoveTo(mui.Point{X: 2, Y: 2})
	if err := h.tt.Click("计划日：买牛奶"); err == nil {
		t.Fatalf("the hidden date action took a click; texts %q", h.tt.Texts())
	}
	if h.tt.HasText("未设置") {
		t.Errorf("a row without dates shows text saying so; texts %q", h.tt.Texts())
	}

	// Hovering the row shows its actions, which then take the click. The
	// date chosen is today, so the Task stays in reach in Today.
	if err := h.tt.Hover("买牛奶"); err != nil {
		t.Fatalf("hover the row: %v", err)
	}
	if err := h.tt.Click("计划日：买牛奶"); err != nil {
		t.Fatalf("open the planned-date calendar from the hovered row: %v", err)
	}
	h.tt.Key(0, mui.KeyEnter)
	if got := h.stored(task.ID).PlannedDate; got != "2026-12-29" {
		t.Fatalf("planned_date = %q, want 2026-12-29", got)
	}

	// A chosen row shows its actions without the pointer: the deadline
	// action of the same Task, now chosen in Today, takes a click from afar.
	h.tt.Key(mui.Cmd, mui.Key2)
	if err := h.tt.Click("买牛奶"); err != nil {
		t.Fatalf("select the task in Today: %v", err)
	}
	h.tt.MoveTo(mui.Point{X: 2, Y: 2})
	if err := h.tt.Click("截止日：买牛奶"); err != nil {
		t.Fatalf("open the deadline calendar of the chosen row: %v", err)
	}
	h.tt.Key(0, mui.KeyEnter)
	if got := h.stored(task.ID).Deadline; got != "2026-12-29" {
		t.Errorf("deadline = %q, want 2026-12-29", got)
	}
	for _, chip := range []string{"计划 12-29", "截止 12-29"} {
		if !h.tt.HasExactText(chip) {
			t.Errorf("row chip %q missing; texts %q", chip, h.tt.Texts())
		}
	}
	if h.tt.HasExactText("+ 计划日") || h.tt.HasExactText("+ 截止日") {
		t.Errorf("date actions still shown for set dates; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

// TestRowMenuDateShortcutsAndComplete covers the rest of the row's menu:
// the date shortcuts, 完成, and 删除 with its 撤销.
func TestRowMenuDateShortcutsAndComplete(t *testing.T) {
	h := newHarness(t)
	h.addTask("写周报")
	h.createDated("买牛奶", "2026-12-29", "")
	task, _ := h.taskByTitle("写周报")
	other, _ := h.taskByTitle("买牛奶")

	// A date from the menu is a Reschedule like any: the Task leaves the
	// Inbox for Today.
	if err := h.tt.RightClick("写周报"); err != nil {
		t.Fatalf("right-click the task: %v", err)
	}
	if err := h.tt.ChooseMenuItem("计划日", "今天"); err != nil {
		t.Fatalf("set the planned date to today from the menu: %v", err)
	}
	if got := h.stored(task.ID).PlannedDate; got != "2026-12-29" {
		t.Fatalf("planned_date after the shortcut = %q, want 2026-12-29", got)
	}
	if h.tt.HasExactText("写周报") {
		t.Errorf("dated Task still in the Inbox; texts %q", h.tt.Texts())
	}
	h.tt.Key(mui.Cmd, mui.Key2)
	if err := h.tt.RightClick("写周报"); err != nil {
		t.Fatalf("right-click the task in Today: %v", err)
	}
	if err := h.tt.ChooseMenuItem("截止日", "一周后"); err != nil {
		t.Fatalf("set the deadline a week on: %v", err)
	}
	if got := h.stored(task.ID).Deadline; got != "2027-01-05" {
		t.Fatalf("deadline after the shortcut = %q, want 2027-01-05", got)
	}
	if err := h.tt.RightClick("写周报"); err != nil {
		t.Fatalf("right-click the task to clear: %v", err)
	}
	if err := h.tt.ChooseMenuItem("截止日", "清除"); err != nil {
		t.Fatalf("clear the deadline from the menu: %v", err)
	}
	if got := h.stored(task.ID).Deadline; got != "" {
		t.Fatalf("deadline after clearing = %q, want empty", got)
	}

	// 完成 from the menu completes the right-clicked row, chosen or not.
	if err := h.tt.Click("买牛奶"); err != nil {
		t.Fatalf("select the other task: %v", err)
	}
	if err := h.tt.RightClick("写周报"); err != nil {
		t.Fatalf("right-click the first task: %v", err)
	}
	if err := h.tt.ChooseMenuItem("完成"); err != nil {
		t.Fatalf("choose 完成: %v", err)
	}
	if got := h.stored(task.ID); got.CompletedAt == nil {
		t.Fatal("完成 from the menu did not complete the task")
	}
	if got := h.stored(other.ID); got.CompletedAt != nil {
		t.Error("完成 from the menu completed the chosen Task instead of the row's")
	}
	h.toastGone()

	// 删除 from the menu soft-deletes, and the toast's 撤销 brings it back.
	if err := h.tt.RightClick("买牛奶"); err != nil {
		t.Fatalf("right-click the other task: %v", err)
	}
	if err := h.tt.ChooseMenuItem("删除"); err != nil {
		t.Fatalf("choose 删除: %v", err)
	}
	if got, want := titles(h.trash()), []string{"买牛奶"}; !slices.Equal(got, want) {
		t.Fatalf("trash after 删除 = %v, want %v", got, want)
	}
	if !h.tt.HasExactText("已删除：买牛奶") {
		t.Fatalf("deletion toast missing; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("撤销"); err != nil {
		t.Fatalf("undo the deletion: %v", err)
	}
	if got := h.today(); len(got) != 1 || got[0].ID != other.ID {
		t.Errorf("Today after 撤销 = %v, want 买牛奶 back", titles(got))
	}
	if got := titles(h.trash()); len(got) != 0 {
		t.Errorf("trash after 撤销 = %v, want empty", got)
	}
	if !h.tt.HasExactText("买牛奶") {
		t.Errorf("restored task not shown; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

// taskByTitle finds a Task by its title through core.
func (h *harness) taskByTitle(title string) (core.Task, bool) {
	h.t.Helper()
	for _, task := range h.inbox() {
		if task.Title == title {
			return task, true
		}
	}
	for _, task := range h.today() {
		if task.Title == title {
			return task, true
		}
	}
	return core.Task{}, false
}

// TestWeekRowMenuRollover offers 顺延到下周一 on an Overdue row of This
// Week, and This Month's per-row 顺延 on hover, both with a toast.
func TestWeekRowMenuRollover(t *testing.T) {
	h := newHarness(t)
	task := h.createDated("周一逾期", "2026-12-28", "")
	h.restart()

	h.tt.Key(mui.Cmd, mui.Key3)
	if err := h.tt.RightClick("周一逾期"); err != nil {
		t.Fatalf("right-click the overdue row: %v", err)
	}
	if menu := h.tt.Menu(); !slices.Contains(menu, "顺延到下周一") {
		t.Fatalf("overdue row menu = %v, want 顺延到下周一", menu)
	}
	if err := h.tt.ChooseMenuItem("顺延到下周一"); err != nil {
		t.Fatalf("choose 顺延到下周一: %v", err)
	}
	if got := h.stored(task.ID); got.PlannedDate != "2027-01-04" || got.RolloverCount != 1 {
		t.Fatalf("task after rollover = planned %q count %d, want 2027-01-04 and 1", got.PlannedDate, got.RolloverCount)
	}
	if !h.tt.HasExactText("已顺延到下周一") {
		t.Errorf("rollover toast missing; texts %q", h.tt.Texts())
	}
	h.toastGone()

	// In This Month the same row offers the next month's first day, and
	// the hovered row's 顺延 does the same.
	month := h.createDated("本月逾期", "2026-12-20", "")
	h.restart()
	h.tt.Key(mui.Cmd, mui.Key4)
	if err := h.tt.Hover("本月逾期"); err != nil {
		t.Fatalf("hover the overdue month row: %v", err)
	}
	if err := h.tt.Click("顺延：本月逾期"); err != nil {
		t.Fatalf("the hovered row's 顺延: %v", err)
	}
	if got := h.stored(month.ID); got.PlannedDate != "2027-01-01" {
		t.Errorf("month rollover = %q, want 2027-01-01", got.PlannedDate)
	}
	if !h.tt.HasExactText("已顺延到下月 1 号") {
		t.Errorf("month rollover toast missing; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

// TestGoalMonthFieldFormatsAndValidates shows the target month typed
// without its dash get one, a wrong month said at once, and core's own
// refusal shown by the form.
func TestGoalMonthFieldFormatsAndValidates(t *testing.T) {
	h := newHarness(t)
	if err := h.tt.Click("新建目标"); err != nil {
		t.Fatalf("click new goal: %v", err)
	}
	if err := h.tt.Click("目标标题"); err != nil {
		t.Fatalf("focus the title: %v", err)
	}
	h.tt.Type("今年读书")
	if err := h.tt.Click("目标年月"); err != nil {
		t.Fatalf("focus the month: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("20271")
	if !h.tt.HasExactText("2027-1") {
		t.Errorf("typed month = %q, want the dash put in: 2027-1; texts %q", "20271", h.tt.Texts())
	}
	if h.tt.HasText("目标年月格式应为 YYYY-MM") {
		t.Errorf("an incomplete month is already called wrong; texts %q", h.tt.Texts())
	}
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("2027-13")
	if !h.tt.HasExactText("目标年月格式应为 YYYY-MM，如 2027-01") {
		t.Errorf("month 13 is not called out at once; texts %q", h.tt.Texts())
	}
	// Saving anyway is refused by core with the same words.
	if err := h.tt.Click("保存"); err != nil {
		t.Fatalf("save: %v", err)
	}
	if goals := h.goals(); len(goals) != 0 {
		t.Errorf("a goal with month 13 was saved: %+v", goals)
	}
	if got := exactCount(h.tt, "目标年月格式应为 YYYY-MM，如 2027-01"); got != 1 {
		t.Errorf("core's refusal is not shown once: %d copies; texts %q", got, h.tt.Texts())
	}
	if err := h.tt.Click("目标年月"); err != nil {
		t.Fatalf("focus the month again: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("2027-01")
	if h.tt.HasText("目标年月格式应为") {
		t.Errorf("a good month still shows the error; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("保存"); err != nil {
		t.Fatalf("save again: %v", err)
	}
	if goals := h.goals(); len(goals) != 1 || goals[0].TargetMonth != "2027-01" {
		t.Errorf("saved goal = %+v, want target month 2027-01", goals)
	}
	h.noUntracked()
}

// TestShortcutsDialogListsReorderKeys keeps the help in step with the keys.
func TestShortcutsDialogListsReorderKeys(t *testing.T) {
	h := newHarness(t)
	h.tt.Key(mui.Shift, mui.KeySlash)
	for _, keys := range []string{"Alt+↑", "Alt+↓"} {
		if !h.tt.HasExactText(keys) {
			t.Errorf("shortcut dialog missing %q; texts %q", keys, h.tt.Texts())
		}
	}
	if !h.tt.HasText("不用拖拽") {
		t.Errorf("shortcut dialog does not say what Alt+↑ does; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

// TestDetailsPanelGroupsAndEmptyState shows the details of a Task in titled
// groups, and the quiet empty state when none is chosen.
func TestDetailsPanelGroupsAndEmptyState(t *testing.T) {
	h := newHarness(t)
	if !h.tt.HasExactText("选择一个任务查看和编辑详情") {
		t.Fatalf("details empty state missing; texts %q", h.tt.Texts())
	}
	h.addTask("买牛奶")
	if err := h.tt.Click("买牛奶"); err != nil {
		t.Fatalf("select the task: %v", err)
	}
	texts := h.tt.Texts()
	at := func(s string) int { return slices.Index(texts, s) }
	last := -1
	for _, group := range []string{"日期", "归属", "重复", "子任务", "附件", "备注"} {
		i := at(group)
		if i < 0 {
			t.Errorf("details group %q missing; texts %q", group, texts)
			continue
		}
		if i < last {
			t.Errorf("group %q out of order; texts %q", group, texts)
		}
		last = i
	}
	if h.tt.HasText("选择一个任务查看和编辑详情") {
		t.Errorf("empty state still shown with a Task chosen; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

// TestRescheduleToastNamesTheNewDate: Ctrl+Right says where the Planned
// Date went, which is the only sign left once the Task leaves the View.
func TestRescheduleToastNamesTheNewDate(t *testing.T) {
	h := newHarness(t)
	task := h.addTask("买牛奶")
	if err := h.tt.Click("买牛奶"); err != nil {
		t.Fatalf("select the task: %v", err)
	}
	h.tt.Key(mui.Cmd, mui.KeyRight)
	if got := h.stored(task.ID).PlannedDate; got != "2026-12-30" {
		t.Fatalf("planned_date = %q, want 2026-12-30", got)
	}
	if !h.tt.HasExactText("计划日改为 12-30") {
		t.Errorf("reschedule toast missing; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

// TestSidebarItemsNameTheirShortcut: each fixed View with a shortcut says
// it in its tooltip, which assistive technology reads as its description.
func TestSidebarItemsNameTheirShortcut(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()
	for label, shortcut := range map[string]string{
		"收件箱": "Ctrl+1", "今天": "Ctrl+2", "本周": "Ctrl+3", "本月": "Ctrl+4", "未来": "Ctrl+5", "随时": "Ctrl+6", "已完成": "Ctrl+7",
	} {
		info, ok := h.tt.AccessByRole(mui.RoleTreeItem, label)
		if !ok {
			t.Fatalf("sidebar item %q not found; texts %q", label, h.tt.Texts())
		}
		if want := label + " · " + shortcut; info.Description != want {
			t.Errorf("sidebar item %q description = %q, want %q", label, info.Description, want)
		}
	}
	h.noUntracked()
}

// TestCountsRefreshAfterWritesNotViewSwitches: the sidebar's counts follow a
// write; a view switch alone, which reads none of them again, keeps them.
func TestCountsRefreshAfterWritesNotViewSwitches(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()
	h.addTask("买牛奶")
	if got, want := bareBadges(h.tt), []string{"1"}; !slices.Equal(got, want) {
		t.Fatalf("badges at start = %v, want %v", got, want)
	}
	h.tt.Key(mui.Cmd, mui.Key6)
	h.tt.Key(mui.Cmd, mui.Key1)
	if got, want := bareBadges(h.tt), []string{"1"}; !slices.Equal(got, want) {
		t.Errorf("badges after switching views = %v, want %v", got, want)
	}
	if h.tt.HasExactText("1 逾期") {
		t.Errorf("an overdue badge shows before any Task is dated; texts %q", h.tt.Texts())
	}
	// A write: the Task's Planned Date set to yesterday from the details
	// panel moves it from the Inbox to Today, overdue.
	if err := h.tt.Click("买牛奶"); err != nil {
		t.Fatalf("select the task: %v", err)
	}
	if err := h.tt.Click("计划日"); err != nil {
		t.Fatalf("open the planned-date calendar: %v", err)
	}
	h.tt.Key(0, mui.KeyLeft)
	h.tt.Key(0, mui.KeyEnter)
	if !h.tt.HasExactText("1 逾期") {
		t.Errorf("Today's overdue badge missing after dating the Task yesterday; texts %q", h.tt.Texts())
	}
	if got, want := bareBadges(h.tt), []string{"1", "1", "1"}; !slices.Equal(got, want) {
		t.Errorf("badges after the write = %v, want %v (the Inbox's gone; Today's, This Week's and This Month's are 1 each)", got, want)
	}
	h.noUntracked()
}

// pixelAt is the RGB of the last frame's pixel at x, y.
func pixelAt(tt *mui.Tester, x, y int) [3]int {
	at := tt.Image().RGBAAt(x, y)
	return [3]int{int(at.R), int(at.G), int(at.B)}
}

// nearHex reports whether got is within one step of the color hex names.
func nearHex(got [3]int, hex string) bool {
	want := s.Hex(hex)
	w := [3]int{int(want.R), int(want.G), int(want.B)}
	for i := range w {
		if d := got[i] - w[i]; d > 1 || d < -1 {
			return false
		}
	}
	return true
}

// TestSidebarChosenItemIsQuiet: the chosen sidebar item is the soft accent
// under terracotta text, whether the sidebar has the focus or not and in
// both themes, in place of mygo's accent fill; and it still chooses with
// the sidebar's keys, assistive technology still reading it as selected.
func TestSidebarChosenItemIsQuiet(t *testing.T) {
	h := newHarness(t)
	h.showAllViews()
	// itemPixel samples the fill of the sidebar item labeled s, inside its
	// end padding where nothing else paints.
	itemPixel := func(label string) [3]int {
		t.Helper()
		rect, ok := h.tt.Find(label)
		if !ok {
			t.Fatalf("sidebar item %q not shown; texts %q", label, h.tt.Texts())
		}
		return pixelAt(h.tt, int(rect.X+rect.W)-5, int(rect.Y+rect.H/2))
	}
	for _, theme := range []struct {
		name, soft string
	}{{"light", "#F6E7DF"}, {"dark", "#33241E"}} {
		h.tt.SetDark(theme.name == "dark")
		// The sidebar has the focus, as after a click on one of its items:
		// mygo's own look would fill the item with the accent here.
		if err := h.tt.Focus("侧栏"); err != nil {
			t.Fatalf("%s: focus the sidebar: %v", theme.name, err)
		}
		if !h.tt.Focused("侧栏") {
			t.Fatalf("%s: the sidebar did not take the focus", theme.name)
		}
		h.tt.MoveTo(mui.Point{X: 1, Y: 300})
		if got := itemPixel("收件箱"); !nearHex(got, theme.soft) {
			t.Errorf("%s: chosen item with the sidebar focused = %v, want the soft accent %s", theme.name, got, theme.soft)
		}
		// Without the focus, the same.
		if err := h.tt.Click("收件箱是空的，按 Enter 新建任务"); err != nil {
			t.Fatalf("%s: click into the list: %v", theme.name, err)
		}
		if got := itemPixel("收件箱"); !nearHex(got, theme.soft) {
			t.Errorf("%s: chosen item without the focus = %v, want %s", theme.name, got, theme.soft)
		}
	}

	// The keys still choose among the items, and the look follows.
	h.tt.SetDark(false)
	if err := h.tt.Focus("侧栏"); err != nil {
		t.Fatalf("focus the sidebar: %v", err)
	}
	h.tt.Key(0, mui.KeyDown)
	if !h.tt.HasText("今天没有要做的任务") {
		t.Fatalf("Down in the sidebar did not open Today; texts %q", h.tt.Texts())
	}
	if info, ok := h.tt.AccessByRole(mui.RoleTreeItem, "今天"); !ok || !info.Selected || !info.Focusable {
		t.Errorf("Today's item = %+v, want selected and focusable", info)
	}
	if info, ok := h.tt.AccessByRole(mui.RoleTreeItem, "收件箱"); !ok || info.Selected {
		t.Errorf("Inbox's item = %+v, want not selected", info)
	}
	if got := itemPixel("今天"); !nearHex(got, "#F6E7DF") {
		t.Errorf("Today's chosen item = %v, want the soft accent", got)
	}
	// A click chooses too.
	if err := h.tt.Click("随时"); err != nil {
		t.Fatalf("click 随时: %v", err)
	}
	if info, ok := h.tt.AccessByRole(mui.RoleTreeItem, "随时"); !ok || !info.Selected {
		t.Errorf("随时's item = %+v, want selected", info)
	}
	h.noUntracked()
}
