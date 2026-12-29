package platform

import (
	"runtime"

	"github.com/egoist/mygo"
)

// Menu accelerators, in mygo's syntax; CmdOrCtrl is Command on macOS and
// Ctrl elsewhere, as the ui package's Cmd modifier.
const (
	// SettingsAccelerator opens the settings window from the menu.
	SettingsAccelerator = "CmdOrCtrl+Comma"
	// BackupAccelerator runs Backup from the menu. Ctrl+Alt+B rather than
	// Ctrl+Shift+B, which Chinese input methods such as Sogou Pinyin keep
	// for their emoji panel.
	BackupAccelerator = "CmdOrCtrl+Alt+B"
)

// MainMenuActions are the two things the menu bar's 「文件」 menu does.
type MainMenuActions struct {
	Backup   func()
	Settings func()
}

// NewMainMenu builds the main window's menu bar. It must be set on a window
// once the mygo app is ready.
func NewMainMenu(actions MainMenuActions) *mygo.Menu {
	return mygo.NewMenu(mainMenuItems(actions))
}

// mainMenuItems is the menu bar template: the app's role menus on macOS (so
// Cmd+Q and copy and paste keep working there), then 「文件」 with 备份…
// and 设置…, routed to the app's callbacks.
func mainMenuItems(actions MainMenuActions) []*mygo.MenuItem {
	call := func(fn func()) func(*mygo.MenuItem, *mygo.Window) {
		return func(*mygo.MenuItem, *mygo.Window) {
			if fn != nil {
				fn()
			}
		}
	}
	var items []*mygo.MenuItem
	if runtime.GOOS == "darwin" {
		items = append(items, &mygo.MenuItem{Role: mygo.RoleAppMenu})
	}
	items = append(items, &mygo.MenuItem{
		Label: "文件",
		Submenu: []*mygo.MenuItem{
			{
				ID:          "backup",
				Label:       "备份…",
				Accelerator: BackupAccelerator,
				Click:       call(actions.Backup),
			},
			mygo.Separator(),
			{
				ID:          "settings",
				Label:       "设置…",
				Accelerator: SettingsAccelerator,
				Click:       call(actions.Settings),
			},
		},
	})
	if runtime.GOOS == "darwin" {
		items = append(items,
			&mygo.MenuItem{Role: mygo.RoleEditMenu},
			&mygo.MenuItem{Role: mygo.RoleWindowMenu},
		)
	}
	return items
}
