package core_test

import (
	"errors"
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
