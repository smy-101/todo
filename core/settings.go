package core

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"todo/internal/uuid"
)

// WeekStart names the weekday a week starts on.
type WeekStart string

const (
	WeekStartMonday   WeekStart = "monday"
	WeekStartSunday   WeekStart = "sunday"
	WeekStartSaturday WeekStart = "saturday"
)

// Setting keys of the setting rows holding the user's preferences. The rows
// are local to this installation and never reach the outbox.
const (
	// weekStartSettingKey is the setting row holding the week-start day.
	weekStartSettingKey = "week_start"
	// globalHotkeySettingKey is the setting row holding the global Quick Capture
	// shortcut.
	globalHotkeySettingKey = "global_hotkey"
	// autostartSettingKey is the setting row holding whether the app launches at
	// login, as "1" or "0".
	autostartSettingKey = "autostart"
	// deadlineNotifySettingKey is the setting row holding whether the morning
	// Deadline notification is on, as "1" or "0".
	deadlineNotifySettingKey = "deadline_notify"
	// sidebarViewsSettingKey is the setting row holding the ids of the Views
	// the sidebar shows, comma-separated.
	sidebarViewsSettingKey = "sidebar_views"
	// customViewsSettingKey is the setting row holding the user's custom
	// dated Views as a JSON array.
	customViewsSettingKey = "custom_views"
)

// DefaultGlobalHotkey is the global shortcut a fresh install binds to Quick
// Capture.
const DefaultGlobalHotkey = "Alt+Space"

// DefaultSidebarViews are the Views the sidebar shows before the user
// customizes it: Inbox, Today and Upcoming. Every other View can be added
// from the sidebar's 自定义视图 dialog.
var DefaultSidebarViews = []string{"inbox", "today", "upcoming"}

// sidebarViewOrder is the order Views appear in the sidebar, whatever order
// the setting names them in. It is the same order ui's fixed Views use.
var sidebarViewOrder = []string{
	"inbox", "today", "week", "month", "upcoming", "anytime", "review", "completed", "trash",
}

// Weekday returns the time.Weekday the setting names. An unknown value is
// treated as Monday, the default.
func (w WeekStart) Weekday() time.Weekday {
	switch w {
	case WeekStartSunday:
		return time.Sunday
	case WeekStartSaturday:
		return time.Saturday
	default:
		return time.Monday
	}
}

// Label returns the Simplified Chinese name of the day, as the settings
// control shows it: 周一 / 周日 / 周六.
func (w WeekStart) Label() string {
	switch w {
	case WeekStartSunday:
		return "周日"
	case WeekStartSaturday:
		return "周六"
	default:
		return "周一"
	}
}

// ParseWeekStart parses a week-start setting value. Only Monday, Sunday and
// Saturday are supported; anything else is refused with ErrInvalidWeekStart.
func ParseWeekStart(value string) (WeekStart, error) {
	switch WeekStart(value) {
	case WeekStartMonday, WeekStartSunday, WeekStartSaturday:
		return WeekStart(value), nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidWeekStart, value)
	}
}

// CustomView is a user-defined dated View: a named range of local calendar
// days, both ends included, whose Planned Tasks it lists like This Week
// lists a week. The range is free: Start and End are chosen by the user
// rather than fixed by a preset.
type CustomView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Start string `json:"start"`
	End   string `json:"end"`
}

// NewCustomView is a CustomView before core gives it an id.
type NewCustomView struct {
	Name  string
	Start string
	End   string
}

// Settings are the user's persisted preferences.
type Settings struct {
	// WeekStart is the day a week starts on. The default is Monday.
	WeekStart WeekStart
	// GlobalHotkey is the system-wide accelerator that opens Quick Capture.
	// The default is Alt+Space.
	GlobalHotkey string
	// Autostart says the app launches at login. The default is on.
	Autostart bool
	// DeadlineNotify says a system notification goes out on the morning of a
	// Task's Deadline. The default is on.
	DeadlineNotify bool
	// SidebarViews are the ids of the Views the sidebar shows, in the order
	// the sidebar lists them: Inbox, Today and Upcoming by default, others
	// added or removed by the user.
	SidebarViews []string
	// CustomViews are the user's named dated Views, each a free range of
	// local calendar days, in the order the sidebar lists them.
	CustomViews []CustomView
}

// defaultSettings is what a fresh install starts from: weeks begin on Monday,
// Quick Capture is bound to Alt+Space, the app launches at login and Deadline
// notifications are on.
func defaultSettings() Settings {
	return Settings{
		WeekStart:      WeekStartMonday,
		GlobalHotkey:   DefaultGlobalHotkey,
		Autostart:      true,
		DeadlineNotify: true,
		SidebarViews:   append([]string(nil), DefaultSidebarViews...),
	}
}

// NormalizeSidebarViews checks that ids name known Views and returns them
// without duplicates, in sidebar order. An empty list or an unknown id is
// refused with ErrInvalidSidebarViews.
func NormalizeSidebarViews(ids []string) ([]string, error) {
	selected := make(map[string]bool, len(ids))
	for _, raw := range ids {
		id := strings.TrimSpace(raw)
		known := false
		for _, candidate := range sidebarViewOrder {
			if id == candidate {
				known = true
				break
			}
		}
		if !known {
			return nil, fmt.Errorf("%w: %q", ErrInvalidSidebarViews, raw)
		}
		selected[id] = true
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("%w: no view chosen", ErrInvalidSidebarViews)
	}
	out := make([]string, 0, len(selected))
	for _, id := range sidebarViewOrder {
		if selected[id] {
			out = append(out, id)
		}
	}
	return out, nil
}

// Settings returns the user's settings, with defaults filled in. A setting
// row that was never written, or that holds a value the app does not
// understand, yields its default.
func (s *Service) Settings(ctx context.Context) (Settings, error) {
	settings := defaultSettings()
	rawWeekStart, err := s.store.GetSetting(ctx, weekStartSettingKey)
	if err != nil {
		return Settings{}, fmt.Errorf("core: read settings: %w", err)
	}
	if rawWeekStart != "" {
		weekStart, err := ParseWeekStart(rawWeekStart)
		if err != nil {
			return Settings{}, fmt.Errorf("core: read settings: %w", err)
		}
		settings.WeekStart = weekStart
	}
	rawHotkey, err := s.store.GetSetting(ctx, globalHotkeySettingKey)
	if err != nil {
		return Settings{}, fmt.Errorf("core: read settings: %w", err)
	}
	if hotkey, err := ValidateGlobalHotkey(rawHotkey); err == nil {
		settings.GlobalHotkey = hotkey
	}
	autostart, err := boolSetting(ctx, s.store, autostartSettingKey, settings.Autostart)
	if err != nil {
		return Settings{}, fmt.Errorf("core: read settings: %w", err)
	}
	settings.Autostart = autostart
	deadlineNotify, err := boolSetting(ctx, s.store, deadlineNotifySettingKey, settings.DeadlineNotify)
	if err != nil {
		return Settings{}, fmt.Errorf("core: read settings: %w", err)
	}
	settings.DeadlineNotify = deadlineNotify
	rawSidebarViews, err := s.store.GetSetting(ctx, sidebarViewsSettingKey)
	if err != nil {
		return Settings{}, fmt.Errorf("core: read settings: %w", err)
	}
	if rawSidebarViews != "" {
		// A stored value the app cannot read falls back to the default, as
		// every other setting does.
		if views, parseErr := NormalizeSidebarViews(strings.Split(rawSidebarViews, ",")); parseErr == nil {
			settings.SidebarViews = views
		}
	}
	rawCustomViews, err := s.store.GetSetting(ctx, customViewsSettingKey)
	if err != nil {
		return Settings{}, fmt.Errorf("core: read settings: %w", err)
	}
	if rawCustomViews != "" {
		if views, parseErr := parseCustomViews(rawCustomViews); parseErr == nil {
			settings.CustomViews = views
		}
	}
	return settings, nil
}

// SetWeekStart changes the day weeks start on and persists it. The change
// takes effect immediately in This Week, This Month and Rollover.
func (s *Service) SetWeekStart(ctx context.Context, weekStart WeekStart) (Settings, error) {
	parsed, err := ParseWeekStart(string(weekStart))
	if err != nil {
		return Settings{}, fmt.Errorf("core: set week start: %w", err)
	}
	if err := s.store.SetSetting(ctx, weekStartSettingKey, string(parsed)); err != nil {
		return Settings{}, fmt.Errorf("core: set week start: %w", err)
	}
	return s.Settings(ctx)
}

// SetSidebarViews changes which Views the sidebar shows, in sidebar order,
// and persists it. Unknown ids or an empty list are refused with
// ErrInvalidSidebarViews.
func (s *Service) SetSidebarViews(ctx context.Context, ids []string) (Settings, error) {
	views, err := NormalizeSidebarViews(ids)
	if err != nil {
		return Settings{}, fmt.Errorf("core: set sidebar views: %w", err)
	}
	if err := s.store.SetSetting(ctx, sidebarViewsSettingKey, strings.Join(views, ",")); err != nil {
		return Settings{}, fmt.Errorf("core: set sidebar views: %w", err)
	}
	return s.Settings(ctx)
}

// AddCustomView creates a named free-range dated View and persists it. The
// name must be non-empty and unique among the custom Views, both dates must
// be YYYY-MM-DD with Start no later than End; anything else is refused with
// ErrInvalidCustomView.
func (s *Service) AddCustomView(ctx context.Context, in NewCustomView) (Settings, error) {
	views, err := s.customViews(ctx)
	if err != nil {
		return Settings{}, err
	}
	view, err := normalizeCustomView(CustomView{
		ID:    uuid.New(),
		Name:  in.Name,
		Start: in.Start,
		End:   in.End,
	})
	if err != nil {
		return Settings{}, fmt.Errorf("core: add custom view: %w", err)
	}
	views = append(views, view)
	if _, err := normalizeCustomViews(views); err != nil {
		return Settings{}, fmt.Errorf("core: add custom view: %w", err)
	}
	if err := s.writeCustomViews(ctx, views); err != nil {
		return Settings{}, fmt.Errorf("core: add custom view: %w", err)
	}
	return s.Settings(ctx)
}

// UpdateCustomView changes the name or date range of a custom View and
// persists it. An unknown id is refused with ErrNotFound; an invalid name
// or range with ErrInvalidCustomView.
func (s *Service) UpdateCustomView(ctx context.Context, view CustomView) (Settings, error) {
	views, err := s.customViews(ctx)
	if err != nil {
		return Settings{}, err
	}
	at := -1
	for i := range views {
		if views[i].ID == view.ID {
			at = i
			break
		}
	}
	if at < 0 {
		return Settings{}, fmt.Errorf("core: update custom view: %s: %w", view.ID, ErrNotFound)
	}
	normalized, err := normalizeCustomView(view)
	if err != nil {
		return Settings{}, fmt.Errorf("core: update custom view: %w", err)
	}
	views[at] = normalized
	if _, err := normalizeCustomViews(views); err != nil {
		return Settings{}, fmt.Errorf("core: update custom view: %w", err)
	}
	if err := s.writeCustomViews(ctx, views); err != nil {
		return Settings{}, fmt.Errorf("core: update custom view: %w", err)
	}
	return s.Settings(ctx)
}

// DeleteCustomView removes a custom View from the settings. Deleting an
// unknown id is a no-op, so a stale action cannot fail or remove another
// View.
func (s *Service) DeleteCustomView(ctx context.Context, id string) (Settings, error) {
	views, err := s.customViews(ctx)
	if err != nil {
		return Settings{}, err
	}
	kept := make([]CustomView, 0, len(views))
	for _, view := range views {
		if view.ID != id {
			kept = append(kept, view)
		}
	}
	if err := s.writeCustomViews(ctx, kept); err != nil {
		return Settings{}, fmt.Errorf("core: delete custom view: %w", err)
	}
	return s.Settings(ctx)
}

// customViews reads the stored custom Views; an unreadable value yields
// none, as Settings does.
func (s *Service) customViews(ctx context.Context) ([]CustomView, error) {
	raw, err := s.store.GetSetting(ctx, customViewsSettingKey)
	if err != nil {
		return nil, fmt.Errorf("core: read custom views: %w", err)
	}
	if raw == "" {
		return nil, nil
	}
	views, err := parseCustomViews(raw)
	if err != nil {
		return nil, nil
	}
	return views, nil
}

func (s *Service) writeCustomViews(ctx context.Context, views []CustomView) error {
	if views == nil {
		views = []CustomView{}
	}
	raw, err := json.Marshal(views)
	if err != nil {
		return fmt.Errorf("core: encode custom views: %w", err)
	}
	return s.store.SetSetting(ctx, customViewsSettingKey, string(raw))
}

func parseCustomViews(raw string) ([]CustomView, error) {
	var views []CustomView
	if err := json.Unmarshal([]byte(raw), &views); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidCustomView, err)
	}
	if len(views) == 0 {
		return nil, nil
	}
	return normalizeCustomViews(views)
}

// normalizeCustomViews trims and checks each View and refuses duplicate ids
// or names. The order of views is kept, since the sidebar lists them in the
// user's order.
func normalizeCustomViews(views []CustomView) ([]CustomView, error) {
	out := make([]CustomView, 0, len(views))
	ids := make(map[string]bool, len(views))
	names := make(map[string]bool, len(views))
	for _, raw := range views {
		view, err := normalizeCustomView(raw)
		if err != nil {
			return nil, err
		}
		if ids[view.ID] {
			return nil, fmt.Errorf("%w: duplicate id %q", ErrInvalidCustomView, view.ID)
		}
		ids[view.ID] = true
		key := strings.ToLower(view.Name)
		if names[key] {
			return nil, fmt.Errorf("%w: duplicate name %q", ErrInvalidCustomView, view.Name)
		}
		names[key] = true
		out = append(out, view)
	}
	return out, nil
}

func normalizeCustomView(view CustomView) (CustomView, error) {
	view.ID = strings.TrimSpace(view.ID)
	view.Name = strings.TrimSpace(view.Name)
	if view.ID == "" {
		return CustomView{}, fmt.Errorf("%w: empty id", ErrInvalidCustomView)
	}
	if view.Name == "" {
		return CustomView{}, fmt.Errorf("%w: empty name", ErrInvalidCustomView)
	}
	start, err := parseCalendarDate(view.Start)
	if err != nil {
		return CustomView{}, fmt.Errorf("%w: start %v", ErrInvalidCustomView, err)
	}
	end, err := parseCalendarDate(view.End)
	if err != nil {
		return CustomView{}, fmt.Errorf("%w: end %v", ErrInvalidCustomView, err)
	}
	if start.After(end) {
		return CustomView{}, fmt.Errorf("%w: start %s after end %s", ErrInvalidCustomView, view.Start, view.End)
	}
	return view, nil
}

// SetGlobalHotkey changes the global Quick Capture accelerator and persists
// it. The accelerator is trimmed and checked with ValidateGlobalHotkey; one
// that does not pass is refused with ErrInvalidGlobalHotkey. Registering the
// accelerator with the system is the caller's job (platform); core only
// stores it.
func (s *Service) SetGlobalHotkey(ctx context.Context, accelerator string) (Settings, error) {
	hotkey, err := ValidateGlobalHotkey(accelerator)
	if err != nil {
		return Settings{}, fmt.Errorf("core: set global hotkey: %w", err)
	}
	if err := s.store.SetSetting(ctx, globalHotkeySettingKey, hotkey); err != nil {
		return Settings{}, fmt.Errorf("core: set global hotkey: %w", err)
	}
	return s.Settings(ctx)
}

// SetAutostart turns launching at login on or off and persists it. Writing
// the OS entry is the caller's job (platform); core only stores the choice.
func (s *Service) SetAutostart(ctx context.Context, enabled bool) (Settings, error) {
	if err := s.store.SetSetting(ctx, autostartSettingKey, formatBoolSetting(enabled)); err != nil {
		return Settings{}, fmt.Errorf("core: set autostart: %w", err)
	}
	return s.Settings(ctx)
}

// SetDeadlineNotify turns the morning Deadline notification on or off and
// persists it. The change takes effect at the next check.
func (s *Service) SetDeadlineNotify(ctx context.Context, enabled bool) (Settings, error) {
	if err := s.store.SetSetting(ctx, deadlineNotifySettingKey, formatBoolSetting(enabled)); err != nil {
		return Settings{}, fmt.Errorf("core: set deadline notify: %w", err)
	}
	return s.Settings(ctx)
}

// hotkeyModifiers are the modifier names an accelerator accepts, in any
// case: mygo's accelerator syntax, which GlobalShortcut.Register parses.
var hotkeyModifiers = map[string]bool{
	"command": true, "cmd": true, "super": true, "meta": true, "win": true,
	"control": true, "ctrl": true,
	"commandorcontrol": true, "cmdorctrl": true,
	"alt": true, "option": true, "altgr": true,
	"shift": true,
}

// hotkeyNamedKeys are the named keys an accelerator accepts besides single
// characters and F1–F24.
var hotkeyNamedKeys = map[string]bool{
	"plus": true, "comma": true, "space": true, "tab": true, "capslock": true,
	"numlock": true, "scrolllock": true, "backspace": true, "delete": true,
	"del": true, "insert": true, "ins": true, "return": true, "enter": true,
	"up": true, "down": true, "left": true, "right": true, "home": true,
	"end": true, "pageup": true, "pagedown": true, "escape": true, "esc": true,
	"volumeup": true, "volumedown": true, "volumemute": true,
	"medianexttrack": true, "mediaprevioustrack": true, "mediastop": true,
	"mediaplaypause": true, "printscreen": true, "numdec": true, "numadd": true,
	"numsub": true, "nummult": true, "numdiv": true,
}

// ValidateGlobalHotkey checks that accelerator is a global hotkey the app can
// bind, in mygo's accelerator syntax ("Alt+Space", "Ctrl+Alt+K", "F9"): one
// or more known modifiers, then a key that is a single character, a named key
// or F1–F24. A global hotkey swallows its key in every application, so the
// key must have a modifier other than Shift, or be a function key. It returns
// the trimmed accelerator, or ErrInvalidGlobalHotkey.
func ValidateGlobalHotkey(accelerator string) (string, error) {
	trimmed := strings.TrimSpace(accelerator)
	invalid := fmt.Errorf("%w: %q", ErrInvalidGlobalHotkey, accelerator)
	if trimmed == "" {
		return "", invalid
	}
	parts := strings.Split(trimmed, "+")
	if strings.HasSuffix(trimmed, "++") {
		parts = append(parts[:len(parts)-2], "+")
	} else if trimmed == "+" {
		parts = []string{"+"}
	}
	var (
		modifiers int
		shiftOnly = true
	)
	for i, raw := range parts {
		part := strings.TrimSpace(raw)
		if part == "" {
			return "", invalid
		}
		last := i == len(parts)-1
		if !last {
			if !hotkeyModifiers[strings.ToLower(part)] {
				return "", invalid
			}
			modifiers++
			if strings.ToLower(part) != "shift" {
				shiftOnly = false
			}
			continue
		}
		if isFunctionKey(part) {
			break
		}
		if !isHotkeyKey(part) || modifiers == 0 || shiftOnly {
			return "", invalid
		}
	}
	return trimmed, nil
}

// isHotkeyKey reports whether part names a key an accelerator can end with.
func isHotkeyKey(part string) bool {
	lower := strings.ToLower(part)
	if len([]rune(part)) == 1 || hotkeyNamedKeys[lower] {
		return true
	}
	return isFunctionKey(part) || isNumericKeypadKey(lower)
}

// isFunctionKey reports whether part is F1 to F24.
func isFunctionKey(part string) bool {
	lower := strings.ToLower(part)
	if len(lower) < 2 || lower[0] != 'f' {
		return false
	}
	var n int
	if _, err := fmt.Sscanf(lower[1:], "%d", &n); err != nil || n < 1 || n > 24 {
		return false
	}
	return fmt.Sprint(n) == lower[1:]
}

// isNumericKeypadKey reports whether lower is num0 to num9.
func isNumericKeypadKey(lower string) bool {
	return strings.HasPrefix(lower, "num") && len(lower) == 4 && lower[3] >= '0' && lower[3] <= '9'
}

// boolSetting reads the "1" / "0" setting row key; a row that was never
// written, or holds anything else, yields fallback.
func boolSetting(ctx context.Context, store Store, key string, fallback bool) (bool, error) {
	raw, err := store.GetSetting(ctx, key)
	if err != nil {
		return false, err
	}
	switch raw {
	case "1":
		return true, nil
	case "0":
		return false, nil
	}
	return fallback, nil
}

func formatBoolSetting(enabled bool) string {
	if enabled {
		return "1"
	}
	return "0"
}
