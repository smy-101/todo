package platform

import (
	"errors"

	"github.com/egoist/mygo"
)

// ShortcutRegistrar is the thin seam over system-wide shortcut registration.
// MygoShortcuts is the production implementation; tests supply a fake.
type ShortcutRegistrar interface {
	Register(accelerator string, fn func()) error
	Unregister(accelerator string)
}

// MygoShortcuts registers global shortcuts through mygo.GlobalShortcut.
type MygoShortcuts struct{}

// Register claims accelerator system-wide and calls fn while the app is in
// the background.
func (MygoShortcuts) Register(accelerator string, fn func()) error {
	return mygo.GlobalShortcut.Register(accelerator, fn)
}

// Unregister releases accelerator.
func (MygoShortcuts) Unregister(accelerator string) {
	mygo.GlobalShortcut.Unregister(accelerator)
}

// Hotkey owns the single global shortcut that opens Quick Capture. Bind
// replaces the accelerator the app has registered so a settings change can
// rebind it later.
type Hotkey struct {
	registrar ShortcutRegistrar
	active    string
}

// NewHotkey builds a Hotkey over registrar.
func NewHotkey(registrar ShortcutRegistrar) *Hotkey {
	return &Hotkey{registrar: registrar}
}

// Bind registers accelerator and points it at fn, releasing the accelerator
// bound before. An empty accelerator or one the system refuses returns an
// error and leaves nothing bound.
func (h *Hotkey) Bind(accelerator string, fn func()) error {
	if accelerator == "" {
		return errors.New("platform: global hotkey is empty")
	}
	if h.active != "" {
		h.registrar.Unregister(h.active)
		h.active = ""
	}
	if err := h.registrar.Register(accelerator, fn); err != nil {
		return err
	}
	h.active = accelerator
	return nil
}

// Active returns the accelerator currently bound, or the empty string.
func (h *Hotkey) Active() string {
	return h.active
}

// Close releases the bound accelerator.
func (h *Hotkey) Close() {
	if h.active != "" {
		h.registrar.Unregister(h.active)
		h.active = ""
	}
}
