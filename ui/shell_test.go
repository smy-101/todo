package ui_test

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
	"todo/internal/seed"
	"todo/store"
	appui "todo/ui"
)

// harness wires the real core and SQLite store into the view, then drives it
// through ui.NewTester: the same seam the window uses, without a window.
type harness struct {
	t              *testing.T
	dbPath         string
	attachmentsDir string
	now            time.Time
	store          *store.Store
	svc            *core.Service
	app            *appui.App
	host           *fakeAttachmentHost
	sys            *fakeSystemHost
	tt             *mui.Tester
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	return newHarnessSeeded(t, 0)
}

// newHarnessSeeded is newHarness over a data directory that already holds n
// example Tasks made by the seed `todo -seed` runs, placed against the
// harness's clock; 0 is the empty Inbox.
func newHarnessSeeded(t *testing.T, n int) *harness {
	t.Helper()
	dir := t.TempDir()
	h := &harness{
		t:              t,
		dbPath:         filepath.Join(dir, "todo.db"),
		attachmentsDir: filepath.Join(dir, "attachments"),
		now:            time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC),
		host:           &fakeAttachmentHost{},
		sys:            newFakeSystemHost(dir),
	}
	if n > 0 {
		if _, err := seed.Run(context.Background(), seed.Options{
			N:   n,
			Dir: dir,
			Now: func() time.Time { return h.now },
		}); err != nil {
			t.Fatalf("seed %d tasks: %v", n, err)
		}
	}
	h.start()
	t.Cleanup(h.close)
	return h
}

func (h *harness) start() {
	h.t.Helper()
	st, err := store.Open(h.dbPath)
	if err != nil {
		h.t.Fatalf("open store: %v", err)
	}
	svc, err := core.New(core.Deps{
		Store:          st,
		Now:            func() time.Time { return h.now },
		AttachmentsDir: h.attachmentsDir,
	})
	if err != nil {
		_ = st.Close()
		h.t.Fatalf("new core service: %v", err)
	}
	app, err := appui.NewApp(svc, h.host)
	if err != nil {
		_ = st.Close()
		h.t.Fatalf("new app: %v", err)
	}
	app.SetSystemHost(h.sys)
	h.store, h.svc, h.app = st, svc, app
	h.tt = mui.NewTester(app.View, 1100, 720)
}

func (h *harness) close() {
	if h.tt != nil {
		h.tt.Close()
		h.tt = nil
	}
	if h.store != nil {
		_ = h.store.Close()
		h.store = nil
	}
}

// restart simulates closing and reopening the app on the same data file.
func (h *harness) restart() {
	h.t.Helper()
	h.close()
	h.start()
}

// allViewIDs are every fixed View the sidebar can show.
var allViewIDs = []string{"inbox", "today", "week", "month", "upcoming", "anytime", "review", "completed", "trash"}

// showViews sets the Views the sidebar shows, then reopens the window so the
// sidebar follows the persisted setting.
func (h *harness) showViews(ids ...string) {
	h.t.Helper()
	if _, err := h.svc.SetSidebarViews(context.Background(), ids); err != nil {
		h.t.Fatalf("set sidebar views %v: %v", ids, err)
	}
	h.restart()
}

// showAllViews puts every fixed View in the sidebar, for tests about the
// Views themselves rather than the default sidebar.
func (h *harness) showAllViews() {
	h.t.Helper()
	h.showViews(allViewIDs...)
}

// addTask creates a Task through core and restarts the view on the same data,
// as reopening the app would after an earlier run.
func (h *harness) addTask(title string) core.Task {
	h.t.Helper()
	task, err := h.svc.CreateTask(context.Background(), core.NewTask{Title: title})
	if err != nil {
		h.t.Fatalf("create task %q: %v", title, err)
	}
	h.restart()
	return task
}

func (h *harness) inbox() []core.Task {
	h.t.Helper()
	tasks, err := h.svc.Inbox(context.Background())
	if err != nil {
		h.t.Fatalf("inbox: %v", err)
	}
	return tasks
}

func (h *harness) completed() []core.Task {
	h.t.Helper()
	tasks, err := h.svc.Completed(context.Background())
	if err != nil {
		h.t.Fatalf("completed: %v", err)
	}
	return tasks
}

func (h *harness) trash() []core.Task {
	h.t.Helper()
	tasks, err := h.svc.Trash(context.Background())
	if err != nil {
		h.t.Fatalf("trash: %v", err)
	}
	return tasks
}

func (h *harness) noUntracked() {
	h.t.Helper()
	if u := h.tt.Untracked(); len(u) > 0 {
		h.t.Errorf("signals read once, outside any binding, at %v", u)
	}
}

func titles(tasks []core.Task) []string {
	out := make([]string, len(tasks))
	for i, task := range tasks {
		out[i] = task.Title
	}
	return out
}

// openMore opens the page header's "…" menu, which holds the actions of
// the current View.
func (h *harness) openMore() {
	h.t.Helper()
	if err := h.tt.Click("更多"); err != nil {
		h.t.Fatalf("open the more menu: %v", err)
	}
}

// chooseMore chooses item from the page header's "…" menu.
func (h *harness) chooseMore(item string) {
	h.t.Helper()
	h.openMore()
	if err := h.tt.ChooseMenuItem(item); err != nil {
		h.t.Fatalf("choose %q from the more menu: %v", item, err)
	}
}

// moreMenuItems opens the page header's "…" menu, lists its items and
// closes it again.
func (h *harness) moreMenuItems() []string {
	h.t.Helper()
	h.openMore()
	items := h.tt.Menu()
	h.tt.CloseMenu()
	return items
}

// setWeekStart changes the week start where it is set now, in the settings
// window, and closes the window.
func (h *harness) setWeekStart(label string) {
	h.t.Helper()
	h.tt.Key(mui.Cmd, mui.KeyComma)
	if !h.tt.HasExactText("设置") {
		h.t.Fatalf("Ctrl+, did not open the settings window; texts %q", h.tt.Texts())
	}
	clickControl(h.t, h.tt, mui.RolePopUpButton, "周起始日")
	if err := h.tt.Click(label); err != nil {
		h.t.Fatalf("choose %s week start: %v", label, err)
	}
	if err := h.tt.Click("关闭"); err != nil {
		h.t.Fatalf("close the settings window: %v", err)
	}
}

// toastGone moves the clock past a toast's time (four seconds, eight with
// an action), so that the texts
// a test reads are the window's again.
func (h *harness) toastGone() {
	h.t.Helper()
	h.tt.Advance(10 * time.Second)
}

func TestShellStartsWithThreeColumnsAndEmptyInbox(t *testing.T) {
	h := newHarness(t)

	if !h.tt.HasText("收件箱是空的") {
		t.Errorf("texts %q, want the empty Inbox state", h.tt.Texts())
	}
	for _, label := range []string{"收件箱", "今天", "未来", "目标", "项目"} {
		if !h.tt.HasText(label) {
			t.Errorf("sidebar or details is missing %q; texts %q", label, h.tt.Texts())
		}
	}
	// The sidebar starts with 收件箱, 今天 and 未来 alone; the other Views
	// are added from the 自定义视图 dialog.
	for _, label := range []string{"本周", "本月", "随时", "已完成", "周回顾", "回收站"} {
		if h.tt.HasText(label) {
			t.Errorf("sidebar shows %q before it was added; texts %q", label, h.tt.Texts())
		}
	}
	sidebar, ok := h.tt.Find("侧栏")
	if !ok {
		t.Fatal("sidebar not shown")
	}
	list, ok := h.tt.Find("任务列表")
	if !ok {
		t.Fatal("task list not shown")
	}
	details, ok := h.tt.Find("详情")
	if !ok {
		t.Fatal("details panel not shown")
	}
	if sidebar.X+sidebar.W > list.X+1 {
		t.Errorf("sidebar %v overlaps the list %v", sidebar, list)
	}
	if list.X+list.W > details.X+1 {
		t.Errorf("list %v overlaps the details panel %v", list, details)
	}
	h.noUntracked()
}

func TestEnterCreatesTaskInlineAndPersists(t *testing.T) {
	h := newHarness(t)

	h.tt.Key(0, mui.KeyEnter)
	if !h.tt.Focused("新任务标题") {
		t.Fatalf("Enter did not open a focused inline title; texts %q", h.tt.Texts())
	}
	h.tt.Type("买牛奶")
	h.tt.Key(0, mui.KeyEnter)
	if !h.tt.HasText("买牛奶") {
		t.Fatalf("texts %q, want the new task title", h.tt.Texts())
	}
	if got, want := titles(h.inbox()), []string{"买牛奶"}; !slices.Equal(got, want) {
		t.Fatalf("inbox titles = %v, want %v", got, want)
	}

	// Losing focus also keeps the title, without pressing Enter.
	h.tt.Key(0, mui.KeyEnter)
	if !h.tt.Focused("新任务标题") {
		t.Fatal("second Enter did not open the inline title")
	}
	h.tt.Type("写周报")
	// Clicking elsewhere in the window blurs the inline title, which keeps it.
	if err := h.tt.Click("收件箱"); err != nil {
		t.Fatalf("click away: %v", err)
	}
	if got, want := titles(h.inbox()), []string{"买牛奶", "写周报"}; !slices.Equal(got, want) {
		t.Fatalf("inbox titles after blur = %v, want %v", got, want)
	}
	h.noUntracked()

	h.restart()
	for _, title := range []string{"买牛奶", "写周报"} {
		if !h.tt.HasText(title) {
			t.Errorf("after restart texts %q, want %q", h.tt.Texts(), title)
		}
	}
}

func TestDoubleClickTitleEditsInPlaceAndPersists(t *testing.T) {
	h := newHarness(t)
	h.addTask("买牛奶")

	rect, ok := h.tt.Find("买牛奶")
	if !ok {
		t.Fatalf("task row not shown; texts %q", h.tt.Texts())
	}
	h.tt.ClickCount(rect.Center(), 2)
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("买豆浆")
	h.tt.Key(0, mui.KeyEnter)

	if !h.tt.HasText("买豆浆") || h.tt.HasText("买牛奶") {
		t.Fatalf("after inline edit texts %q, want only 买豆浆", h.tt.Texts())
	}
	if got, want := titles(h.inbox()), []string{"买豆浆"}; !slices.Equal(got, want) {
		t.Fatalf("inbox titles = %v, want %v", got, want)
	}
	h.noUntracked()

	h.restart()
	if !h.tt.HasText("买豆浆") {
		t.Errorf("after restart texts %q, want the edited title", h.tt.Texts())
	}
}

func TestDetailsPanelEditsNotesAndCollapses(t *testing.T) {
	h := newHarness(t)
	h.addTask("买牛奶")

	if err := h.tt.Click("买牛奶"); err != nil {
		t.Fatalf("select task: %v", err)
	}
	if err := h.tt.Click("备注"); err != nil {
		t.Fatalf("focus notes: %v", err)
	}
	h.tt.Type("全脂两盒\n周末买")
	wantNotes := "全脂两盒\n周末买"
	if got := h.inbox()[0].Notes; got != wantNotes {
		t.Fatalf("notes = %q, want %q", got, wantNotes)
	}

	if err := h.tt.Click("隐藏详情"); err != nil {
		t.Fatalf("collapse details: %v", err)
	}
	if _, ok := h.tt.Find("备注"); ok {
		t.Error("details panel still shows its notes while collapsed")
	}
	if !h.tt.HasText("显示详情") {
		t.Errorf("texts %q, want the button to reopen the details panel", h.tt.Texts())
	}
	if err := h.tt.Click("显示详情"); err != nil {
		t.Fatalf("reopen details: %v", err)
	}
	if !h.tt.HasText(wantNotes) {
		t.Errorf("texts %q, want the notes kept after reopening", h.tt.Texts())
	}
	h.noUntracked()

	h.restart()
	if err := h.tt.Click("买牛奶"); err != nil {
		t.Fatalf("select task after restart: %v", err)
	}
	if !h.tt.HasText("全脂两盒") {
		t.Errorf("texts %q, want the persisted notes", h.tt.Texts())
	}
}

func TestSpaceCompletesTaskInPlaceAndHidesWhenToggled(t *testing.T) {
	h := newHarness(t)
	h.addTask("买牛奶")
	h.addTask("写周报")

	if err := h.tt.Click("买牛奶"); err != nil {
		t.Fatalf("select task: %v", err)
	}
	h.tt.Key(0, mui.KeySpace)
	if got, want := titles(h.completed()), []string{"买牛奶"}; !slices.Equal(got, want) {
		t.Fatalf("completed titles = %v, want %v", got, want)
	}
	if got, want := titles(h.inbox()), []string{"写周报"}; !slices.Equal(got, want) {
		t.Fatalf("inbox titles = %v, want %v", got, want)
	}
	if !h.tt.HasText("买牛奶") {
		t.Fatalf("completed row disappeared from the list; texts %q", h.tt.Texts())
	}
	// The completion is said in a toast, which goes after a few seconds.
	if !h.tt.HasExactText("已完成：买牛奶") {
		t.Errorf("completion toast missing; texts %q", h.tt.Texts())
	}
	h.toastGone()

	// Select the other row so the details panel no longer shows 买牛奶, then
	// hide completed rows from the more menu.
	if err := h.tt.Click("写周报"); err != nil {
		t.Fatalf("select other task: %v", err)
	}
	if items := h.moreMenuItems(); !slices.Contains(items, "显示已完成") {
		t.Errorf("more menu = %v, want 显示已完成", items)
	}
	h.chooseMore("显示已完成")
	if h.tt.HasText("买牛奶") {
		t.Errorf("completed row still shown after hiding completed; texts %q", h.tt.Texts())
	}
	h.chooseMore("显示已完成")
	if !h.tt.HasText("买牛奶") {
		t.Errorf("completed row missing after showing completed again; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestDeleteSoftDeletesTaskFromList(t *testing.T) {
	h := newHarness(t)
	h.addTask("买牛奶")

	if err := h.tt.Click("买牛奶"); err != nil {
		t.Fatalf("select task: %v", err)
	}
	h.tt.Key(0, mui.KeyDelete)
	if len(h.inbox()) != 0 {
		t.Errorf("inbox has %d tasks after delete, want 0", len(h.inbox()))
	}
	if got, want := titles(h.trash()), []string{"买牛奶"}; !slices.Equal(got, want) {
		t.Errorf("trash titles = %v, want %v", got, want)
	}
	// The deletion is said in a toast with an 撤销, so the title still
	// shows until the toast goes.
	if !h.tt.HasExactText("已删除：买牛奶") {
		t.Errorf("deletion toast missing; texts %q", h.tt.Texts())
	}
	h.toastGone()
	if h.tt.HasText("买牛奶") {
		t.Errorf("deleted task still shown; texts %q", h.tt.Texts())
	}
	if !h.tt.HasText("收件箱是空的") {
		t.Errorf("texts %q, want the empty state after deleting the only task", h.tt.Texts())
	}
	h.noUntracked()

	h.restart()
	if h.tt.HasText("买牛奶") {
		t.Errorf("deleted task came back after restart; texts %q", h.tt.Texts())
	}
}
