//go:build windows

package platform

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows/registry"
)

// autostartRunKey is the per-user registry key whose string values Windows
// runs at login (Task Manager's startup apps).
const autostartRunKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// WindowsAutostart manages the app's value in HKCU's Run key, pointing at
// the running executable.
type WindowsAutostart struct {
	exePath string
	err     error
}

// NewAutostart returns the login-item manager of this installation.
func NewAutostart() Autostart {
	exePath, err := os.Executable()
	return &WindowsAutostart{exePath: exePath, err: err}
}

// SetEnabled writes the Run value Todo as "<exe>", or deletes it. Deleting a
// value that is not there counts as disabled.
func (a *WindowsAutostart) SetEnabled(enabled bool) error {
	if a.err != nil {
		return fmt.Errorf("platform: autostart: locate executable: %w", a.err)
	}
	key, err := registry.OpenKey(registry.CURRENT_USER, autostartRunKey, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("platform: autostart: open Run key: %w", err)
	}
	defer key.Close()
	if enabled {
		if err := key.SetStringValue(autostartValueName, runCommand(a.exePath)); err != nil {
			return fmt.Errorf("platform: autostart: write Run value: %w", err)
		}
		return nil
	}
	if err := key.DeleteValue(autostartValueName); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return fmt.Errorf("platform: autostart: delete Run value: %w", err)
	}
	return nil
}
