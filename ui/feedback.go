package ui

import (
	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"
)

// toast shows message near the bottom of the window for a few seconds:
// the light feedback of 完成, 顺延, 改期 and the Trash, in mygo's toasts,
// which follow the theme (its Inverse fill and 8 DIP radius) and are read
// by assistive technology as a status.
func (a *App) toast(message string) {
	a.ctx.Toast(message)
}

// toastAction shows message with a button labeled label that runs action,
// for twice as long: 撤销 after a soft delete.
func (a *App) toastAction(message, label string, action func()) {
	a.ctx.ToastAction(message, label, action)
}

// purgeConfirmDialog asks before purging from the Trash, which cannot be
// undone: 取消 has the focus, so Enter alone keeps the item.
func (a *App) purgeConfirmDialog() {
	mui.AlertDialog(
		a.purgePrompt,
		"彻底清除？",
		func() string { return "「" + a.purgeTarget.title + "」将被永久删除，无法恢复。" },
		mui.AlertButton{Label: "取消"},
		mui.AlertButton{
			Label:       "彻底清除",
			Destructive: true,
			OnClick: func() {
				switch a.purgeTarget.kind {
				case "project":
					a.purgeTrashProject(a.purgeTarget.id)
				case "goal":
					a.purgeTrashGoal(a.purgeTarget.id)
				default:
					a.purgeTrashTask(a.purgeTarget.id)
				}
			},
		},
	)
}

// askPurge opens the confirmation for purging the named item.
func (a *App) askPurge(kind, id, title string) {
	a.purgeTarget = purgeRequest{kind: kind, id: id, title: title}
	a.purgePrompt.Set(true)
}

// dangerButtonStyle is a quiet button whose label is in the Danger color:
// an action that destroys, which should not invite a click.
var dangerButtonStyle = s.Of(quietButtonStyle, s.TextColor(s.Palette.Danger))
