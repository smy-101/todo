package ui

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// SystemHost is the OS side of the settings window and Backup: rebinding
// the global Quick Capture shortcut (and pausing it while a new one is
// recorded), the login item, the save-file dialog, the data directory and
// its change (a directory picker, remembering the new location and starting
// the app again). platform.SystemHost is the production implementation;
// tests supply a fake.
type SystemHost interface {
	BindHotkey(accelerator string) error
	PauseHotkey()
	ResumeHotkey() error
	SaveFileDialog(name string) (string, error)
	SetAutostart(enabled bool) error
	DataDir() string
	// PickDirectory asks for a directory and returns it, or "" when the
	// user cancels.
	PickDirectory() (string, error)
	// SetDataDir records dir as the data directory for the app's next start.
	SetDataDir(dir string) error
	// Relaunch quits the app and starts it again.
	Relaunch()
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
// morning check. The data section shows the data directory, which can be
// changed (the app copies its data there and restarts), and makes the
// Backup, which the menu bar's 文件 menu offered before there was a settings
// button instead.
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
			})
			mui.Text("数据").Style(groupTitleStyle)
			mui.Form(func() {
				mui.Field("数据目录", func() {
					mui.Row().Style(fieldRowStyle).Children(func() {
						mui.Text(a.dataDirText()).Style(s.Grow(1), s.MinWidth(0), s.NoWrap(true))
						mui.Show(func() bool { return a.system != nil }, func() {
							mui.Button("更改…").OnClick(a.changeDataDir).Style(s.NoShrink(true))
						})
					})
				}).Description("数据库和附件保存在这里。更改后应用会把数据复制到新目录并重启；原目录的数据保留。")
				mui.Field("备份", func() {
					mui.Row().Children(func() { mui.Button("备份数据…").OnClick(a.Backup) })
				}).Description("生成 todo-backup-<日期>.zip：数据库的一致快照和全部附件。")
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

// dataDirText is what the settings window shows as the data directory.
func (a *App) dataDirText() string {
	if a.dataDir == "" {
		return "未配置"
	}
	return a.dataDir
}

// changeDataDir asks for a new data directory with the system's picker, off
// the main thread so the window stays responsive, and asks to confirm the
// change once one is chosen. Cancelling the picker does nothing. The picker
// itself is modal, so no second one opens while it is up.
func (a *App) changeDataDir() {
	if a.system == nil {
		a.showNotice("无法更改数据目录", "未配置目录选择器")
		return
	}
	c := a.ctx
	go func() {
		dir, err := a.system.PickDirectory()
		if err != nil {
			log.Printf("ui: data directory picker: %v", err)
			c.Post(func() { a.showNotice("无法更改数据目录", err.Error()) })
			return
		}
		if dir == "" {
			return
		}
		c.Post(func() { a.askRelocate(dir) })
	}()
}

// askRelocate checks the chosen directory and asks to confirm the change:
// the current directory and one that already holds a database are refused
// with the reason, anything else is put to the relocateDialog.
func (a *App) askRelocate(dir string) {
	dir = filepath.Clean(dir)
	if !filepath.IsAbs(dir) {
		a.showNotice("无法更改数据目录", "请选择一个完整的目录路径："+dir)
		return
	}
	if a.dataDir != "" && samePath(a.dataDir, dir) {
		a.showNotice("数据目录未更改", "选的就是当前目录："+dir)
		return
	}
	if _, err := os.Stat(filepath.Join(dir, "todo.db")); err == nil {
		a.showNotice("无法更改数据目录", dir+" 里已经有 todo.db。请换一个空目录，以免覆盖那里的数据。")
		return
	}
	a.relocateDir = dir
	a.relocatePrompt.Set(true)
}

// relocateDialog asks before copying the data set into another directory
// and restarting from there; 取消 has the focus, so Enter alone changes
// nothing.
func (a *App) relocateDialog() {
	mui.AlertDialog(
		a.relocatePrompt,
		"更改数据目录？",
		func() string {
			message := "应用会把全部数据（数据库和附件）复制到：\n" + a.relocateDir +
				"\n然后重启，并从新位置读取。当前目录里的数据原样保留，确认无误后可以自行删除。"
			if cloudSynced(a.relocateDir) {
				message += "\n\n注意：这个目录看起来由云盘同步管理，数据库放在那里可能被锁定或损坏。"
			}
			return message
		},
		mui.AlertButton{Label: "取消"},
		mui.AlertButton{Label: "复制并重启", OnClick: a.relocate},
	)
}

// relocate copies the data set into the chosen directory, records it as
// the data directory and relaunches the app, which then opens its data
// from there. The copy runs off the main thread; a failure at either step
// leaves the app on its current directory and says why, and nothing is
// switched until the copy is complete.
func (a *App) relocate() {
	if a.system == nil || a.dataDirBusy {
		return
	}
	dir := a.relocateDir
	a.dataDirBusy = true
	c := a.ctx
	go func() {
		err := a.svc.CopyDataTo(context.Background(), dir)
		if err == nil {
			err = a.system.SetDataDir(dir)
		}
		c.Post(func() {
			a.dataDirBusy = false
			if err != nil {
				log.Printf("ui: change data directory to %s: %v", dir, err)
				a.showNotice("无法更改数据目录", err.Error())
				return
			}
			a.settingsOpen.Set(false)
			a.system.Relaunch()
		})
	}()
}

// samePath reports whether a and b name the same directory, apart from
// separators and, on Windows, case.
func samePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// cloudSynced reports whether dir looks like it is managed by a cloud
// drive's sync client, where SQLite's locking is unreliable (ADR-0002).
func cloudSynced(dir string) bool {
	lower := strings.ToLower(filepath.ToSlash(dir))
	for _, mark := range []string{
		"onedrive", "dropbox", "icloud", "google drive", "googledrive",
		"nutstore", "坚果云", "baidunetdisk", "百度网盘", "aliyundrive", "阿里云盘",
	} {
		if strings.Contains(lower, mark) {
			return true
		}
	}
	return false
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
