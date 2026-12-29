// Command todo is the desktop app: a mygo native-UI window over the core and
// SQLite store, plus the persistent tray icon, global Quick Capture hotkey,
// the always-on-top Quick Capture panel, the morning Deadline notification
// and the login item.
package main

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
	"todo/platform"
	"todo/store"
	appui "todo/ui"
)

const (
	quickCaptureWidth  = 520
	quickCaptureHeight = 108
	// deadlineCheckInterval is how often the morning Deadline check runs.
	deadlineCheckInterval = time.Minute
)

func main() {
	dir, err := dataDir()
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.Open(filepath.Join(dir, "todo.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	svc, err := core.New(core.Deps{
		Store:          st,
		Now:            time.Now,
		AttachmentsDir: filepath.Join(dir, "attachments"),
	})
	if err != nil {
		log.Fatal(err)
	}
	settings, err := svc.Settings(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// The login item follows the setting at every start, which also points it
	// at the executable's current path.
	autostart := platform.NewAutostart()
	if err := autostart.SetEnabled(settings.Autostart); err != nil {
		log.Printf("autostart: %v", err)
	}

	hotkey := platform.NewHotkey(platform.MygoShortcuts{})
	app, err := appui.NewApp(svc, platform.NewAttachmentHost())
	if err != nil {
		log.Fatal(err)
	}
	app.SetSystemHost(platform.NewSystemHost(hotkey, autostart, dir))

	// The morning Deadline check stops when the app quits.
	ctx, cancel := context.WithCancel(context.Background())
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) { cancel() })

	mygo.App.SetName("Todo")
	mygo.App.WhenReady(func() {
		// The morning Deadline check runs at once (the app may start after
		// 09:00) and then every minute until the app quits.
		go checkDeadlines(ctx, appui.NewDeadlineNotifier(svc, platform.NewNotifier()))

		var quickCaptureWin *mygo.Window
		capture, err := appui.NewCapture(svc, func(core.Task) {
			app.Reload()
		}, func() {
			if quickCaptureWin != nil {
				quickCaptureWin.Hide()
			}
		})
		if err != nil {
			log.Fatal(err)
		}

		mainWin := mygo.NewWindow(mygo.WindowOptions{
			Title:     "Todo",
			Width:     1060,
			Height:    720,
			MinWidth:  760,
			MinHeight: 480,
			Content:   mui.View(app.View),
		})
		setMainMenu(mainWin, platform.MainMenuActions{
			Settings: app.OpenSettings,
			Backup:   app.Backup,
		})

		quickCaptureWin = mygo.NewWindow(mygo.WindowOptions{
			Title:             "快速捕获",
			Width:             quickCaptureWidth,
			Height:            quickCaptureHeight,
			Hidden:            true,
			Frameless:         true,
			AlwaysOnTop:       true,
			SkipTaskbar:       true,
			DisableResize:     true,
			DisableMinimize:   true,
			DisableMaximize:   true,
			DisableFullScreen: true,
			Content:           mui.View(capture.View),
		})
		quickCaptureWin.OnClose(func(e *mygo.CloseEvent) {
			if !e.Quitting {
				e.PreventDefault()
				quickCaptureWin.Hide()
			}
		})

		showCapture := func() {
			capture.Begin()
			quickCaptureWin.Center()
			quickCaptureWin.Show()
			quickCaptureWin.Focus()
			capture.FocusInput()
		}

		tray, trayErr := platform.NewTray(platform.TrayActions{
			OpenMain: func() {
				mainWin.Show()
				mainWin.Focus()
			},
			QuickCapture: showCapture,
			Quit:         func() { mygo.App.Quit() },
		})
		if trayErr != nil {
			// Without the tray the Quit menu item is unreachable, so closing
			// the main window must still be able to end the app; the hotkey
			// still opens Quick Capture.
			log.Println("tray:", trayErr)
		} else {
			mygo.App.OnWillQuit(func(*mygo.QuitEvent) { tray.Destroy() })
			// Closing the main window keeps the tray icon and hotkey alive;
			// the tray's 打开主窗口 brings it back.
			mainWin.OnClose(func(e *mygo.CloseEvent) {
				if !e.Quitting {
					e.PreventDefault()
					mainWin.Hide()
				}
			})
			// Keep the app alive in the background while all windows are hidden.
			mygo.App.OnWindowAllClosed(func() {})
		}

		mygo.App.OnWillQuit(func(*mygo.QuitEvent) { hotkey.Close() })
		if err := hotkey.Bind(settings.GlobalHotkey, showCapture); err != nil {
			log.Printf("global shortcut %q: %v", settings.GlobalHotkey, err)
		}
	})
	err = mygo.App.Run()
	if err != nil {
		log.Fatal(err)
	}
}

// setMainMenu gives the main window its menu bar (备份… / 设置…). On macOS
// the menu bar belongs to the app, elsewhere to the window, so the frameless
// Quick Capture window gets none.
func setMainMenu(mainWin *mygo.Window, actions platform.MainMenuActions) {
	menu := platform.NewMainMenu(actions)
	if runtime.GOOS == "darwin" {
		mygo.App.SetMenu(menu)
		return
	}
	mainWin.SetMenu(menu)
}

// checkDeadlines runs the morning Deadline notification check until ctx is
// done.
func checkDeadlines(ctx context.Context, notifier *appui.DeadlineNotifier) {
	check := func() {
		if err := notifier.Check(ctx); err != nil {
			log.Printf("deadline notification: %v", err)
		}
	}
	check()
	ticker := time.NewTicker(deadlineCheckInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			check()
		}
	}
}

// dataDir is the local data directory: %LOCALAPPDATA%\todo on Windows,
// ~/.cache/todo elsewhere. It never sits in a cloud-synced folder.
func dataDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "todo"), nil
}
