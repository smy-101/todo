package core

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// RepeatRuleKind names how a Recurring Task repeats.
type RepeatRuleKind string

const (
	// RepeatDaily repeats every day.
	RepeatDaily RepeatRuleKind = "daily"
	// RepeatEveryNDays repeats every Interval days.
	RepeatEveryNDays RepeatRuleKind = "every_n_days"
	// RepeatWeekly repeats on the chosen weekdays.
	RepeatWeekly RepeatRuleKind = "weekly"
	// RepeatMonthly repeats on the chosen day of each month. A day past the
	// end of a short month (the 29th–31st falling in February, or the 31st
	// in a 30-day month) falls on that month's last day instead of being
	// skipped: the 31st repeats on Jan 31, Feb 28 (29 in a leap year),
	// Mar 31, ...
	RepeatMonthly RepeatRuleKind = "monthly"
)

// RepeatRule is the parsed form of a Task's Repeat Rule. Its storage format
// is an RRULE string in task.repeat_rule; the zero RepeatRule means the Task
// does not repeat.
type RepeatRule struct {
	Kind       RepeatRuleKind
	Interval   int            // RepeatEveryNDays: N >= 1
	Weekdays   []time.Weekday // RepeatWeekly: non-empty, no duplicates
	DayOfMonth int            // RepeatMonthly: 1..31
}

// Equal reports whether two RepeatRules describe the same repeat.
func (r RepeatRule) Equal(other RepeatRule) bool {
	if r.Kind != other.Kind || r.Interval != other.Interval || r.DayOfMonth != other.DayOfMonth || len(r.Weekdays) != len(other.Weekdays) {
		return false
	}
	for i := range r.Weekdays {
		if r.Weekdays[i] != other.Weekdays[i] {
			return false
		}
	}
	return true
}

// weekdayOrder lists weekdays Monday first, the order Weekdays, RRULE BYDAY
// values and the Chinese description all use.
var weekdayOrder = [...]time.Weekday{
	time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday, time.Saturday, time.Sunday,
}

var weekdayCodes = map[time.Weekday]string{
	time.Monday:    "MO",
	time.Tuesday:   "TU",
	time.Wednesday: "WE",
	time.Thursday:  "TH",
	time.Friday:    "FR",
	time.Saturday:  "SA",
	time.Sunday:    "SU",
}

var weekdayNames = map[time.Weekday]string{
	time.Monday:    "一",
	time.Tuesday:   "二",
	time.Wednesday: "三",
	time.Thursday:  "四",
	time.Friday:    "五",
	time.Saturday:  "六",
	time.Sunday:    "日",
}

var weekdayFromCode = map[string]time.Weekday{
	"MO": time.Monday,
	"TU": time.Tuesday,
	"WE": time.Wednesday,
	"TH": time.Thursday,
	"FR": time.Friday,
	"SA": time.Saturday,
	"SU": time.Sunday,
}

// ParseRepeatRule parses an RRULE string into a RepeatRule. The empty string
// is no rule. Anything else must be one of the rules a Recurring Task can
// repeat by, and is refused with ErrInvalidRepeatRule otherwise.
func ParseRepeatRule(rrule string) (RepeatRule, error) {
	if rrule == "" {
		return RepeatRule{}, nil
	}
	parts := strings.Split(rrule, ";")
	values := make(map[string]string, len(parts))
	for _, part := range parts {
		key, value, ok := strings.Cut(part, "=")
		if !ok || key == "" || value == "" {
			return RepeatRule{}, fmt.Errorf("%w: %q: expected KEY=VALUE", ErrInvalidRepeatRule, rrule)
		}
		if _, duplicate := values[key]; duplicate {
			return RepeatRule{}, fmt.Errorf("%w: %q: duplicate %s", ErrInvalidRepeatRule, rrule, key)
		}
		values[key] = value
	}
	freq, ok := values["FREQ"]
	if !ok {
		return RepeatRule{}, fmt.Errorf("%w: %q: missing FREQ", ErrInvalidRepeatRule, rrule)
	}
	delete(values, "FREQ")
	unexpected := func() error {
		for key := range values {
			return fmt.Errorf("%w: %q: unexpected %s for FREQ=%s", ErrInvalidRepeatRule, rrule, key, freq)
		}
		return nil
	}
	switch freq {
	case "DAILY":
		rule := RepeatRule{Kind: RepeatDaily}
		if raw, ok := values["INTERVAL"]; ok {
			delete(values, "INTERVAL")
			interval, err := strconv.Atoi(raw)
			if err != nil || interval < 1 {
				return RepeatRule{}, fmt.Errorf("%w: %q: INTERVAL must be a positive integer", ErrInvalidRepeatRule, rrule)
			}
			rule.Kind = RepeatEveryNDays
			rule.Interval = interval
		}
		if err := unexpected(); err != nil {
			return RepeatRule{}, err
		}
		return rule, nil
	case "WEEKLY":
		raw, ok := values["BYDAY"]
		if !ok {
			return RepeatRule{}, fmt.Errorf("%w: %q: missing BYDAY", ErrInvalidRepeatRule, rrule)
		}
		delete(values, "BYDAY")
		if err := unexpected(); err != nil {
			return RepeatRule{}, err
		}
		weekdays, err := parseByDay(raw)
		if err != nil {
			return RepeatRule{}, fmt.Errorf("%w: %q: %v", ErrInvalidRepeatRule, rrule, err)
		}
		return RepeatRule{Kind: RepeatWeekly, Weekdays: weekdays}, nil
	case "MONTHLY":
		raw, ok := values["BYMONTHDAY"]
		if !ok {
			return RepeatRule{}, fmt.Errorf("%w: %q: missing BYMONTHDAY", ErrInvalidRepeatRule, rrule)
		}
		delete(values, "BYMONTHDAY")
		if err := unexpected(); err != nil {
			return RepeatRule{}, err
		}
		day, err := strconv.Atoi(raw)
		if err != nil || day < 1 || day > 31 {
			return RepeatRule{}, fmt.Errorf("%w: %q: BYMONTHDAY must be between 1 and 31", ErrInvalidRepeatRule, rrule)
		}
		return RepeatRule{Kind: RepeatMonthly, DayOfMonth: day}, nil
	default:
		return RepeatRule{}, fmt.Errorf("%w: %q: unsupported FREQ %q", ErrInvalidRepeatRule, rrule, freq)
	}
}

func parseByDay(raw string) ([]time.Weekday, error) {
	chosen := make(map[time.Weekday]bool)
	for _, code := range strings.Split(raw, ",") {
		weekday, ok := weekdayFromCode[code]
		if !ok {
			return nil, fmt.Errorf("unknown weekday %q", code)
		}
		if chosen[weekday] {
			return nil, fmt.Errorf("weekday %q listed twice", code)
		}
		chosen[weekday] = true
	}
	if len(chosen) == 0 {
		return nil, fmt.Errorf("BYDAY lists no weekday")
	}
	days := make([]time.Weekday, 0, len(chosen))
	for _, weekday := range weekdayOrder {
		if chosen[weekday] {
			days = append(days, weekday)
		}
	}
	return days, nil
}

// RRULE returns the canonical RRULE string for the rule, so two Repeat Rules
// that mean the same repeat store the same text. The zero RepeatRule returns
// the empty string.
func (r RepeatRule) RRULE() (string, error) {
	switch r.Kind {
	case "":
		return "", nil
	case RepeatDaily:
		return "FREQ=DAILY", nil
	case RepeatEveryNDays:
		if r.Interval < 1 {
			return "", fmt.Errorf("%w: interval must be at least 1", ErrInvalidRepeatRule)
		}
		return fmt.Sprintf("FREQ=DAILY;INTERVAL=%d", r.Interval), nil
	case RepeatWeekly:
		weekdays, err := orderedWeekdays(r.Weekdays)
		if err != nil {
			return "", err
		}
		codes := make([]string, len(weekdays))
		for i, weekday := range weekdays {
			codes[i] = weekdayCodes[weekday]
		}
		return "FREQ=WEEKLY;BYDAY=" + strings.Join(codes, ","), nil
	case RepeatMonthly:
		if r.DayOfMonth < 1 || r.DayOfMonth > 31 {
			return "", fmt.Errorf("%w: day of month must be between 1 and 31", ErrInvalidRepeatRule)
		}
		return fmt.Sprintf("FREQ=MONTHLY;BYMONTHDAY=%d", r.DayOfMonth), nil
	default:
		return "", fmt.Errorf("%w: unknown rule kind %q", ErrInvalidRepeatRule, r.Kind)
	}
}

// Description returns the Simplified Chinese description of the rule, as the
// UI shows it: "每天", "每隔 3 天", "每周一、三、五", "每月 15 号". The zero
// RepeatRule is described as "不重复".
func (r RepeatRule) Description() string {
	switch r.Kind {
	case "":
		return "不重复"
	case RepeatDaily:
		return "每天"
	case RepeatEveryNDays:
		return fmt.Sprintf("每隔 %d 天", r.Interval)
	case RepeatWeekly:
		weekdays, err := orderedWeekdays(r.Weekdays)
		if err != nil {
			return ""
		}
		names := make([]string, len(weekdays))
		for i, weekday := range weekdays {
			names[i] = weekdayNames[weekday]
		}
		return "每周" + strings.Join(names, "、")
	case RepeatMonthly:
		return fmt.Sprintf("每月 %d 号", r.DayOfMonth)
	default:
		return ""
	}
}

// NextDate returns the first date the rule lands on strictly after after,
// which is a local calendar day written as YYYY-MM-DD. Weekly and monthly
// rules step to the next matching weekday or month; a monthly rule whose day
// is past the end of a short month lands on that month's last day.
func (r RepeatRule) NextDate(after string) (string, error) {
	base, err := parseCalendarDate(after)
	if err != nil {
		return "", err
	}
	switch r.Kind {
	case RepeatDaily:
		return base.AddDate(0, 0, 1).Format(dateLayout), nil
	case RepeatEveryNDays:
		if r.Interval < 1 {
			return "", fmt.Errorf("%w: interval must be at least 1", ErrInvalidRepeatRule)
		}
		return base.AddDate(0, 0, r.Interval).Format(dateLayout), nil
	case RepeatWeekly:
		weekdays, err := orderedWeekdays(r.Weekdays)
		if err != nil {
			return "", err
		}
		allowed := make(map[time.Weekday]bool, len(weekdays))
		for _, weekday := range weekdays {
			allowed[weekday] = true
		}
		for offset := 1; offset <= 7; offset++ {
			candidate := base.AddDate(0, 0, offset)
			if allowed[candidate.Weekday()] {
				return candidate.Format(dateLayout), nil
			}
		}
		return "", fmt.Errorf("%w: weekly rule has no weekday", ErrInvalidRepeatRule)
	case RepeatMonthly:
		if r.DayOfMonth < 1 || r.DayOfMonth > 31 {
			return "", fmt.Errorf("%w: day of month must be between 1 and 31", ErrInvalidRepeatRule)
		}
		year, month := base.Year(), base.Month()
		for range 13 {
			candidate := clampedMonthDay(year, month, r.DayOfMonth)
			if candidate.After(base) {
				return candidate.Format(dateLayout), nil
			}
			month++
			if month > time.December {
				month = time.January
				year++
			}
		}
		return "", fmt.Errorf("%w: monthly rule never lands after %s", ErrInvalidRepeatRule, after)
	default:
		return "", fmt.Errorf("%w: unknown rule kind %q", ErrInvalidRepeatRule, r.Kind)
	}
}

// clampedMonthDay is day in year/month, clamped to the last day of that month
// when day is past its end: the 31st in February is the 28th, or the 29th in
// a leap year.
func clampedMonthDay(year int, month time.Month, day int) time.Time {
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if day > last {
		day = last
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// orderedWeekdays validates weekdays and returns them in Monday-first order.
func orderedWeekdays(weekdays []time.Weekday) ([]time.Weekday, error) {
	if len(weekdays) == 0 {
		return nil, fmt.Errorf("%w: weekly rule needs at least one weekday", ErrInvalidRepeatRule)
	}
	chosen := make(map[time.Weekday]bool, len(weekdays))
	for _, weekday := range weekdays {
		if _, ok := weekdayCodes[weekday]; !ok {
			return nil, fmt.Errorf("%w: unknown weekday %d", ErrInvalidRepeatRule, int(weekday))
		}
		if chosen[weekday] {
			return nil, fmt.Errorf("%w: weekday listed twice", ErrInvalidRepeatRule)
		}
		chosen[weekday] = true
	}
	ordered := make([]time.Weekday, 0, len(weekdays))
	for _, weekday := range weekdayOrder {
		if chosen[weekday] {
			ordered = append(ordered, weekday)
		}
	}
	return ordered, nil
}

// normalizeRepeatRule validates an RRULE string and returns its canonical
// form; the empty string stays the empty string (no rule).
func normalizeRepeatRule(rrule string) (string, error) {
	if rrule == "" {
		return "", nil
	}
	rule, err := ParseRepeatRule(rrule)
	if err != nil {
		return "", err
	}
	return rule.RRULE()
}
