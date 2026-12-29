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
	{Keys: "Space", Action: "完成选中任务"},
	{Keys: "Ctrl+E", Action: "编辑选中任务标题"},
	{Keys: "Delete", Action: "软删除选中任务"},
	{Keys: "Ctrl+1…6", Action: "切换固定视图"},
	{Keys: "Ctrl+1", Action: "收件箱"},
	{Keys: "Ctrl+2", Action: "今天"},
	{Keys: "Ctrl+3", Action: "本周"},
	{Keys: "Ctrl+4", Action: "本月"},
	{Keys: "Ctrl+5", Action: "随时"},
	{Keys: "Ctrl+6", Action: "已完成"},
	{Keys: "Ctrl+F", Action: "搜索当前列表"},
	{Keys: "Ctrl+→", Action: "计划日后移一天"},
	{Keys: "Ctrl+←", Action: "计划日前移一天"},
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

// shortcutsDialog lists every keyboard shortcut in a modal dialog opened by ?.
func (a *App) shortcutsDialog() {
	mui.Dialog(a.shortcutsOpen, func(panel mui.Element) {
		mui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			mui.Text("快捷键").Style(s.FontSize(15), s.FontWeight(s.Bold))
			mui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				for _, entry := range shortcutHelpEntries {
					mui.Row().
						Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(12)).
						Children(func() {
							mui.Text(entry.Keys).
								Style(s.Width(90), s.FontWeight(s.Semibold), s.NoWrap(true))
							mui.Text(entry.Action).Style(s.FontSize(13))
						})
				}
			})
			mui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End)).Children(func() {
				mui.Button("关闭").OnClick(func() { a.shortcutsOpen.Set(false) })
			})
		})
	})
}
