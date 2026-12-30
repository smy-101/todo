package ui

import (
	"context"
	"log"
	"strings"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// searchBox renders the inline search field opened by Ctrl+F. Typing filters
// the current task list live; clearing the query or pressing Esc restores it.
func (a *App) searchBox() {
	mui.Show(a.searchOpen, func() {
		mui.TextInput(a.searchQuery).
			Placeholder("搜索标题、备注、附件名").
			OnTextKey(func(k mui.TextKey) bool {
				if k.Key == mui.KeyEscape && k.Mods == 0 {
					a.closeSearch()
					return true
				}
				return false
			}).
			AutoFocus().
			Label("搜索").
			Ref(&a.searchInput).
			Style(s.Width(220))
		mui.Button("清除搜索").Style(quietButtonStyle).OnClick(a.clearSearch)
	})
}

func (a *App) openSearch() {
	a.searchOpen.Set(true)
	a.searchInput.Focus()
}

func (a *App) clearSearch() {
	a.searchQuery.Set("")
	a.searchMatches.Set(nil)
}

func (a *App) closeSearch() {
	if !a.searchOpen.Peek() {
		return
	}
	a.searchOpen.Set(false)
	a.clearSearch()
}

// refreshSearch asks core which Tasks of the current list match query and
// stores their ids so visibleRows can filter without doing I/O itself.
func (a *App) refreshSearch(query string) {
	view := a.view.Peek()
	if strings.TrimSpace(query) == "" || view == viewReview || view == viewTrash {
		a.searchMatches.Set(nil)
		return
	}
	matched, err := a.svc.SearchTasks(context.Background(), a.tasks.Peek(), query)
	if err != nil {
		log.Printf("ui: search tasks: %v", err)
		return
	}
	ids := make([]string, len(matched))
	for i, task := range matched {
		ids[i] = task.ID
	}
	a.searchMatches.Set(ids)
}

func (a *App) searchMatchSet() map[string]bool {
	hits := a.searchMatches.Get()
	set := make(map[string]bool, len(hits))
	for _, id := range hits {
		set[id] = true
	}
	return set
}

func filterSectionsBySearch(sections []core.TaskSection, hits map[string]bool) []core.TaskSection {
	out := make([]core.TaskSection, 0, len(sections))
	for _, section := range sections {
		filtered := make([]core.Task, 0, len(section.Tasks))
		for _, task := range section.Tasks {
			if hits[task.ID] {
				filtered = append(filtered, task)
			}
		}
		if len(filtered) == 0 {
			continue
		}
		next := section
		next.Tasks = filtered
		out = append(out, next)
	}
	return out
}

// treeSearchVisible expands search hits with their ancestor Tasks so a
// matched Subtask still appears in its Project or Goal tree.
func (a *App) treeSearchVisible(hits map[string]bool) map[string]bool {
	all := a.tasks.Get()
	parentOf := make(map[string]string, len(all))
	known := make(map[string]bool, len(all))
	for _, task := range all {
		known[task.ID] = true
		if task.ParentType == core.ParentTask {
			parentOf[task.ID] = task.ParentID
		}
	}
	visible := make(map[string]bool, len(hits))
	for id := range hits {
		for current := id; current != "" && known[current] && !visible[current]; current = parentOf[current] {
			visible[current] = true
		}
	}
	return visible
}
