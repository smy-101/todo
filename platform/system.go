package platform

import "github.com/egoist/mygo"

// SystemHost is the thin OS wrapper behind the settings window and the
// Backup menu item: rebinding the global Quick Capture shortcut, pausing it
// while a new one is recorded, the login item, the save-file dialog and the
// data directory. Business rules live in core; this only wires the OS.
type SystemHost struct {
	hotkey    *Hotkey
	autostart Autostart
	dataDir   string
}

// NewSystemHost builds the SystemHost over the app's Hotkey, its login-item
// manager and the directory holding the database and attachments.
func NewSystemHost(hotkey *Hotkey, autostart Autostart, dataDir string) *SystemHost {
	return &SystemHost{hotkey: hotkey, autostart: autostart, dataDir: dataDir}
}

// BindHotkey replaces the global Quick Capture accelerator, keeping what it
// opens.
func (h *SystemHost) BindHotkey(accelerator string) error {
	return h.hotkey.Rebind(accelerator)
}

// PauseHotkey releases the global shortcut while a new one is recorded.
func (h *SystemHost) PauseHotkey() {
	h.hotkey.Pause()
}

// ResumeHotkey binds the paused global shortcut again.
func (h *SystemHost) ResumeHotkey() error {
	return h.hotkey.Resume()
}

// SaveFileDialog asks where to save a file named name and returns the chosen
// path, or "" when the user cancels.
func (h *SystemHost) SaveFileDialog(name string) (string, error) {
	return mygo.Dialog.Save(mygo.SaveDialogOptions{
		Title:       "备份",
		DefaultPath: name,
		Filters:     []mygo.FileFilter{{Name: "ZIP", Extensions: []string{"zip"}}},
	})
}

// SetAutostart makes the app launch at login, or not.
func (h *SystemHost) SetAutostart(enabled bool) error {
	return h.autostart.SetEnabled(enabled)
}

// DataDir is the directory holding the database and attachments.
func (h *SystemHost) DataDir() string {
	return h.dataDir
}
