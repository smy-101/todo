package platform

import (
	"slices"
	"testing"

	"github.com/egoist/mygo"
)

// fileMenuItems returns the items of the menu bar's 「文件」 submenu.
func fileMenuItems(t *testing.T) []*mygo.MenuItem {
	t.Helper()
	for _, item := range mainMenuItems(MainMenuActions{}) {
		if item.Label == "文件" {
			return item.Submenu
		}
	}
	t.Fatal("menu bar has no 文件 menu")
	return nil
}

func TestMainMenuFileHasBackupAndSettingsWithAccelerators(t *testing.T) {
	items := fileMenuItems(t)
	var labels []string
	for _, item := range items {
		if item.Type == mygo.MenuItemSeparator {
			labels = append(labels, "-")
			continue
		}
		labels = append(labels, item.Label)
		if item.Click == nil {
			t.Fatalf("menu item %q has no click handler", item.Label)
		}
	}
	if want := []string{"备份…", "-", "设置…"}; !slices.Equal(labels, want) {
		t.Errorf("文件 menu labels = %v, want %v", labels, want)
	}
	byID := map[string]*mygo.MenuItem{}
	for _, item := range items {
		byID[item.ID] = item
	}
	if got := byID["backup"]; got == nil || got.Label != "备份…" || got.Accelerator != "CmdOrCtrl+Alt+B" {
		t.Errorf("backup item = %+v, want 备份… with CmdOrCtrl+Alt+B", got)
	}
	if got := byID["settings"]; got == nil || got.Label != "设置…" || got.Accelerator != "CmdOrCtrl+Comma" {
		t.Errorf("settings item = %+v, want 设置… with CmdOrCtrl+Comma", got)
	}
}

func TestMainMenuItemsRouteClicksToActions(t *testing.T) {
	var routed []string
	var file *mygo.MenuItem
	for _, item := range mainMenuItems(MainMenuActions{
		Backup:   func() { routed = append(routed, "backup") },
		Settings: func() { routed = append(routed, "settings") },
	}) {
		if item.Label == "文件" {
			file = item
		}
	}
	if file == nil {
		t.Fatal("menu bar has no 文件 menu")
	}
	for _, sub := range file.Submenu {
		if sub.Click != nil {
			sub.Click(sub, nil)
		}
	}
	if want := []string{"backup", "settings"}; !slices.Equal(routed, want) {
		t.Errorf("menu callbacks = %v, want %v", routed, want)
	}

	// Actions left nil are tolerated.
	for _, sub := range fileMenuItems(t) {
		if sub.Click != nil {
			sub.Click(sub, nil)
		}
	}
}
