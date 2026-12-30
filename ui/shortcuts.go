package ui

import (
	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"
)

type shortcutHelpEntry struct {
	Keys   string
	Action string
}

var shortcutHelpEntries = []shortcutHelpEntry{
	{Keys: "Enter", Action: "新建任务"},
	{Keys: "Space", Action: "完成 / 取消完成选中任务"},
	{Keys: "Ctrl+E", Action: "编辑选中任务标题"},
	{Keys: "Delete", Action: "软删除选中任务"},
	{Keys: "Ctrl+1…7", Action: "切换视图（视图可在侧栏自定义）"},
	{Keys: "Ctrl+1", Action: "收件箱"},
	{Keys: "Ctrl+2", Action: "今天"},
	{Keys: "Ctrl+3", Action: "本周"},
	{Keys: "Ctrl+4", Action: "本月"},
	{Keys: "Ctrl+5", Action: "未来"},
	{Keys: "Ctrl+6", Action: "随时"},
	{Keys: "Ctrl+7", Action: "已完成"},
	{Keys: "Ctrl+F", Action: "搜索当前列表"},
	{Keys: "Ctrl+→", Action: "计划日后移一天"},
	{Keys: "Ctrl+←", Action: "计划日前移一天"},
	{Keys: "Alt+↑", Action: "选中任务上移一位（不用拖拽）"},
	{Keys: "Alt+↓", Action: "选中任务下移一位（不用拖拽）"},
	{Keys: "Ctrl+V", Action: "粘贴图片为附件"},
	{Keys: "Ctrl+,", Action: "打开设置"},
	{Keys: "Ctrl+Alt+B", Action: "备份数据到 zip"},
	{Keys: "?", Action: "打开或关闭快捷键帮助"},
	{Keys: "Esc", Action: "关闭搜索或浮层"},
}

func (a *App) toggleShortcuts() {
	a.shortcutsOpen.Set(!a.shortcutsOpen.Peek())
}

func (a *App) editSelected() {
	view := a.view.Peek()
	if view == viewReview || view == viewTrash {
		return
	}
	id := a.selected.Peek()
	if id == "" {
		return
	}
	if _, ok := a.peekTaskByID(id); !ok {
		return
	}
	if a.list != nil {
		a.list.EditChosen()
	}
}

// shortcutsDialog lists every keyboard shortcut in a modal dialog opened by ?:
// each key in a chip, its action beside it. The list scrolls where the
// window is too short to show it whole, as at the minimum size, so that
// its 关闭 stays in reach.
func (a *App) shortcutsDialog() {
	c := mui.Current()
	mui.Dialog(a.shortcutsOpen, func(panel mui.Element) {
		mui.Column().Style(s.Width(s.Fill), s.Gap(space3)).Children(func() {
			mui.Text("快捷键").Style(s.FontSize(fontSubtitle), s.FontWeight(s.Bold))
			mui.Column().Style(
				s.Width(s.Fill),
				s.Gap(space1),
				s.Overflow(s.Scroll),
				s.MaxHeight(func() float32 { return max(c.Size().Get().Height-200, 160) }),
			).Children(func() {
				for _, entry := range shortcutHelpEntries {
					mui.Row().
						Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(space3)).
						Children(func() {
							mui.Box().Style(chipStyle, s.MinWidth(96), s.NoShrink(true)).Children(func() {
								mui.Text(entry.Keys).Style(s.FontWeight(s.Medium), s.NoWrap(true))
							})
							mui.Text(entry.Action).Style(s.FontSize(fontSmall))
						})
				}
			})
			mui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End)).Children(func() {
				mui.Button("关闭").OnClick(func() { a.shortcutsOpen.Set(false) })
			})
		})
	})
}
