package ui

import (
	"context"
	"errors"
	"log"
	"slices"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// openCustomViews readies the 自定义视图 dialog's check boxes from the Views
// the sidebar shows now and opens it.
func (a *App) openCustomViews() {
	selected := a.sidebarViews.Peek()
	for _, v := range fixedViews {
		if toggle, ok := a.viewToggles[v.id]; ok {
			toggle.Set(slices.Contains(selected, v.id))
		}
	}
	a.customViewsOpen.Set(true)
}

// customViewsDialog is the 自定义视图 dialog: a check box for every fixed
// View, the default three (收件箱, 今天, 未来) first, then the Views that can
// be added. A change applies and persists at once; hiding the View shown
// moves to the first View left. At least one View must stay.
func (a *App) customViewsDialog() {
	mui.Dialog(a.customViewsOpen, func(panel mui.Element) {
		panel.Style(s.Width(320))
		mui.Column().Style(s.Width(s.Fill), s.Gap(space4)).Children(func() {
			mui.Text("自定义视图").Style(s.FontSize(fontSubtitle), s.FontWeight(s.Bold))
			mui.Text("勾选要显示在侧栏的视图。收件箱、今天、未来默认显示，其它视图可按需添加。").
				Style(s.FontSize(fontSmall), s.TextColor(s.Palette.TextMuted))
			mui.Column().Style(s.Width(s.Fill), s.Gap(space2)).Children(func() {
				for _, v := range fixedViews {
					toggle, ok := a.viewToggles[v.id]
					if !ok {
						continue
					}
					mui.Watch(toggle.Get, func(on, _ bool) {
						if slices.Contains(a.sidebarViews.Peek(), v.id) == on {
							return
						}
						a.applySidebarViews()
					})
					mui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space2)).Children(func() {
						mui.Icon(v.icon).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
						mui.Checkbox(toggle, v.label)
					})
				}
			})
			mui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End)).Children(func() {
				mui.Button("关闭").OnClick(func() { a.customViewsOpen.Set(false) })
			})
		})
	})
}

// applySidebarViews persists the Views the 自定义视图 dialog has checked and
// updates the sidebar. An empty choice is refused: the last View is put back
// and a toast says so.
func (a *App) applySidebarViews() {
	ids := make([]string, 0, len(fixedViews))
	for _, v := range fixedViews {
		if toggle, ok := a.viewToggles[v.id]; ok && toggle.Peek() {
			ids = append(ids, v.id)
		}
	}
	settings, err := a.svc.SetSidebarViews(context.Background(), ids)
	if err != nil {
		if !errors.Is(err, core.ErrInvalidSidebarViews) {
			log.Printf("ui: set sidebar views: %v", err)
		}
		for _, v := range fixedViews {
			if toggle, ok := a.viewToggles[v.id]; ok {
				toggle.Set(slices.Contains(a.sidebarViews.Peek(), v.id))
			}
		}
		a.toast("至少保留一个视图")
		return
	}
	a.sidebarViews.Set(settings.SidebarViews)
	current := a.view.Peek()
	if _, fixed := fixedViewByID(current); fixed && !slices.Contains(settings.SidebarViews, current) {
		a.selectView(settings.SidebarViews[0])
	}
}
