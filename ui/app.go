package ui

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// Service is the part of core the shell calls. *core.Service satisfies it.
type Service interface {
	InboxWithCompleted(ctx context.Context) ([]core.Task, error)
	Today(ctx context.Context) ([]core.Task, error)
	TodayDate() string
	TaskOverdue(task core.Task) bool
	TaskPlannedOverdue(task core.Task) bool
	TaskDeadlineOverdue(task core.Task) bool
	CreateTask(ctx context.Context, in core.NewTask) (core.Task, error)
	UpdateTask(ctx context.Context, id string, patch core.TaskPatch) (core.Task, error)
	CompleteTask(ctx context.Context, id string) (core.Task, error)
	DeleteTask(ctx context.Context, id string) (core.Task, error)
	Reschedule(ctx context.Context, id string, days int) (core.Task, error)
	RescheduleOverdueToToday(ctx context.Context) ([]core.Task, error)
}

const (
	viewInbox     = "inbox"
	viewToday     = "today"
	viewWeek      = "week"
	viewMonth     = "month"
	viewAnytime   = "anytime"
	viewCompleted = "completed"
)

var viewKeys = [...]mui.Key{
	mui.Key1, mui.Key2, mui.Key3, mui.Key4, mui.Key5, mui.Key6,
}

var viewIDs = [...]string{
	viewInbox, viewToday, viewWeek, viewMonth, viewAnytime, viewCompleted,
}

var (
	pageStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
	)
	listPaneStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(16),
		s.Gap(10),
		s.Background(s.Palette.Background),
	)
	detailsPaneStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(16),
		s.Gap(10),
		s.Background(s.Palette.Surface),
	)
	headerRowStyle    = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12))
	headingStyle      = s.Of(s.FontSize(18), s.FontWeight(s.Bold))
	detailsTitleStyle = s.Of(s.FontSize(15), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
	mutedStyle        = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
	listStyle         = s.Of(s.Grow(1), s.Height(0), s.MinHeight(120))
	rowStyle          = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(6, 8), s.Radius(6))
	taskRowStyle      = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8))
	detailDatesStyle  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8))
	emptyStyle        = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted), s.Padding(12))
	draftRowStyle     = s.Of(
		s.Direction(s.Horizontal),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(6, 8),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Radius(6),
	)
)

// App is the window's model: UI state in signals and every write going
// through core. It holds no business rules of its own.
type App struct {
	svc Service

	tasks         *mui.Signal[[]core.Task]
	selected      *mui.Signal[string]
	showCompleted *mui.Signal[bool]
	detailsOpen   *mui.Signal[bool]
	creating      *mui.Signal[bool]
	draft         *mui.Signal[string]
	notes         *mui.Signal[string]
	view          *mui.Signal[string]
	list          *mui.ListElement[core.Task, string]

	sidebarWidth *mui.Signal[float32]
	detailsWidth *mui.Signal[float32]
}

// NewApp builds the app over a core service and loads the Inbox once.
func NewApp(svc Service) (*App, error) {
	if svc == nil {
		return nil, errors.New("ui: service is required")
	}
	tasks, err := svc.InboxWithCompleted(context.Background())
	if err != nil {
		return nil, fmt.Errorf("ui: load inbox: %w", err)
	}
	a := &App{
		svc:           svc,
		tasks:         mui.NewSignalFunc(tasks, tasksEqual),
		selected:      mui.NewSignal(""),
		showCompleted: mui.NewSignal(true),
		detailsOpen:   mui.NewSignal(true),
		creating:      mui.NewSignal(false),
		draft:         mui.NewSignal(""),
		notes:         mui.NewSignal(""),
		view:          mui.NewSignal(viewInbox),
		sidebarWidth:  mui.NewSignal[float32](200),
		detailsWidth:  mui.NewSignal[float32](300),
	}
	return a, nil
}

// View is the window's view: the three-pane shell.
func (a *App) View() {
	shown := mui.NewMemoFunc(a.visibleTasks, tasksEqual)
	a.installShortcuts()
	mui.Watch(a.selected.Get, a.loadNotesFor)
	mui.Watch(a.notes.Get, func(text, _ string) { a.persistNotes(text) })
	mui.Watch(a.view.Get, func(id, _ string) { a.loadView(id) })

	mui.Column().Style(pageStyle).Children(func() {
		mui.Split(a.sidebarWidth, a.sidebarPane, func() {
			mui.Split(a.detailsWidth, func() { a.listPane(shown) }, a.detailsPane).
				Second().
				Collapsed(func() bool { return !a.detailsOpen.Get() }).
				Limits(mui.SplitLimits{FirstMin: 360, SecondMin: 240}).
				Label("详情面板宽度").
				Style(s.Width(s.Fill), s.Height(s.Fill))
		}).
			Limits(mui.SplitLimits{FirstMin: 160, FirstMax: 280}).
			Label("侧栏宽度").
			Style(s.Width(s.Fill), s.Height(s.Fill))
	})
}

func (a *App) installShortcuts() {
	mui.Shortcut(0, mui.KeyEnter, a.startCreating)
	mui.Shortcut(0, mui.KeySpace, a.completeSelected)
	mui.Shortcut(0, mui.KeyDelete, a.deleteSelected)
	mui.Shortcut(mui.Cmd, mui.KeyRight, func() { a.rescheduleSelected(1) })
	mui.Shortcut(mui.Cmd, mui.KeyLeft, func() { a.rescheduleSelected(-1) })
	for i, id := range viewIDs {
		key := viewKeys[i]
		mui.Shortcut(mui.Cmd, key, func() { a.selectView(id) })
	}
}

func (a *App) selectView(id string) {
	if id != viewInbox && id != viewToday {
		return
	}
	if a.view.Peek() == id {
		return
	}
	a.view.Set(id)
}

func (a *App) sidebarPane() {
	mui.Sidebar(a.view, func() {
		mui.SidebarSection("视图", nil, func() {
			mui.SidebarItem(viewInbox, nil, "收件箱")
			mui.SidebarItem(viewToday, nil, "今天")
			mui.SidebarItem(viewWeek, nil, "本周").Disabled(true)
			mui.SidebarItem(viewMonth, nil, "本月").Disabled(true)
			mui.SidebarItem(viewAnytime, nil, "随时").Disabled(true)
			mui.SidebarItem(viewCompleted, nil, "已完成").Disabled(true)
		})
		// Reserved for the Goal and Project lists of later tickets.
		mui.SidebarSection("目标", nil, func() {})
		mui.SidebarSection("项目", nil, func() {})
	}).Label("侧栏").Style(s.Width(s.Fill), s.Height(s.Fill))
}

func (a *App) listPane(shown *mui.Memo[[]core.Task]) {
	mui.Column().Style(listPaneStyle).Children(func() {
		mui.Row().Style(headerRowStyle).Children(func() {
			mui.Text(func() string { return a.viewHeading() }).Style(headingStyle)
			mui.Show(func() bool { return a.view.Get() == viewToday }, func() {
				mui.Button("把逾期的改到今天").OnClick(a.rescheduleOverdueToToday)
			})
			mui.Spacer()
			mui.Checkbox(a.showCompleted, "显示已完成")
			mui.Button(func() string {
				if a.detailsOpen.Get() {
					return "隐藏详情"
				}
				return "显示详情"
			}).OnClick(func() { a.detailsOpen.Set(!a.detailsOpen.Peek()) })
		})
		list := mui.List(shown, func(task core.Task) string { return task.ID }, a.taskRow).
			Select(a.selected).
			RowLabel(func(task core.Task) string { return task.Title }).
			RowStyle(rowStyle).
			OnActivate(func(core.Task) { a.list.EditChosen() }).
			Label("任务列表").
			Style(listStyle)
		list.Children(func() {
			mui.Text(func() string { return a.emptyListText() }).Style(emptyStyle)
		})
		// Enter creates a new row even while the list has focus; OnActivate is
		// left to the double-click that edits the title in place.
		list.OnKey(func(ev mui.KeyEvent) bool {
			if ev.Key == mui.KeyEnter && ev.Mods == 0 {
				a.startCreating()
				return true
			}
			return false
		})
		a.list = list
		mui.Show(a.creating, func() {
			mui.Row().Style(draftRowStyle).Children(func() {
				mui.TextInput(a.draft).
					Placeholder("新任务标题").
					OnSubmit(a.commitDraft).
					OnFocusLeave(a.commitDraft).
					Label("新任务标题").
					AutoFocus().
					Style(s.Grow(1))
			})
		})
	})
}

func (a *App) taskRow(task core.Task, _ mui.ListRow) {
	done := task.CompletedAt != nil
	overdue := a.svc.TaskOverdue(task)
	title := mui.NewSignal(task.Title)
	mui.Watch(title.Get, func(value, _ string) {
		if value == task.Title {
			return
		}
		if err := a.rename(task.ID, value); err != nil {
			title.Set(task.Title)
		}
	})
	mui.Row().Style(taskRowStyle).Children(func() {
		mui.EditableText(title).
			Style(s.Grow(1), s.MinWidth(0),
				s.When(done,
					s.Strikethrough(true),
					s.TextColor(s.Palette.TextMuted),
				),
				s.When(overdue, s.TextColor(s.Palette.Danger)),
			)
		if overdue {
			mui.Text("逾期").Style(s.FontSize(12), s.TextColor(s.Palette.Danger), s.NoShrink(true))
		}
		a.dateField(task.ID, datePlanned, dateFieldLabel(datePlanned, task))
		a.dateField(task.ID, dateDeadline, dateFieldLabel(dateDeadline, task))
	})
}

func (a *App) detailsPane() {
	selectedIDs := mui.NewMemoFunc(func() []string {
		if id := a.selected.Get(); id != "" {
			return []string{id}
		}
		return nil
	}, slices.Equal)
	mui.Column().Style(detailsPaneStyle).Children(func() {
		mui.Text("详情").Style(detailsTitleStyle)
		mui.Show(func() bool { return a.selected.Get() != "" }, func() {
			mui.For(selectedIDs, func(id string) string { return id }, func(id string) {
				mui.Text(func() string {
					if task, ok := a.taskByID(id); ok {
						return task.Title
					}
					return ""
				}).Style(s.FontWeight(s.Semibold), s.NoWrap(true))
				mui.Row().Style(detailDatesStyle).Children(func() {
					a.dateField(id, datePlanned, "计划日")
					a.dateField(id, dateDeadline, "截止日")
				})
			})
			mui.Text("备注").Style(mutedStyle)
			mui.TextArea(a.notes).
				Label("备注").
				Placeholder("添加备注…").
				Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(120))
		}, func() {
			mui.Text("选择一个任务编辑备注").Style(mutedStyle)
		})
	})
}

func (a *App) visibleTasks() []core.Task {
	all := a.tasks.Get()
	if a.showCompleted.Get() {
		return all
	}
	visible := make([]core.Task, 0, len(all))
	for _, task := range all {
		if task.CompletedAt == nil {
			visible = append(visible, task)
		}
	}
	return visible
}

func (a *App) startCreating() {
	a.draft.Set("")
	a.creating.Set(true)
}

func (a *App) commitDraft() {
	if !a.creating.Peek() {
		return
	}
	text := a.draft.Peek()
	a.creating.Set(false)
	a.draft.Set("")
	task, err := a.svc.CreateTask(context.Background(), core.NewTask{Title: text})
	if err != nil {
		if !errors.Is(err, core.ErrEmptyTitle) {
			log.Printf("ui: create task: %v", err)
		}
		return
	}
	a.reload()
	a.selected.Set(task.ID)
}

func (a *App) loadNotesFor(id, _ string) {
	if id == "" {
		a.notes.Set("")
		return
	}
	task, ok := a.taskByID(id)
	if !ok {
		a.notes.Set("")
		return
	}
	a.notes.Set(task.Notes)
}

func (a *App) persistNotes(text string) {
	id := a.selected.Peek()
	if id == "" {
		return
	}
	task, ok := a.taskByID(id)
	if !ok || task.Notes == text {
		return
	}
	updated, err := a.svc.UpdateTask(context.Background(), id, core.TaskPatch{Notes: &text})
	if err != nil {
		log.Printf("ui: update notes: %v", err)
		return
	}
	a.replaceTask(updated)
}

func (a *App) rename(id, title string) error {
	updated, err := a.svc.UpdateTask(context.Background(), id, core.TaskPatch{Title: &title})
	if err != nil {
		if !errors.Is(err, core.ErrEmptyTitle) {
			log.Printf("ui: update title: %v", err)
		}
		return err
	}
	a.replaceTask(updated)
	return nil
}

func (a *App) completeSelected() {
	id := a.selected.Peek()
	if id == "" {
		return
	}
	task, ok := a.taskByID(id)
	if !ok || task.CompletedAt != nil {
		return
	}
	updated, err := a.svc.CompleteTask(context.Background(), id)
	if err != nil {
		log.Printf("ui: complete task: %v", err)
		return
	}
	a.replaceTask(updated)
}

func (a *App) deleteSelected() {
	id := a.selected.Peek()
	if id == "" {
		return
	}
	if _, err := a.svc.DeleteTask(context.Background(), id); err != nil {
		log.Printf("ui: delete task: %v", err)
		return
	}
	a.selected.Set("")
	a.reload()
}

func (a *App) reload() {
	a.loadView(a.view.Peek())
}

func (a *App) loadView(id string) {
	tasks, err := a.tasksForView(id)
	if err != nil {
		log.Printf("ui: reload view %q: %v", id, err)
		return
	}
	a.tasks.Set(tasks)
	if selected := a.selected.Peek(); selected != "" {
		if !slices.ContainsFunc(tasks, func(task core.Task) bool { return task.ID == selected }) {
			a.selected.Set("")
		}
	}
}

func (a *App) tasksForView(id string) ([]core.Task, error) {
	if id == viewToday {
		return a.svc.Today(context.Background())
	}
	return a.svc.InboxWithCompleted(context.Background())
}

func (a *App) viewHeading() string {
	if a.view.Get() == viewToday {
		return "今天"
	}
	return "收件箱"
}

func (a *App) emptyListText() string {
	if a.view.Get() == viewToday {
		return "今天没有要做的任务，按 Enter 新建任务"
	}
	return "收件箱是空的，按 Enter 新建任务"
}

func (a *App) replaceTask(task core.Task) {
	tasks := append([]core.Task(nil), a.tasks.Peek()...)
	for i := range tasks {
		if tasks[i].ID == task.ID {
			tasks[i] = task
			a.tasks.Set(tasks)
			return
		}
	}
}

func (a *App) taskByID(id string) (core.Task, bool) {
	for _, task := range a.tasks.Get() {
		if task.ID == id {
			return task, true
		}
	}
	return core.Task{}, false
}

func (a *App) peekTaskByID(id string) (core.Task, bool) {
	for _, task := range a.tasks.Peek() {
		if task.ID == id {
			return task, true
		}
	}
	return core.Task{}, false
}

func tasksEqual(a, b []core.Task) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}
