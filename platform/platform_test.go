package platform

import (
	"bytes"
	"errors"
	"image/png"
	"slices"
	"testing"
)

func TestTrayMenuHasThreeItemsWiredToActions(t *testing.T) {
	var called []string
	items := trayMenuItems(TrayActions{
		OpenMain:     func() { called = append(called, "open") },
		QuickCapture: func() { called = append(called, "capture") },
		Quit:         func() { called = append(called, "quit") },
	})
	var labels []string
	for _, item := range items {
		labels = append(labels, item.Label)
		if item.Click == nil {
			t.Fatalf("tray item %q has no click handler", item.Label)
		}
		item.Click(item, nil)
	}
	if want := []string{"打开主窗口", "快速捕获", "退出"}; !slices.Equal(labels, want) {
		t.Errorf("tray labels = %v, want %v", labels, want)
	}
	if want := []string{"open", "capture", "quit"}; !slices.Equal(called, want) {
		t.Errorf("tray callbacks = %v, want %v", called, want)
	}
}

func TestTrayIconIsAValidPNG(t *testing.T) {
	data := trayIconPNG()
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("decode tray icon: %v", err)
	}
	if img.Bounds().Dx() != 32 || img.Bounds().Dy() != 32 {
		t.Errorf("tray icon bounds = %v, want 32x32", img.Bounds())
	}
}

type fakeShortcuts struct {
	registered   []string
	unregistered []string
	fn           func()
	failOn       string
}

func (f *fakeShortcuts) Register(accelerator string, fn func()) error {
	if accelerator == f.failOn {
		return errors.New("taken")
	}
	f.registered = append(f.registered, accelerator)
	f.fn = fn
	return nil
}

func (f *fakeShortcuts) Unregister(accelerator string) {
	f.unregistered = append(f.unregistered, accelerator)
}

// TestHotkeyPauseResume covers the recorder flow of the settings window:
// the global shortcut is released while a new one is recorded, and bound
// again as recording stops, whatever came of it.
func TestHotkeyPauseResume(t *testing.T) {
	fake := &fakeShortcuts{}
	hotkey := NewHotkey(fake)
	calls := 0
	if err := hotkey.Bind("Alt+Space", func() { calls++ }); err != nil {
		t.Fatalf("bind: %v", err)
	}

	// Pausing without a recording, or resuming without a pause, changes nothing.
	hotkey.Resume()
	hotkey.Pause()
	hotkey.Pause()
	if want := []string{"Alt+Space"}; !slices.Equal(fake.unregistered, want) {
		t.Errorf("unregistered after pause = %v, want %v", fake.unregistered, want)
	}
	if hotkey.Active() != "Alt+Space" {
		t.Errorf("active while paused = %q, want Alt+Space kept for Resume", hotkey.Active())
	}

	// Escape: recording stops with no change, and the shortcut is bound again
	// with its callback.
	if err := hotkey.Resume(); err != nil {
		t.Fatalf("resume: %v", err)
	}
	if want := []string{"Alt+Space", "Alt+Space"}; !slices.Equal(fake.registered, want) {
		t.Errorf("registered after resume = %v, want %v", fake.registered, want)
	}
	fake.fn()
	if calls != 1 {
		t.Errorf("callback calls after resume = %d, want 1", calls)
	}

	// A recorded accelerator replaces the paused one at once, so the Resume
	// that ends the recording is a no-op.
	hotkey.Pause()
	if err := hotkey.Rebind("Ctrl+Alt+K"); err != nil {
		t.Fatalf("rebind while paused: %v", err)
	}
	if err := hotkey.Resume(); err != nil {
		t.Fatalf("resume after rebind: %v", err)
	}
	if hotkey.Active() != "Ctrl+Alt+K" {
		t.Errorf("active after rebind = %q, want Ctrl+Alt+K", hotkey.Active())
	}
	if want := []string{"Alt+Space", "Alt+Space", "Ctrl+Alt+K"}; !slices.Equal(fake.registered, want) {
		t.Errorf("registered after rebind = %v, want %v (no extra registration from Resume)", fake.registered, want)
	}

	// A refused rebind while paused keeps the paused accelerator, which the
	// Resume ending the recording binds again.
	hotkey.Pause()
	fake.failOn = "Ctrl+Shift+K"
	if err := hotkey.Rebind("Ctrl+Shift+K"); err == nil {
		t.Fatal("rebind to a taken accelerator succeeded")
	}
	if err := hotkey.Resume(); err != nil {
		t.Fatalf("resume after refused rebind: %v", err)
	}
	if hotkey.Active() != "Ctrl+Alt+K" {
		t.Errorf("active after refused rebind = %q, want Ctrl+Alt+K", hotkey.Active())
	}
	if want := []string{"Alt+Space", "Alt+Space", "Ctrl+Alt+K", "Ctrl+Alt+K"}; !slices.Equal(fake.registered, want) {
		t.Errorf("registered after refused rebind = %v, want %v", fake.registered, want)
	}

	// A system that refuses the accelerator on Resume leaves nothing bound.
	hotkey.Pause()
	fake.failOn = "Ctrl+Alt+K"
	if err := hotkey.Resume(); err == nil {
		t.Fatal("resume to a taken accelerator succeeded")
	}
	if hotkey.Active() != "" {
		t.Errorf("active after failed resume = %q, want empty", hotkey.Active())
	}
	hotkey.Close()
}

func TestHotkeyBindRebindsAndCloses(t *testing.T) {
	fake := &fakeShortcuts{}
	hotkey := NewHotkey(fake)
	calls := 0
	if err := hotkey.Bind("Alt+Space", func() { calls++ }); err != nil {
		t.Fatalf("bind default: %v", err)
	}
	if hotkey.Active() != "Alt+Space" {
		t.Errorf("active = %q, want Alt+Space", hotkey.Active())
	}
	fake.fn()
	if calls != 1 {
		t.Errorf("callback calls = %d, want 1", calls)
	}

	if err := hotkey.Bind("Ctrl+Alt+K", func() { calls += 10 }); err != nil {
		t.Fatalf("rebind: %v", err)
	}
	if hotkey.Active() != "Ctrl+Alt+K" {
		t.Errorf("active after rebind = %q, want Ctrl+Alt+K", hotkey.Active())
	}
	if want := []string{"Alt+Space"}; !slices.Equal(fake.unregistered, want) {
		t.Errorf("unregistered = %v, want %v", fake.unregistered, want)
	}
	if want := []string{"Alt+Space", "Ctrl+Alt+K"}; !slices.Equal(fake.registered, want) {
		t.Errorf("registered = %v, want %v", fake.registered, want)
	}

	fake.failOn = "Alt+Space"
	if err := hotkey.Bind("Alt+Space", func() {}); err == nil {
		t.Fatal("bind taken accelerator succeeded")
	}
	// A refused accelerator leaves the one bound before registered again, with
	// its callback, so a settings change that the system refuses costs nothing.
	if hotkey.Active() != "Ctrl+Alt+K" {
		t.Errorf("active after failed bind = %q, want Ctrl+Alt+K restored", hotkey.Active())
	}
	calls = 0
	fake.fn()
	if calls != 10 {
		t.Errorf("callback calls after failed bind = %d, want 10 from the restored callback", calls)
	}
	if want := []string{"Alt+Space", "Ctrl+Alt+K", "Ctrl+Alt+K"}; !slices.Equal(fake.registered, want) {
		t.Errorf("registered after failed bind = %v, want %v", fake.registered, want)
	}

	if err := hotkey.Bind("Ctrl+Shift+Space", func() {}); err != nil {
		t.Fatalf("bind after failure: %v", err)
	}
	hotkey.Close()
	if hotkey.Active() != "" {
		t.Errorf("active after close = %q, want empty", hotkey.Active())
	}
	if want := []string{"Alt+Space", "Ctrl+Alt+K", "Ctrl+Alt+K", "Ctrl+Shift+Space"}; !slices.Equal(fake.unregistered, want) {
		t.Errorf("unregistered after close = %v, want %v", fake.unregistered, want)
	}

	if err := NewHotkey(fake).Bind("", func() {}); err == nil {
		t.Error("Bind with empty accelerator succeeded")
	}
	if err := NewHotkey(fake).Rebind("Alt+Space"); err == nil {
		t.Error("Rebind before any Bind succeeded")
	}
}
