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
// rebind it later, and Pause releases it while the user records a new one.
type Hotkey struct {
	registrar ShortcutRegistrar
	// active is the accelerator bound, or the empty string while none is;
	// while paused it is the accelerator Resume binds again.
	active string
	fn     func()
	paused bool
}

// NewHotkey builds a Hotkey over registrar.
func NewHotkey(registrar ShortcutRegistrar) *Hotkey {
	return &Hotkey{registrar: registrar}
}

// Bind registers accelerator and points it at fn, releasing the accelerator
// bound before. An empty accelerator or one the system refuses returns an
// error; a refused one leaves the accelerator bound before registered again
// (paused again when it was paused), or nothing bound when there was none.
func (h *Hotkey) Bind(accelerator string, fn func()) error {
	if accelerator == "" {
		return errors.New("platform: global hotkey is empty")
	}
	previous, previousFn, wasPaused := h.active, h.fn, h.paused
	if previous != "" && !wasPaused {
		h.registrar.Unregister(previous)
	}
	h.active, h.fn, h.paused = "", nil, false
	if err := h.registrar.Register(accelerator, fn); err != nil {
		if previous != "" {
			if wasPaused {
				h.active, h.fn, h.paused = previous, previousFn, true
			} else if h.registrar.Register(previous, previousFn) == nil {
				h.active, h.fn = previous, previousFn
			}
		}
		return err
	}
	h.active, h.fn = accelerator, fn
	return nil
}

// Rebind replaces the bound accelerator, keeping the callback it opens.
func (h *Hotkey) Rebind(accelerator string) error {
	if h.fn == nil {
		return errors.New("platform: global hotkey is not bound yet")
	}
	return h.Bind(accelerator, h.fn)
}

// Pause releases the bound accelerator so a shortcut recorder in the app
// hears the keys the system would otherwise run the hotkey on. Resume binds
// it again.
func (h *Hotkey) Pause() {
	if h.active != "" && !h.paused {
		h.registrar.Unregister(h.active)
		h.paused = true
	}
}

// Resume binds the accelerator Pause released again. It does nothing while
// nothing is paused; a system that refuses the accelerator leaves nothing
// bound.
func (h *Hotkey) Resume() error {
	if !h.paused {
		return nil
	}
	h.paused = false
	if h.active == "" {
		return nil
	}
	if err := h.registrar.Register(h.active, h.fn); err != nil {
		h.active, h.fn = "", nil
		return err
	}
	return nil
}

// Active returns the accelerator bound, or the empty string.
func (h *Hotkey) Active() string {
	return h.active
}

// Close releases the bound accelerator.
func (h *Hotkey) Close() {
	if h.active != "" && !h.paused {
		h.registrar.Unregister(h.active)
	}
	h.active, h.fn, h.paused = "", nil, false
}
