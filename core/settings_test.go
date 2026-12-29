package core_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"todo/core"
	"todo/store"
)

func TestGlobalHotkeySettingDefaultsPersistsAndPreservesOtherSettings(t *testing.T) {
	f := newFixture(t)

	if core.DefaultGlobalHotkey != "Alt+Space" {
		t.Errorf("DefaultGlobalHotkey = %q, want Alt+Space", core.DefaultGlobalHotkey)
	}
	settings, err := f.svc.Settings(t.Context())
	if err != nil {
		t.Fatalf("settings: %v", err)
	}
	if settings.GlobalHotkey != "Alt+Space" {
		t.Errorf("default global hotkey = %q, want Alt+Space", settings.GlobalHotkey)
	}
	if settings.WeekStart != core.WeekStartMonday {
		t.Errorf("default week start = %q, want monday", settings.WeekStart)
	}

	if _, err := f.svc.SetWeekStart(t.Context(), core.WeekStartSunday); err != nil {
		t.Fatalf("set week start: %v", err)
	}
	settings, err = f.svc.SetGlobalHotkey(t.Context(), "  Ctrl+Alt+K  ")
	if err != nil {
		t.Fatalf("set global hotkey: %v", err)
	}
	if settings.GlobalHotkey != "Ctrl+Alt+K" {
		t.Errorf("global hotkey = %q, want trimmed Ctrl+Alt+K", settings.GlobalHotkey)
	}
	if settings.WeekStart != core.WeekStartSunday {
		t.Errorf("week start after hotkey change = %q, want sunday preserved", settings.WeekStart)
	}

	settings, err = f.svc.SetWeekStart(t.Context(), core.WeekStartSaturday)
	if err != nil {
		t.Fatalf("set week start again: %v", err)
	}
	if settings.GlobalHotkey != "Ctrl+Alt+K" {
		t.Errorf("global hotkey after week start change = %q, want Ctrl+Alt+K preserved", settings.GlobalHotkey)
	}

	if _, err := f.svc.SetGlobalHotkey(t.Context(), "   "); !errors.Is(err, core.ErrInvalidGlobalHotkey) {
		t.Errorf("set empty global hotkey err = %v, want ErrInvalidGlobalHotkey", err)
	}

	if err := f.store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}
	reopened, err := store.Open(f.dbPath)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	svc, err := core.New(core.Deps{
		Store: reopened,
		Now:   func() time.Time { return f.now },
	})
	if err != nil {
		t.Fatalf("new core service: %v", err)
	}
	settings, err = svc.Settings(t.Context())
	if err != nil {
		t.Fatalf("settings after reopen: %v", err)
	}
	if settings.GlobalHotkey != "Ctrl+Alt+K" {
		t.Errorf("global hotkey after reopen = %q, want Ctrl+Alt+K", settings.GlobalHotkey)
	}
	if settings.WeekStart != core.WeekStartSaturday {
		t.Errorf("week start after reopen = %q, want saturday", settings.WeekStart)
	}
}

func TestAutostartAndDeadlineNotifyDefaultOnAndToggle(t *testing.T) {
	f := newFixture(t)

	settings, err := f.svc.Settings(t.Context())
	if err != nil {
		t.Fatalf("settings: %v", err)
	}
	if !settings.Autostart || !settings.DeadlineNotify {
		t.Fatalf("default autostart = %v, deadline notify = %v, want both on", settings.Autostart, settings.DeadlineNotify)
	}

	settings, err = f.svc.SetAutostart(t.Context(), false)
	if err != nil {
		t.Fatalf("set autostart: %v", err)
	}
	if settings.Autostart || !settings.DeadlineNotify {
		t.Errorf("after autostart off: autostart = %v, deadline notify = %v, want off / on", settings.Autostart, settings.DeadlineNotify)
	}
	settings, err = f.svc.SetDeadlineNotify(t.Context(), false)
	if err != nil {
		t.Fatalf("set deadline notify: %v", err)
	}
	if settings.Autostart || settings.DeadlineNotify {
		t.Errorf("after deadline notify off: autostart = %v, deadline notify = %v, want off / off", settings.Autostart, settings.DeadlineNotify)
	}
	// The switches leave the other settings alone.
	if settings.WeekStart != core.WeekStartMonday || settings.GlobalHotkey != "Alt+Space" {
		t.Errorf("week start / hotkey changed by switches: %+v", settings)
	}
	settings, err = f.svc.SetAutostart(t.Context(), true)
	if err != nil {
		t.Fatalf("set autostart again: %v", err)
	}
	if !settings.Autostart || settings.DeadlineNotify {
		t.Errorf("after autostart on: autostart = %v, deadline notify = %v, want on / off", settings.Autostart, settings.DeadlineNotify)
	}

	// Reopening the database keeps every switch where it was left.
	if err := f.store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}
	reopened, err := store.Open(f.dbPath)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	svc, err := core.New(core.Deps{Store: reopened, Now: func() time.Time { return f.now }})
	if err != nil {
		t.Fatalf("new core service: %v", err)
	}
	settings, err = svc.Settings(t.Context())
	if err != nil {
		t.Fatalf("settings after reopen: %v", err)
	}
	if !settings.Autostart || settings.DeadlineNotify {
		t.Errorf("after reopen: autostart = %v, deadline notify = %v, want on / off", settings.Autostart, settings.DeadlineNotify)
	}
}

func TestGlobalHotkeyValidation(t *testing.T) {
	valid := []string{
		"Alt+Space", "Ctrl+Alt+K", "Ctrl+Shift+Space", "Shift+F9", "F9", "Ctrl+Comma",
		"ctrl + alt + k", "Ctrl++", "Super+Shift+K", "CmdOrCtrl+Alt+Delete", "Ctrl+Num5",
	}
	for _, accelerator := range valid {
		got, err := core.ValidateGlobalHotkey(accelerator)
		if err != nil {
			t.Errorf("ValidateGlobalHotkey(%q) err = %v, want accepted", accelerator, err)
			continue
		}
		if want := strings.TrimSpace(accelerator); got != want {
			t.Errorf("ValidateGlobalHotkey(%q) = %q, want trimmed %q", accelerator, got, want)
		}
	}
	invalid := []string{
		"", "   ", "+", "Ctrl+", "Ctrl", "Ctrl++K", "K", "Shift+K", "Foo+K", "Ctrl+Shift",
		"Ctrl+FooBar", "F25", "Ctrl+K+M", "Ctrl + +K", "Alt+Space K",
	}
	for _, accelerator := range invalid {
		if _, err := core.ValidateGlobalHotkey(accelerator); !errors.Is(err, core.ErrInvalidGlobalHotkey) {
			t.Errorf("ValidateGlobalHotkey(%q) err = %v, want ErrInvalidGlobalHotkey", accelerator, err)
		}
	}

	// The setter refuses them too, and a stored accelerator the app cannot
	// read falls back to the default instead of failing every settings read.
	f := newFixture(t)
	for _, accelerator := range invalid {
		if _, err := f.svc.SetGlobalHotkey(t.Context(), accelerator); !errors.Is(err, core.ErrInvalidGlobalHotkey) {
			t.Errorf("SetGlobalHotkey(%q) err = %v, want ErrInvalidGlobalHotkey", accelerator, err)
		}
	}
	settings, err := f.svc.SetGlobalHotkey(t.Context(), "Ctrl+Shift+K")
	if err != nil {
		t.Fatalf("set valid hotkey: %v", err)
	}
	if settings.GlobalHotkey != "Ctrl+Shift+K" {
		t.Errorf("global hotkey = %q, want Ctrl+Shift+K", settings.GlobalHotkey)
	}
	if err := f.store.SetSetting(t.Context(), "global_hotkey", "K"); err != nil {
		t.Fatalf("store bad hotkey: %v", err)
	}
	settings, err = f.svc.Settings(t.Context())
	if err != nil {
		t.Fatalf("settings with bad stored hotkey: %v", err)
	}
	if settings.GlobalHotkey != core.DefaultGlobalHotkey {
		t.Errorf("global hotkey with bad stored value = %q, want default %q", settings.GlobalHotkey, core.DefaultGlobalHotkey)
	}
}
