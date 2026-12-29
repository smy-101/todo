package ui

import (
	"context"
	"fmt"
	"log"
	"slices"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// taskRowItem is one visible row of the task list: a Task, and where it sits
// in the Project tree.
type taskRowItem struct {
	Task        core.Task
	Depth       int
	HasChildren bool
	Collapsed   bool

	// Periodic views (This Week / This Month) put a section header row
	// before each section's Tasks.
	Key           string
	Header        string
	HeaderOverdue bool
	Rollover      bool
}

func (item taskRowItem) key() string {
	if item.Key != "" {
		return item.Key
	}
	return item.Task.ID
}

func rowItemsEqual(a, b []taskRowItem) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Depth != b[i].Depth ||
			a[i].HasChildren != b[i].HasChildren ||
			a[i].Collapsed != b[i].Collapsed ||
			a[i].Key != b[i].Key ||
			a[i].Header != b[i].Header ||
			a[i].HeaderOverdue != b[i].HeaderOverdue ||
			a[i].Rollover != b[i].Rollover ||
			!a[i].Task.Equal(b[i].Task) {
			return false
		}
	}
	return true
}

// taskDrag is the value a Task's drag handle drags to another Task or to a
// Project in the sidebar.
type taskDrag struct {
	ID string
}

func (a *App) visibleRows() []taskRowItem {
	view := a.view.Get()
	if view == viewReview || view == viewTrash {
		return nil
	}
	query := strings.TrimSpace(a.searchQuery.Get())
	if view == viewWeek || view == viewMonth || view == viewCompleted {
		sections := a.sections.Get()
		if query != "" {
			sections = filterSectionsBySearch(sections, a.searchMatchSet())
		}
		return a.sectionRows(view, sections)
	}
	rows := a.buildRows(
		a.tasks.Get(),
		view,
		a.collapsed.Get(),
		a.showCompleted.Get(),
	)
	if query == "" {
		return rows
	}
	hits := a.searchMatchSet()
	visible := hits
	_, inProject := projectIDFromView(view)
	_, inGoal := goalIDFromView(view)
	if inProject || inGoal {
		visible = a.treeSearchVisible(hits)
	}
	out := make([]taskRowItem, 0, len(rows))
	for _, row := range rows {
		if visible[row.Task.ID] {
			out = append(out, row)
		}
	}
	return out
}

func (a *App) buildRows(all []core.Task, view string, collapsed []string, showCompleted bool) []taskRowItem {
	collapsedSet := make(map[string]bool, len(collapsed))
	for _, id := range collapsed {
		collapsedSet[id] = true
	}
	var out []taskRowItem
	rootType, rootID := "", ""
	if projectID, ok := projectIDFromView(view); ok {
		rootType, rootID = core.ParentProject, projectID
	}
	if goalID, ok := goalIDFromView(view); ok {
		rootType, rootID = core.ParentGoal, goalID
	}
	if rootType != "" {
		children := make(map[string][]core.Task)
		var roots []core.Task
		for _, task := range all {
			switch task.ParentType {
			case core.ParentTask:
				children[task.ParentID] = append(children[task.ParentID], task)
			default:
				if task.ParentType == rootType && task.ParentID == rootID {
					roots = append(roots, task)
				}
			}
		}
		sortSiblings(roots)
		for id := range children {
			sortSiblings(children[id])
		}
		var walk func(tasks []core.Task, depth int)
		walk = func(tasks []core.Task, depth int) {
			for _, task := range tasks {
				if task.CompletedAt != nil && !showCompleted {
					continue
				}
				kids := children[task.ID]
				hasChildren := len(kids) > 0
				isCollapsed := hasChildren && collapsedSet[task.ID]
				out = append(out, taskRowItem{
					Task:        task,
					Depth:       depth,
					HasChildren: hasChildren,
					Collapsed:   isCollapsed,
				})
				if hasChildren && !isCollapsed {
					walk(kids, depth+1)
				}
			}
		}
		walk(roots, 0)
		return out
	}
	for _, task := range all {
		if task.CompletedAt != nil && !showCompleted {
			continue
		}
		out = append(out, taskRowItem{Task: task})
	}
	return out
}

func sortSiblings(tasks []core.Task) {
	sort.SliceStable(tasks, func(i, j int) bool {
		if tasks[i].SortOrder != tasks[j].SortOrder {
			return tasks[i].SortOrder < tasks[j].SortOrder
		}
		if !tasks[i].CreatedAt.Equal(tasks[j].CreatedAt) {
			return tasks[i].CreatedAt.Before(tasks[j].CreatedAt)
		}
		return tasks[i].ID < tasks[j].ID
	})
}

func (a *App) toggleCollapsed(id string) {
	current := a.collapsed.Peek()
	if slices.Contains(current, id) {
		next := make([]string, 0, len(current)-1)
		for _, value := range current {
			if value != id {
				next = append(next, value)
			}
		}
		a.collapsed.Set(next)
		return
	}
	next := append(slices.Clone(current), id)
	a.collapsed.Set(next)
}

func (a *App) expandTask(id string) {
	current := a.collapsed.Peek()
	if !slices.Contains(current, id) {
		return
	}
	next := make([]string, 0, len(current)-1)
	for _, value := range current {
		if value != id {
			next = append(next, value)
		}
	}
	a.collapsed.Set(next)
}

func (a *App) taskRow(item taskRowItem, r mui.ListRow) {
	if item.Header != "" {
		a.sectionHeaderRow(item)
		return
	}
	task := item.Task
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
	r.Element().
		OnDragging(func(on bool) {
			if on {
				a.lastDraggedTask = task.ID
			}
		}).
		OnDrop(func(drag taskDrag, _ mui.Point) {
			a.moveTaskUnder(drag.ID, task.ID)
		}).
		OnFileDrop(func(files []string) {
			a.addFilesToTask(task.ID, files)
		})
	mui.Row().Style(taskRowStyle).Children(func() {
		mui.Box().Style(s.Width(float32(item.Depth)*18), s.NoShrink(true))
		a.dragHandle(task)
		if item.HasChildren {
			a.collapseToggle(item)
		} else {
			mui.Box().Style(s.Width(18), s.NoShrink(true))
		}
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
		if item.Rollover {
			mui.Button("顺延").
				Label("顺延："+task.Title).
				OnClick(func() { a.rolloverTask(task.ID) }).
				Style(s.Padding(2, 6), s.FontSize(12), s.NoShrink(true))
		}
		if task.RolloverCount > 0 {
			mui.Text(fmt.Sprintf("已顺延 %d 次", task.RolloverCount)).
				Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
		}
		a.dateField(task.ID, datePlanned, dateFieldLabel(datePlanned, task))
		a.dateField(task.ID, dateDeadline, dateFieldLabel(dateDeadline, task))
	})
}

// sectionHeaderRow renders the pinned Overdue header or a Periodic view's
// day / week header.
func (a *App) sectionHeaderRow(item taskRowItem) {
	textStyle := s.Of(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
	if item.HeaderOverdue {
		textStyle = s.Of(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger))
	}
	mui.Row().
		Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Width(s.Fill),
			s.Padding(4, 0),
			s.Background(s.Palette.Background),
		).
		Children(func() {
			mui.Text(item.Header).Style(textStyle)
		})
}

func (a *App) dragHandle(task core.Task) mui.Element {
	return mui.Box().
		Style(
			s.Width(14),
			s.Height(18),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(3),
			s.Cursor(s.CursorMove),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		).
		Label("拖动：" + task.Title).
		Tooltip("拖动到项目或任务上改变归属").
		Drag(taskDrag{ID: task.ID}).
		OnDragging(func(on bool) {
			if on {
				a.lastDraggedTask = task.ID
			}
		}).
		Children(func() {
			mui.Text("⋮").Style(s.FontSize(12), s.TextColor(s.Palette.TextMuted))
		})
}

func (a *App) collapseToggle(item taskRowItem) mui.Element {
	label := "折叠：" + item.Task.Title
	arrow := "▾"
	if item.Collapsed {
		label = "展开：" + item.Task.Title
		arrow = "▸"
	}
	return mui.Box().
		Style(
			s.Width(18),
			s.Height(18),
			s.NoShrink(true),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(4),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		).
		Label(label).
		OnClick(func() { a.toggleCollapsed(item.Task.ID) }).
		Children(func() {
			mui.Text(arrow).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		})
}

// reorderRows persists the new sibling Order after a row is dragged to
// another place in the list.
func (a *App) reorderRows(rows []int, to int) {
	view := a.view.Peek()
	if len(rows) == 0 {
		return
	}
	if _, ok := projectIDFromView(view); !ok {
		if _, ok := goalIDFromView(view); !ok && view != viewInbox {
			return
		}
	}
	items := a.buildRows(a.tasks.Peek(), view, a.collapsed.Peek(), a.showCompleted.Peek())
	if rows[0] < 0 || rows[0] >= len(items) {
		return
	}
	dragTask := items[rows[0]].Task
	parent := core.TaskParent{Type: dragTask.ParentType, ID: dragTask.ParentID}
	moved := mui.MoveItems(items, rows, to)
	pos := slices.IndexFunc(moved, func(item taskRowItem) bool { return item.Task.ID == dragTask.ID })
	if pos < 0 {
		return
	}
	nextID, prevID := "", ""
	for i := pos + 1; i < len(moved); i++ {
		if sameParent(moved[i].Task, parent) {
			nextID = moved[i].Task.ID
			break
		}
	}
	for i := pos - 1; i >= 0; i-- {
		if sameParent(moved[i].Task, parent) {
			prevID = moved[i].Task.ID
			break
		}
	}
	all := a.tasks.Peek()
	siblings := make([]core.Task, 0, len(all))
	for _, task := range all {
		if sameParent(task, parent) {
			siblings = append(siblings, task)
		}
	}
	sortSiblings(siblings)
	original := make([]string, len(siblings))
	ordered := make([]string, 0, len(siblings))
	for i, task := range siblings {
		original[i] = task.ID
		if task.ID != dragTask.ID {
			ordered = append(ordered, task.ID)
		}
	}
	insertAt := len(ordered)
	switch {
	case nextID != "":
		if idx := slices.Index(ordered, nextID); idx >= 0 {
			insertAt = idx
		}
	case prevID != "":
		if idx := slices.Index(ordered, prevID); idx >= 0 {
			insertAt = idx + 1
		}
	default:
		if idx := slices.Index(original, dragTask.ID); idx >= 0 {
			insertAt = min(idx, len(ordered))
		}
	}
	ordered = slices.Insert(ordered, insertAt, dragTask.ID)
	if slices.Equal(ordered, original) {
		return
	}
	if _, err := a.svc.ReorderTasks(context.Background(), parent, ordered); err != nil {
		log.Printf("ui: reorder tasks: %v", err)
		return
	}
	a.reload()
}

func sameParent(task core.Task, parent core.TaskParent) bool {
	return task.ParentType == parent.Type && task.ParentID == parent.ID
}

func (a *App) moveTaskUnder(taskID, parentTaskID string) {
	if taskID == parentTaskID {
		return
	}
	if _, err := a.svc.MoveTask(context.Background(), taskID, core.TaskParent{
		Type: core.ParentTask,
		ID:   parentTaskID,
	}); err != nil {
		log.Printf("ui: move task under task: %v", err)
		return
	}
	a.expandTask(parentTaskID)
	a.reload()
}

func (a *App) assignTaskToProject(taskID, projectID string) {
	if _, err := a.svc.MoveTask(context.Background(), taskID, core.TaskParent{
		Type: core.ParentProject,
		ID:   projectID,
	}); err != nil {
		log.Printf("ui: assign task to project: %v", err)
		return
	}
	a.reload()
}
