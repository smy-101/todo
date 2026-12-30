package ui

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// customViewPrefix names a custom dated View among the app's view ids, so
// that a custom View can never collide with a fixed View, a Project or a
// Goal.
const customViewPrefix = "custom:"

func customViewID(id string) string {
	return customViewPrefix + id
}

func customViewIDFromView(view string) (string, bool) {
	id, ok := strings.CutPrefix(view, customViewPrefix)
	return id, ok && id != ""
}

func isCustomView(view string) bool {
	_, ok := customViewIDFromView(view)
	return ok
}

func (a *App) customViewByID(id string) (core.CustomView, bool) {
	for _, view := range a.customViews.Get() {
		if view.ID == id {
			return view, true
		}
	}
	return core.CustomView{}, false
}

func (a *App) peekCustomViewByID(id string) (core.CustomView, bool) {
	for _, view := range a.customViews.Peek() {
		if view.ID == id {
			return view, true
		}
	}
	return core.CustomView{}, false
}

// customViewItem is one custom dated View in the sidebar: its name, a
// tooltip with its date range, and the quiet chosen look fixed Views take.
func (a *App) customViewItem(view core.CustomView) {
	id := customViewID(view.ID)
	item := mui.SidebarItem(id, nil, view.Name)
	item.Tooltip(view.Name + " · " + view.Start + " – " + view.End)
	item.Children(func() {
		a.sidebarIcon(customViewIcon, id)
	})
	a.quietChosen(item, id)
}

// parseLocalDate parses a YYYY-MM-DD calendar day as local midnight, as the
// range calendar reads and returns days.
func parseLocalDate(value string) (time.Time, error) {
	return time.ParseInLocation(calendarDateLayout, value, time.Local)
}

// defaultCustomRange is the range the new custom View form starts with:
// today to today.
func (a *App) defaultCustomRange() mui.DateRange {
	today, err := parseLocalDate(a.svc.TodayDate())
	if err != nil {
		today = time.Now()
	}
	return mui.DateRange{Start: today, End: today}
}

// customRangePreset is one quick-fill range of the custom View form. It only
// fills the start and end dates; both stay freely editable after it.
type customRangePreset struct {
	label string
	dates mui.DateRange
}

// customRangePresets are the shortcut ranges offered beside the free date
// range picker: the common presets, filled in so the user can adjust them.
func (a *App) customRangePresets(today time.Time) []customRangePreset {
	weekStart := time.Monday
	if parsed, err := core.ParseWeekStart(a.weekStart.Peek()); err == nil {
		weekStart = parsed.Weekday()
	}
	offset := (int(today.Weekday()) - int(weekStart) + 7) % 7
	startOfWeek := today.AddDate(0, 0, -offset)
	startOfMonth := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.Local)
	monthEnd := startOfMonth.AddDate(0, 1, -1)
	return []customRangePreset{
		{label: "今天", dates: mui.DateRange{Start: today, End: today}},
		{label: "本周", dates: mui.DateRange{Start: startOfWeek, End: startOfWeek.AddDate(0, 0, 6)}},
		{label: "本月", dates: mui.DateRange{Start: startOfMonth, End: monthEnd}},
		{label: "未来 30 天", dates: mui.DateRange{Start: today.AddDate(0, 0, 1), End: today.AddDate(0, 0, 30)}},
	}
}

// customRangeLabel names a custom View's range in the dialog list:
// "2026-12-20 – 2027-01-05", or one day alone.
func customRangeLabel(start, end string) string {
	if start == end {
		return start
	}
	return start + " – " + end
}

// openCustomViews readies the 自定义视图 dialog's check boxes from the Views
// the sidebar shows now, resets the new-View form and opens it.
func (a *App) openCustomViews() {
	selected := a.sidebarViews.Peek()
	for _, v := range fixedViews {
		if toggle, ok := a.viewToggles[v.id]; ok {
			toggle.Set(slices.Contains(selected, v.id))
		}
	}
	a.resetCustomForm()
	a.customViewsOpen.Set(true)
}

// resetCustomForm clears the custom date-range form for a new View.
func (a *App) resetCustomForm() {
	a.customFormID.Set("")
	a.customFormName.Set("")
	a.customFormRange.Set(a.defaultCustomRange())
	a.customFormError.Set("")
}

// startEditingCustomView loads an existing custom View into the form.
func (a *App) startEditingCustomView(view core.CustomView) {
	start, startErr := parseLocalDate(view.Start)
	end, endErr := parseLocalDate(view.End)
	if startErr != nil || endErr != nil {
		a.customFormError.Set("这个视图的日期范围无法读取，请删除后重新创建")
		return
	}
	a.customFormID.Set(view.ID)
	a.customFormName.Set(view.Name)
	a.customFormRange.Set(mui.DateRange{Start: start, End: end})
	a.customFormError.Set("")
}

// customViewsDialog is the 自定义视图 dialog: a check box for every fixed
// View and, below it, the user's own dated Views with a name, a free
// start-to-end date range picker, quick-fill presets and edit/delete
// actions. Every change applies and persists at once; hiding the View shown
// moves to the first View left, and at least one fixed View must stay.
func (a *App) customViewsDialog() {
	mui.Dialog(a.customViewsOpen, func(panel mui.Element) {
		panel.Style(s.Width(460))
		mui.Column().Style(s.Width(s.Fill), s.Gap(space3)).Children(func() {
			mui.Text("自定义视图").Style(s.FontSize(fontSubtitle), s.FontWeight(s.Bold))
			mui.Text("勾选要显示在侧栏的内置视图；也可以按自己的起止日期新建视图，快捷范围只是帮你快速填入。").
				Style(s.FontSize(fontSmall), s.TextColor(s.Palette.TextMuted))

			mui.Text("内置视图").Style(groupTitleStyle)
			mui.Column().Style(s.Width(s.Fill), s.Gap(space2)).Children(func() {
				// Three check boxes per row keep the dialog short enough for
				// the smallest window.
				for i := 0; i < len(fixedViews); i += 3 {
					end := min(i+3, len(fixedViews))
					mui.Row().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space2)).Children(func() {
						for _, v := range fixedViews[i:end] {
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
							mui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1), s.Grow(1), s.MinWidth(0)).Children(func() {
								mui.Icon(v.icon).Style(s.Width(14), s.Height(14), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
								mui.Checkbox(toggle, v.label)
							})
						}
					})
				}
			})

			mui.Show(func() bool { return len(a.customViews.Get()) > 0 }, func() {
				mui.Text("我的日期视图").Style(groupTitleStyle)
				mui.Column().Style(s.Width(s.Fill), s.Gap(space1), s.MaxHeight(132), s.Overflow(s.Scroll)).Children(func() {
					mui.For(a.customViews, func(v core.CustomView) string { return v.ID }, func(view core.CustomView) {
						mui.Row().Style(hoverRowStyle, s.Width(s.Fill)).Children(func() {
							mui.Icon(customViewIcon).Style(s.Width(14), s.Height(14), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
							mui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(0)).Children(func() {
								mui.Text(view.Name).Style(s.FontSize(fontSmall), s.NoWrap(true))
								mui.Text(customRangeSummary(view.Start, view.End)).Style(mutedStyle)
							})
							mui.Button("编辑").
								Label("编辑视图："+view.Name).
								OnClick(func() { a.startEditingCustomView(view) }).
								Style(compactButtonStyle, s.FontSize(fontCaption), s.NoShrink(true))
							mui.Button("删除").
								Label("删除视图："+view.Name).
								OnClick(func() { a.askDeleteCustomView(view) }).
								Style(dangerButtonStyle, s.Padding(space1-2, space1+2), s.FontSize(fontCaption), s.NoShrink(true))
						})
					})
				})
			})

			mui.Column().Style(cardStyle, s.Width(s.Fill)).Children(func() {
				mui.Column().Style(s.Width(s.Fill), s.Gap(space2)).Children(func() {
					mui.Text(func() string {
						if a.customFormID.Get() == "" {
							return "新建日期视图"
						}
						return "编辑日期视图"
					}).Style(groupTitleStyle)
					mui.TextInput(a.customFormName).
						Label("视图名称").
						Placeholder("例如：月底要交的东西").
						Style(s.Width(s.Fill))
					mui.Field("日期范围", func() {
						mui.DateRangeInput(a.customFormRange).Label("日期范围")
					}).Description("起止日期都可自由选择，包含首尾两天。")
					presets := a.customRangePresets(a.defaultCustomRange().Start)
					mui.Row().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space1)).Children(func() {
						mui.Text("快捷范围").Style(mutedStyle)
						for _, preset := range presets {
							preset := preset
							mui.Button(preset.label).
								Label("快捷范围："+preset.label).
								OnClick(func() {
									a.customFormRange.Set(preset.dates)
									a.customFormError.Set("")
								}).
								Style(compactButtonStyle, s.FontSize(fontCaption), s.NoShrink(true))
						}
					})
					mui.Show(func() bool { return a.customFormError.Get() != "" }, func() {
						mui.Text(func() string { return a.customFormError.Get() }).
							Style(s.FontSize(fontCaption), s.TextColor(s.Palette.Danger))
					})
					mui.Row().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(space2)).Children(func() {
						mui.Show(func() bool { return a.customFormID.Get() != "" }, func() {
							mui.Button("取消编辑").OnClick(a.resetCustomForm).Style(quietButtonStyle)
						})
						mui.PrimaryButton(func() string {
							if a.customFormID.Get() == "" {
								return "添加视图"
							}
							return "保存修改"
						}).OnClick(a.submitCustomView)
					})
				})
			})

			mui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End)).Children(func() {
				mui.Button("关闭").OnClick(func() { a.customViewsOpen.Set(false) })
			})
		})
	})
}

// submitCustomView validates the form and adds or updates the custom dated
// View through core, then refreshes the dialog's list and the sidebar.
func (a *App) submitCustomView() {
	name := strings.TrimSpace(a.customFormName.Peek())
	if name == "" {
		a.customFormError.Set("请输入视图名称")
		return
	}
	if reservedViewName(name) {
		a.customFormError.Set("视图名称不能与内置视图同名")
		return
	}
	r := a.customFormRange.Peek()
	if r.IsZero() {
		a.customFormError.Set("请选择起止日期")
		return
	}
	start, end := r.Start.Format(calendarDateLayout), r.End.Format(calendarDateLayout)
	ctx := context.Background()
	id := a.customFormID.Peek()
	var (
		settings core.Settings
		err      error
	)
	if id == "" {
		settings, err = a.svc.AddCustomView(ctx, core.NewCustomView{Name: name, Start: start, End: end})
	} else {
		settings, err = a.svc.UpdateCustomView(ctx, core.CustomView{ID: id, Name: name, Start: start, End: end})
	}
	if err != nil {
		if !errors.Is(err, core.ErrInvalidCustomView) {
			log.Printf("ui: save custom view: %v", err)
		}
		switch {
		case errors.Is(err, core.ErrInvalidCustomView) && start > end:
			a.customFormError.Set("结束日期不能早于开始日期")
		case errors.Is(err, core.ErrInvalidCustomView) && a.customViewNameTaken(name, id):
			a.customFormError.Set("已有同名视图，请换一个名称")
		case errors.Is(err, core.ErrInvalidCustomView):
			a.customFormError.Set("无法保存视图，请检查名称和日期范围")
		default:
			a.customFormError.Set("无法保存视图，请稍后重试")
		}
		return
	}
	a.customViews.Set(slices.Clone(settings.CustomViews))
	a.resetCustomForm()
	// If the View being edited is open now, reload it so the list follows
	// the new name and range at once.
	if currentID, ok := customViewIDFromView(a.view.Peek()); ok && currentID == id && id != "" {
		a.loadView(a.view.Peek())
	}
}

// reservedViewName reports whether name matches a fixed View's label,
// ignoring case and surrounding space, so a custom View cannot collide
// with a built-in one in the sidebar.
func reservedViewName(name string) bool {
	name = strings.TrimSpace(name)
	for _, v := range fixedViews {
		if strings.EqualFold(name, v.label) {
			return true
		}
	}
	return false
}

// customViewNameTaken reports whether a custom View other than id already
// uses name, ignoring case and surrounding space.
func (a *App) customViewNameTaken(name, id string) bool {
	name = strings.TrimSpace(name)
	for _, v := range a.customViews.Peek() {
		if v.ID != id && strings.EqualFold(strings.TrimSpace(v.Name), name) {
			return true
		}
	}
	return false
}

// customDeleteConfirmDialog asks before deleting a custom dated View, which
// cannot be undone: 取消 has the focus, so Enter alone keeps the View.
func (a *App) customDeleteConfirmDialog() {
	mui.AlertDialog(
		a.customDeletePrompt,
		"删除视图？",
		func() string { return "「" + a.customDeleteView.Name + "」将被删除，无法恢复。" },
		mui.AlertButton{Label: "取消"},
		mui.AlertButton{
			Label:       "删除",
			Destructive: true,
			OnClick:     func() { a.deleteCustomView(a.customDeleteView.ID) },
		},
	)
}

// askDeleteCustomView opens the confirmation for deleting the named view.
func (a *App) askDeleteCustomView(view core.CustomView) {
	a.customDeleteView = view
	a.customDeletePrompt.Set(true)
}

// deleteCustomView removes a custom dated View and updates the sidebar. If
// it was the View open now, the first fixed View takes its place.
func (a *App) deleteCustomView(id string) {
	view, _ := a.peekCustomViewByID(id)
	settings, err := a.svc.DeleteCustomView(context.Background(), id)
	if err != nil {
		log.Printf("ui: delete custom view: %v", err)
		a.customFormError.Set("删除视图失败，请稍后重试")
		return
	}
	a.customViews.Set(slices.Clone(settings.CustomViews))
	if a.customFormID.Peek() == id {
		a.resetCustomForm()
	}
	if currentID, ok := customViewIDFromView(a.view.Peek()); ok && currentID == id {
		if views := a.sidebarViews.Peek(); len(views) > 0 {
			a.selectView(views[0])
		} else {
			a.selectView(viewInbox)
		}
	}
	if view.ID != "" {
		a.toast("已删除视图：" + view.Name)
	}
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

// customRangeSummary names a custom View's range in the dialog list with
// its length, e.g. "2026-12-20 – 2027-01-05 · 17 天".
func customRangeSummary(start, end string) string {
	label := customRangeLabel(start, end)
	// Count civil days in UTC, not local midnight-to-midnight hours, so a
	// range spanning a DST transition still has its full day count.
	startDay, startErr := time.Parse(calendarDateLayout, start)
	endDay, endErr := time.Parse(calendarDateLayout, end)
	if startErr != nil || endErr != nil {
		return label
	}
	days := int(endDay.Sub(startDay).Hours()/24) + 1
	if days <= 1 {
		return label
	}
	return fmt.Sprintf("%s · %d 天", label, days)
}
