package core

import (
	"context"
	"fmt"
	"time"
)

// WeekStart names the weekday a week starts on.
type WeekStart string

const (
	WeekStartMonday   WeekStart = "monday"
	WeekStartSunday   WeekStart = "sunday"
	WeekStartSaturday WeekStart = "saturday"
)

// weekStartSettingKey is the setting row holding the week-start day.
const weekStartSettingKey = "week_start"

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

// Settings are the user's persisted preferences.
type Settings struct {
	// WeekStart is the day a week starts on. The default is Monday.
	WeekStart WeekStart
}

// defaultSettings is what a fresh install starts from: weeks begin on Monday.
func defaultSettings() Settings {
	return Settings{WeekStart: WeekStartMonday}
}

// Settings returns the user's settings, with defaults filled in.
func (s *Service) Settings(ctx context.Context) (Settings, error) {
	raw, err := s.store.GetSetting(ctx, weekStartSettingKey)
	if err != nil {
		return Settings{}, fmt.Errorf("core: read settings: %w", err)
	}
	if raw == "" {
		return defaultSettings(), nil
	}
	weekStart, err := ParseWeekStart(raw)
	if err != nil {
		return Settings{}, fmt.Errorf("core: read settings: %w", err)
	}
	return Settings{WeekStart: weekStart}, nil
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
	return Settings{WeekStart: parsed}, nil
}
