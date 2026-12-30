package ui

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// SystemHost is the OS side of the settings window and Backup: rebinding
// the global Quick Capture shortcut (and pausing it while a new one is
// recorded), the login item, the save-file dialog and the data directory.
// platform.SystemHost is the production implementation; tests supply a fake.
type SystemHost interface {
	BindHotkey(accelerator string) error
	PauseHotkey()
	ResumeHotkey() error
	SaveFileDialog(name string) (string, error)
	SetAutostart(enabled bool) error
	DataDir() string
}

// SetSystemHost wires the OS side of the settings window and Backup. Without
// one, changing the hotkey or the login item persists the setting only and
// the actions that need the OS report that no host is configured.
func (a *App) SetSystemHost(host SystemHost) {
	a.system = host
}

// deadlineNotifyClock writes the time of day the Deadline notification goes
// out at, as the settings window shows it: 09:00.
func deadlineNotifyClock() string {
	hours := int(core.DeadlineNotifyAt / time.Hour)
	minutes := int(core.DeadlineNotifyAt%time.Hour) / int(time.Minute)
	return fmt.Sprintf("%02d:%02d", hours, minutes)
}

// OpenSettings loads the settings from core and opens the settings window;
// the menu bar's 设置… and Ctrl+, call it.
func (a *App) OpenSettings() {
	settings, err := a.svc.Settings(context.Background())
	if err != nil {
		log.Printf("ui: load settings: %v", err)
		return
	}
	a.loadSettingsInto(settings)
	a.dataDir = ""
	if a.system != nil {
		a.dataDir = a.system.DataDir()
	}
	a.settingsError.Set("")
	a.settingsOpen.Set(true)
}

func (a *App) loadSettingsInto(settings core.Settings) {
	a.weekStart.Set(string(settings.WeekStart))
	hotkey, err := mui.ParseKeyShortcut(settings.GlobalHotkey)
	if err != nil {
		// core only hands out accelerators ValidateGlobalHotkey accepted;
		// a key the framework cannot name leaves the field empty.
		hotkey = mui.KeyShortcut{}
	}
	a.globalHotkey.Set(hotkey)
	a.autostart.Set(settings.Autostart)
	a.deadlineNotify.Set(settings.DeadlineNotify)
}

// settingsDialog is the settings window. Every change applies at once and is
// persisted by core: the week start feeds This Week, This Month and
// Rollover; a recorded hotkey rebinds the global shortcut; the login item
// follows its switch; the Deadline notification switch is read by the next
// morning check. The data directory is shown read-only.
func (a *App) settingsDialog() {
	mui.Dialog(a.settingsOpen, func(panel mui.Element) {
		panel.Style(s.Width(520))
		mui.Column().Style(s.Width(s.Fill), s.Gap(space4)).Children(func() {
			mui.Text("设置").Style(s.FontSize(fontSubtitle), s.FontWeight(s.Bold))
			mui.Form(func() {
				mui.Field("周起始日", func() { a.weekStartSelect() })
				mui.Field("全局热键", func() {
					mui.ShortcutRecorder(a.globalHotkey).
						Placeholder("按下新的快捷键").
						OnRecording(a.onHotkeyRecording).
						OnChange(a.onGlobalHotkeyChange)
				})
				mui.Field("开机自启", func() {
					mui.Switch(a.autostart, "").OnChange(a.onAutostartChange)
				})
				mui.Field("截止日通知", func() {
					mui.Switch(a.deadlineNotify, "").OnChange(a.onDeadlineNotifyChange)
				}).Description("截止日当天 " + deadlineNotifyClock() + " 提醒一次当天到期的任务；计划日不提醒。")
				mui.Field("数据目录", func() { mui.Text(a.dataDir) })
			})
			mui.Show(func() bool { return a.settingsError.Get() != "" }, func() {
				mui.Text(func() string { return a.settingsError.Get() }).
					Style(s.FontSize(fontCaption), s.TextColor(s.Palette.Danger))
			})
			mui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End)).Children(func() {
				mui.Button("关闭").OnClick(func() { a.settingsOpen.Set(false) })
			})
		})
	})
}

// onHotkeyRecording releases the global shortcut while the user records a
// new one, so the recorder hears the keys, and binds it again afterwards.
func (a *App) onHotkeyRecording(recording bool) {
	if a.system == nil {
		return
	}
	if recording {
		a.system.PauseHotkey()
		return
	}
	if err := a.system.ResumeHotkey(); err != nil {
		log.Printf("ui: resume global hotkey: %v", err)
	}
}

// onGlobalHotkeyChange applies a recorded hotkey: the system gets the new
// accelerator first, so a taken one changes nothing, then core persists it.
// A cleared hotkey is refused; the field goes back to the stored one.
func (a *App) onGlobalHotkeyChange() {
	ctx := context.Background()
	settings, err := a.svc.Settings(ctx)
	if err != nil {
		log.Printf("ui: load settings: %v", err)
		return
	}
	accelerator := a.globalHotkey.Peek().Accelerator()
	if accelerator == "" {
		a.settingsError.Set("全局热键不能为空")
		a.resetHotkeyRecorder(settings.GlobalHotkey)
		return
	}
	if a.system != nil {
		if err := a.system.BindHotkey(accelerator); err != nil {
			a.settingsError.Set("无法绑定热键 " + accelerator + "：" + err.Error())
			a.resetHotkeyRecorder(settings.GlobalHotkey)
			return
		}
	}
	if _, err := a.svc.SetGlobalHotkey(ctx, accelerator); err != nil {
		a.settingsError.Set("无法保存热键：" + err.Error())
		return
	}
	a.settingsError.Set("")
}

func (a *App) resetHotkeyRecorder(accelerator string) {
	hotkey, err := mui.ParseKeyShortcut(accelerator)
	if err != nil {
		hotkey = mui.KeyShortcut{}
	}
	a.globalHotkey.Set(hotkey)
}

// onAutostartChange writes the login item first, so a system that cannot
// change it leaves the switch where it was, then persists the setting.
func (a *App) onAutostartChange() {
	enabled := a.autostart.Peek()
	if a.system != nil {
		if err := a.system.SetAutostart(enabled); err != nil {
			a.settingsError.Set("无法设置开机自启：" + err.Error())
			a.autostart.Set(!enabled)
			return
		}
	}
	a.persistSwitch(a.svc.SetAutostart, enabled)
}

// onDeadlineNotifyChange persists the Deadline notification switch; the
// next morning check reads it.
func (a *App) onDeadlineNotifyChange() {
	a.persistSwitch(a.svc.SetDeadlineNotify, a.deadlineNotify.Peek())
}

func (a *App) persistSwitch(set func(context.Context, bool) (core.Settings, error), enabled bool) {
	if _, err := set(context.Background(), enabled); err != nil {
		a.settingsError.Set("无法保存设置：" + err.Error())
		return
	}
	a.settingsError.Set("")
}

// noticeDialog is the app-wide notice, such as a finished Backup or an
// Attachment that cannot be opened.
func (a *App) noticeDialog() {
	mui.AlertDialog(
		a.notice,
		a.noticeTop,
		a.noticeMsg,
		mui.AlertButton{Label: "知道了"},
	)
}

// Backup asks where to save the Backup zip and writes it there, off the main
// thread so the window stays responsive during the dialog and the zip. The
// menu bar's 备份… and Ctrl+Alt+B call it; while one runs, another request is
// ignored. Cancelling the dialog does nothing; the outcome shows as a notice.
func (a *App) Backup() {
	if a.system == nil {
		a.showNotice("无法备份", "未配置备份位置选择器")
		return
	}
	if a.backupBusy {
		return
	}
	a.backupBusy = true
	// The menu bar calls this outside the window's handlers, where Current
	// would panic; the context was taken as the view was made.
	c := a.ctx
	name := "todo-backup-" + a.svc.TodayDate() + ".zip"
	// finish runs on the main thread once the Backup is over.
	finish := func(notice func()) {
		c.Post(func() {
			a.backupBusy = false
			if notice != nil {
				notice()
			}
		})
	}
	go func() {
		path, err := a.system.SaveFileDialog(name)
		if err != nil {
			log.Printf("ui: backup save dialog: %v", err)
			finish(func() { a.showNotice("无法备份", err.Error()) })
			return
		}
		if path == "" {
			finish(nil)
			return
		}
		path = withZIPExtension(path)
		if err := a.writeBackup(path); err != nil {
			log.Printf("ui: backup to %s: %v", path, err)
			finish(func() { a.showNotice("备份失败", err.Error()) })
			return
		}
		finish(func() { a.showNotice("备份完成", path) })
	}()
}

// writeBackup writes the Backup zip to path; a failed Backup leaves no
// partial file behind.
func (a *App) writeBackup(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := a.svc.Backup(context.Background(), f); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return err
	}
	return f.Close()
}

// withZIPExtension makes sure the chosen path ends in .zip.
func withZIPExtension(path string) string {
	if !strings.EqualFold(filepath.Ext(path), ".zip") {
		return path + ".zip"
	}
	return path
}
