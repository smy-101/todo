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
	if hotkey.Active() != "" {
		t.Errorf("active after failed bind = %q, want empty", hotkey.Active())
	}

	if err := hotkey.Bind("Ctrl+Shift+Space", func() {}); err != nil {
		t.Fatalf("bind after failure: %v", err)
	}
	hotkey.Close()
	if hotkey.Active() != "" {
		t.Errorf("active after close = %q, want empty", hotkey.Active())
	}
	if want := []string{"Alt+Space", "Ctrl+Alt+K", "Ctrl+Shift+Space"}; !slices.Equal(fake.unregistered, want) {
		t.Errorf("unregistered after close = %v, want %v", fake.unregistered, want)
	}

	if err := NewHotkey(fake).Bind("", func() {}); err == nil {
		t.Error("Bind with empty accelerator succeeded")
	}
}
