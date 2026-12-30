// Command todo is the desktop app: a mygo native-UI window over the core and
// SQLite store, plus the persistent tray icon, global Quick Capture hotkey,
// the always-on-top Quick Capture panel, the morning Deadline notification
// and the login item.
//
// A development run can pass -seed N to create N example Tasks through core
// and quit without a window, for checking how the window scrolls with many
// of them; -seed-dir points that at another data directory.
package main

import (
	"context"
	"flag"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
	"todo/internal/datadir"
	"todo/internal/seed"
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
	seedN, seedDir, seeding := parseFlags(os.Args[1:])
	if seeding {
		// A negative count is refused by seed.Run rather than ignored, so a
		// mistyped -seed never opens the window on the real data directory.
		runSeed(seedN, seedDir)
		// The seed run is over: no window, tray icon or hotkey comes up.
		return
	}
	runApp()
}

// runApp is the desktop app: the window, the tray icon, the Quick Capture
// hotkey and the Deadline check, until the user quits.
func runApp() {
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
		setMainMenu(platform.MainMenuActions{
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

// parseFlags reads the development flags without disturbing a normal start:
// with no arguments, or with ones it does not know (a file the user opened
// with the app, a mistyped flag), the window opens as before. seeding says
// -seed was given; a negative count counts, so seed.Run refuses it instead
// of the window opening on the real data directory.
func parseFlags(args []string) (seedN int, seedDir string, seeding bool) {
	flags := flag.NewFlagSet("todo", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.IntVar(&seedN, "seed", 0, "开发用：创建 N 个示例任务后退出，不开窗口")
	flags.StringVar(&seedDir, "seed-dir", "", "开发用：-seed 的数据目录（默认为正式数据目录）")
	if err := flags.Parse(args); err != nil {
		// -h prints nothing here (output discarded); an unknown flag is not
		// worth refusing to start over.
		log.Printf("todo: ignoring arguments: %v", err)
		return 0, "", false
	}
	return seedN, seedDir, seedN != 0
}

// runSeed is todo -seed: N example Tasks in the data directory (the real
// one unless -seed-dir named another), then done. It opens no window, tray
// icon or hotkey, so it is safe to run while the app is, and logs where the
// Tasks went. main returns after it: the window never opens.
func runSeed(n int, dir string) {
	if dir == "" {
		var err error
		if dir, err = dataDir(); err != nil {
			log.Fatal(err)
		}
	}
	summary, err := seed.Run(context.Background(), seed.Options{N: n, Dir: dir})
	if err != nil {
		log.Fatal(err)
	}
	// The summary goes to stderr like every diagnostic of the app: the
	// Windows executable is a GUI program, whose output reaches a terminal
	// only when redirected, and errors go the same way.
	log.Printf("已在 %s 创建 %d 个任务（%d 个项目）：收件箱 %d（其中已完成 %d）、逾期 %d、今天 %d、本周 %d、本月 %d、项目 %d、子任务 %d",
		summary.Dir, summary.Tasks, summary.Projects,
		summary.Inbox, summary.Completed, summary.Overdue, summary.Today, summary.ThisWeek, summary.ThisMonth, summary.Project, summary.Subtask)
}

// setMainMenu gives the app its menu bar on macOS alone, where the menu bar
// belongs to the application and every app has one (备份… / 设置…). On
// Windows and Linux the window has none: the settings gear at the window's
// bottom corner and the settings window's 备份数据… do what the 文件 menu
// did, as a menu bar with a lone 文件 on top of the window was out of
// place.
func setMainMenu(actions platform.MainMenuActions) {
	if runtime.GOOS != "darwin" {
		return
	}
	mygo.App.SetMenu(platform.NewMainMenu(actions))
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

// dataDir is the local data directory: the one the user chose in the
// settings (datadir), or %LOCALAPPDATA%\todo on Windows and ~/.cache/todo
// elsewhere. It never sits in a cloud-synced folder unless the user put it
// there.
func dataDir() (string, error) {
	return datadir.Current()
}
