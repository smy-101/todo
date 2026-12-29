package core

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// QuickCaptureMatch locates a Chinese date word in a Quick Capture draft.
// Start and End count runes of the draft, Start inclusive and End exclusive,
// so a text field can highlight the fragment the parser recognized.
type QuickCaptureMatch struct {
	Start       int
	End         int
	Fragment    string
	PlannedDate string
}

// QuickCapturePreview is what core makes of one line of Quick Capture text.
// Title is the trimmed draft text; PlannedDate is empty when no supported
// Chinese date word was recognized, and Match is nil in that case.
type QuickCapturePreview struct {
	Title       string
	PlannedDate string
	Match       *QuickCaptureMatch
}

// PreviewQuickCapture parses a Quick Capture draft against the Service's
// clock. The first recognized date word in the draft names the Planned Date;
// the draft's text stays the Task title, trimmed.
func (s *Service) PreviewQuickCapture(text string) QuickCapturePreview {
	preview := QuickCapturePreview{Title: strings.TrimSpace(text)}
	today, err := parseCalendarDate(s.today())
	if err != nil {
		return preview
	}
	if match := findQuickCaptureDate(text, today); match != nil {
		preview.Match = match
		preview.PlannedDate = match.PlannedDate
	}
	return preview
}

// QuickCapture creates an uncategorised Task in the Inbox from one line of
// text. A recognized Chinese date word sets the Task's Planned Date, so the
// Task leaves Inbox and shows in the View that date belongs to; a line with
// no date word creates a dateless Task that stays in Inbox. An empty or
// whitespace-only line is refused with ErrEmptyTitle.
func (s *Service) QuickCapture(ctx context.Context, text string) (Task, error) {
	preview := s.PreviewQuickCapture(text)
	task, err := s.createTask(ctx, NewTask{Title: preview.Title}, preview.PlannedDate)
	if err != nil {
		return Task{}, fmt.Errorf("core: quick capture: %w", err)
	}
	return task, nil
}

// chineseWeekdays maps the weekday rune of 周X / 星期X / 下周X to its day.
var chineseWeekdays = map[rune]time.Weekday{
	'一': time.Monday,
	'二': time.Tuesday,
	'三': time.Wednesday,
	'四': time.Thursday,
	'五': time.Friday,
	'六': time.Saturday,
	'日': time.Sunday,
	'天': time.Sunday,
}

// findQuickCaptureDate scans text left to right for the first supported
// Chinese date word and returns it with the date it means relative to today.
func findQuickCaptureDate(text string, today time.Time) *QuickCaptureMatch {
	runes := []rune(text)
	for i := 0; i < len(runes); i++ {
		end, date, ok := matchQuickCaptureDateAt(runes, i, today)
		if !ok {
			continue
		}
		return &QuickCaptureMatch{
			Start:       i,
			End:         end,
			Fragment:    string(runes[i:end]),
			PlannedDate: date.Format(dateLayout),
		}
	}
	return nil
}

// matchQuickCaptureDateAt tries every supported date word at rune i and
// reports the rune index after the word and the date it names. Literals are
// tried before patterns so 大后天 wins over 后天 and 下周X over 周X.
func matchQuickCaptureDateAt(runes []rune, i int, today time.Time) (int, time.Time, bool) {
	rest := runes[i:]
	switch {
	case hasRunePrefix(rest, "大后天"):
		return i + 3, today.AddDate(0, 0, 3), true
	case hasRunePrefix(rest, "今天"):
		return i + 2, today, true
	case hasRunePrefix(rest, "明天"):
		return i + 2, today.AddDate(0, 0, 1), true
	case hasRunePrefix(rest, "后天"):
		return i + 2, today.AddDate(0, 0, 2), true
	case hasRunePrefix(rest, "月底"):
		return i + 2, endOfMonth(today), true
	}

	// 星期X and 下周X are three runes; 周X is two. A preceding 上 or 每
	// (上周五, 每星期五) is not one of the supported words, so leave it alone.
	if i == 0 || runes[i-1] != '上' && runes[i-1] != '每' {
		if hasRunePrefix(rest, "星期") && len(rest) >= 3 {
			if weekday, ok := chineseWeekdays[rest[2]]; ok {
				return i + 3, upcomingWeekday(today, weekday), true
			}
		}
	}
	if hasRunePrefix(rest, "下周") && len(rest) >= 3 {
		if weekday, ok := chineseWeekdays[rest[2]]; ok {
			return i + 3, nextWeekWeekday(today, weekday), true
		}
	}
	if rest[0] == '周' && len(rest) >= 2 && (i == 0 || runes[i-1] != '上' && runes[i-1] != '每') {
		if weekday, ok := chineseWeekdays[rest[1]]; ok {
			return i + 2, upcomingWeekday(today, weekday), true
		}
	}

	// 下月X号: day X of next calendar month. A day the month does not have
	// (下月31号 when next month is February) is not recognized.
	if hasRunePrefix(rest, "下月") {
		if day, afterDay, ok := scanQuickCaptureNumber(runes, i+2); ok {
			if afterDay < len(runes) && runes[afterDay] == '号' {
				if date, ok := nextMonthDay(today, day); ok {
					return afterDay + 1, date, true
				}
			}
		}
	}

	// X月X号: the next occurrence of month-day on or after today, this year
	// or a later one, so 1月5号 in December lands in January of next year.
	// Starting inside a longer run of digits is not a date word.
	if isASCIIDigit(rest[0]) && (i == 0 || !isASCIIDigit(runes[i-1])) {
		if month, afterMonth, ok := scanQuickCaptureNumber(runes, i); ok {
			if afterMonth < len(runes) && runes[afterMonth] == '月' {
				if day, afterDay, ok := scanQuickCaptureNumber(runes, afterMonth+1); ok {
					if afterDay < len(runes) && runes[afterDay] == '号' {
						if date, ok := monthDayOccurrence(today, month, day); ok {
							return afterDay + 1, date, true
						}
					}
				}
			}
		}
	}
	return 0, time.Time{}, false
}

// upcomingWeekday returns the first occurrence of weekday on or after today.
// 周X and 星期X use this: on Sunday 周一 is tomorrow, and on Tuesday 周五 is
// this week's Friday (which can fall in the next month or year).
func upcomingWeekday(today time.Time, weekday time.Weekday) time.Time {
	offset := (int(weekday) - int(today.Weekday()) + 7) % 7
	return today.AddDate(0, 0, offset)
}

// nextWeekWeekday returns weekday in the calendar week after the one
// containing today, with weeks starting on Monday. 下周X does not depend on
// the configured week-start setting, as RolloverWeek always lands on Monday.
func nextWeekWeekday(today time.Time, weekday time.Weekday) time.Time {
	nextMonday := weekStartDate(today, time.Monday).AddDate(0, 0, 7)
	offset := (int(weekday) - int(time.Monday) + 7) % 7
	return nextMonday.AddDate(0, 0, offset)
}

// endOfMonth returns the last calendar day of today's month.
func endOfMonth(today time.Time) time.Time {
	return time.Date(today.Year(), today.Month()+1, 0, 0, 0, 0, 0, time.UTC)
}

// nextMonthDay returns day of the calendar month after today's, refusing a
// day that month does not have.
func nextMonthDay(today time.Time, day int) (time.Time, bool) {
	year, month := today.Year(), today.Month()+1
	if month > time.December {
		month = time.January
		year++
	}
	return calendarDateInMonth(year, month, day)
}

// monthDayOccurrence returns the first date on or after today that falls on
// month/day, looking at today's year and the years after it within one leap
// cycle so 2月29号 lands on the next leap year. An impossible month/day is
// refused.
func monthDayOccurrence(today time.Time, month, day int) (time.Time, bool) {
	if month < 1 || month > 12 || day < 1 || day > 31 {
		return time.Time{}, false
	}
	for year := today.Year(); year <= today.Year()+8; year++ {
		date, ok := calendarDateInMonth(year, time.Month(month), day)
		if !ok {
			continue
		}
		if !date.Before(today) {
			return date, true
		}
	}
	return time.Time{}, false
}

// calendarDateInMonth returns day of year/month when that month has it.
func calendarDateInMonth(year int, month time.Month, day int) (time.Time, bool) {
	if day < 1 || day > daysInMonth(year, month) {
		return time.Time{}, false
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC), true
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// scanQuickCaptureNumber reads one or two ASCII digits starting at start and
// returns the value and the rune after them. Longer digit runs are refused
// rather than read as their first two digits.
func scanQuickCaptureNumber(runes []rune, start int) (value, end int, ok bool) {
	if start >= len(runes) || !isASCIIDigit(runes[start]) {
		return 0, start, false
	}
	end = start
	for end < len(runes) && isASCIIDigit(runes[end]) {
		end++
		if end-start > 2 {
			return 0, start, false
		}
	}
	value = int(runes[start] - '0')
	if end-start == 2 {
		value = value*10 + int(runes[start+1]-'0')
	}
	return value, end, true
}

func isASCIIDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func hasRunePrefix(runes []rune, prefix string) bool {
	p := []rune(prefix)
	if len(runes) < len(p) {
		return false
	}
	for i := range p {
		if runes[i] != p[i] {
			return false
		}
	}
	return true
}
