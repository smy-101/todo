package core_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"todo/core"
)

// assertQuickCaptureDate runs text through both PreviewQuickCapture and
// QuickCapture, checks the recognized fragment and Planned Date, and returns
// the created Task. An empty wantFragment means no date word is recognized.
func assertQuickCaptureDate(t *testing.T, f *fixture, text, wantFragment, wantDate string) core.Task {
	t.Helper()
	preview := f.svc.PreviewQuickCapture(text)
	if preview.PlannedDate != wantDate {
		t.Errorf("PreviewQuickCapture(%q).PlannedDate = %q, want %q", text, preview.PlannedDate, wantDate)
	}
	if preview.Title != strings.TrimSpace(text) {
		t.Errorf("PreviewQuickCapture(%q).Title = %q, want %q", text, preview.Title, strings.TrimSpace(text))
	}
	if wantFragment == "" {
		if preview.Match != nil {
			t.Errorf("PreviewQuickCapture(%q).Match = %+v, want none", text, preview.Match)
		}
	} else {
		if preview.Match == nil {
			t.Fatalf("PreviewQuickCapture(%q).Match = nil, want %q", text, wantFragment)
		}
		runes := []rune(text)
		if preview.Match.Start < 0 || preview.Match.End > len(runes) || preview.Match.Start >= preview.Match.End {
			t.Errorf("PreviewQuickCapture(%q) match offsets = %d..%d, out of range", text, preview.Match.Start, preview.Match.End)
		} else if got := string(runes[preview.Match.Start:preview.Match.End]); got != wantFragment {
			t.Errorf("PreviewQuickCapture(%q) fragment = %q, want %q", text, got, wantFragment)
		}
		if preview.Match.Fragment != wantFragment {
			t.Errorf("PreviewQuickCapture(%q).Match.Fragment = %q, want %q", text, preview.Match.Fragment, wantFragment)
		}
		if preview.Match.PlannedDate != wantDate {
			t.Errorf("PreviewQuickCapture(%q).Match.PlannedDate = %q, want %q", text, preview.Match.PlannedDate, wantDate)
		}
	}

	task, err := f.svc.QuickCapture(t.Context(), text)
	if err != nil {
		t.Fatalf("QuickCapture(%q): %v", text, err)
	}
	if task.Title != strings.TrimSpace(text) {
		t.Errorf("QuickCapture(%q).Title = %q, want %q", text, task.Title, strings.TrimSpace(text))
	}
	if task.PlannedDate != wantDate {
		t.Errorf("QuickCapture(%q).PlannedDate = %q, want %q", text, task.PlannedDate, wantDate)
	}
	return task
}

func TestQuickCaptureTodayWord(t *testing.T) {
	f := newFixture(t) // Tuesday 2026-12-29
	assertQuickCaptureDate(t, f, "今天 写周报", "今天", "2026-12-29")
}

func TestQuickCaptureTomorrowWord(t *testing.T) {
	f := newFixture(t)
	assertQuickCaptureDate(t, f, "明天 交报告", "明天", "2026-12-30")
}

func TestQuickCaptureDayAfterTomorrowWord(t *testing.T) {
	f := newFixture(t)
	assertQuickCaptureDate(t, f, "后天 体检", "后天", "2026-12-31")
}

func TestQuickCaptureThreeDaysAfterTomorrowWord(t *testing.T) {
	f := newFixture(t)
	// 大后天 crosses both the month and the year: 2026-12-29 + 3 = 2027-01-01.
	assertQuickCaptureDate(t, f, "大后天 元旦", "大后天", "2027-01-01")
}

func TestQuickCaptureWeekdayWords(t *testing.T) {
	// Tuesday 2026-12-29. 周X / 星期X name the first such weekday on or after
	// today, so 周一 is next Monday and 周五 crosses into 2027.
	f := newFixture(t)
	cases := []struct {
		word, date string
	}{
		{"周一", "2027-01-04"},
		{"周二", "2026-12-29"},
		{"周三", "2026-12-30"},
		{"周四", "2026-12-31"},
		{"周五", "2027-01-01"},
		{"周六", "2027-01-02"},
		{"周日", "2027-01-03"},
		{"周天", "2027-01-03"},
		{"星期一", "2027-01-04"},
		{"星期二", "2026-12-29"},
		{"星期三", "2026-12-30"},
		{"星期四", "2026-12-31"},
		{"星期五", "2027-01-01"},
		{"星期六", "2027-01-02"},
		{"星期日", "2027-01-03"},
		{"星期天", "2027-01-03"},
	}
	for _, tc := range cases {
		t.Run(tc.word, func(t *testing.T) {
			assertQuickCaptureDate(t, f, tc.word+" 交报告", tc.word, tc.date)
		})
	}

	// On Sunday 2027-01-03, 周一 is tomorrow (Monday 2027-01-04), not the
	// already-past Monday of the current week.
	f.now = time.Date(2027, 1, 3, 9, 0, 0, 0, time.UTC)
	assertQuickCaptureDate(t, f, "周一 交报告", "周一", "2027-01-04")
	assertQuickCaptureDate(t, f, "周天 休息", "周天", "2027-01-03")
}

func TestQuickCaptureNextWeekWeekdayWords(t *testing.T) {
	// Tuesday 2026-12-29; next Monday-started week is 2027-01-04..01-10.
	f := newFixture(t)
	cases := []struct {
		word, date string
	}{
		{"下周一", "2027-01-04"},
		{"下周二", "2027-01-05"},
		{"下周三", "2027-01-06"},
		{"下周四", "2027-01-07"},
		{"下周五", "2027-01-08"},
		{"下周六", "2027-01-09"},
		{"下周日", "2027-01-10"},
		{"下周天", "2027-01-10"},
	}
	for _, tc := range cases {
		t.Run(tc.word, func(t *testing.T) {
			assertQuickCaptureDate(t, f, tc.word+" 开会", tc.word, tc.date)
		})
	}
}

func TestQuickCaptureMonthEndWord(t *testing.T) {
	f := newFixture(t) // 2026-12-29
	assertQuickCaptureDate(t, f, "月底 结账", "月底", "2026-12-31")

	// On the last day of a month 月底 is that day, not next month's end.
	f.now = time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	assertQuickCaptureDate(t, f, "月底 结账", "月底", "2026-12-31")

	f.now = time.Date(2026, 2, 10, 9, 0, 0, 0, time.UTC)
	assertQuickCaptureDate(t, f, "月底 结账", "月底", "2026-02-28")

	f.now = time.Date(2028, 2, 10, 9, 0, 0, 0, time.UTC)
	assertQuickCaptureDate(t, f, "月底 结账", "月底", "2028-02-29")
}

func TestQuickCaptureNextMonthDayWords(t *testing.T) {
	f := newFixture(t) // 2026-12-29
	// Next month crosses into 2027.
	assertQuickCaptureDate(t, f, "下月15号 报税", "下月15号", "2027-01-15")
	assertQuickCaptureDate(t, f, "下月1号 元旦", "下月1号", "2027-01-01")

	f.now = time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)
	assertQuickCaptureDate(t, f, "下月5号 开会", "下月5号", "2027-02-05")
	// February 2027 has 28 days: an impossible day is not a date word.
	assertQuickCaptureDate(t, f, "下月31号 不存在", "", "")

	f.now = time.Date(2028, 1, 10, 9, 0, 0, 0, time.UTC)
	assertQuickCaptureDate(t, f, "下月29号 闰年", "下月29号", "2028-02-29")
}

func TestQuickCaptureMonthDayWords(t *testing.T) {
	f := newFixture(t) // 2026-12-29
	assertQuickCaptureDate(t, f, "12月31号 跨年", "12月31号", "2026-12-31")
	assertQuickCaptureDate(t, f, "12月29号 今天", "12月29号", "2026-12-29")
	// A month-day already past this year names its next occurrence.
	assertQuickCaptureDate(t, f, "12月28号 已过", "12月28号", "2027-12-28")
	// A date earlier in the calendar crosses into next year.
	assertQuickCaptureDate(t, f, "1月5号 新年", "1月5号", "2027-01-05")
	assertQuickCaptureDate(t, f, "2月29号 闰日", "2月29号", "2028-02-29")
	// Impossible calendar days are not recognized at all.
	assertQuickCaptureDate(t, f, "2月30号 不存在", "", "")
	assertQuickCaptureDate(t, f, "13月1号 不存在", "", "")
}

func TestQuickCaptureWithoutDateWordStaysInInbox(t *testing.T) {
	f := newFixture(t)
	preview := f.svc.PreviewQuickCapture("买牛奶")
	if preview.PlannedDate != "" || preview.Match != nil {
		t.Fatalf("preview of dateless line = %+v, want no date", preview)
	}
	task, err := f.svc.QuickCapture(t.Context(), "买牛奶")
	if err != nil {
		t.Fatalf("quick capture: %v", err)
	}
	if task.PlannedDate != "" {
		t.Errorf("planned_date = %q, want empty", task.PlannedDate)
	}
	inbox := mustInbox(t, f)
	if got := taskIDs(inbox); !slices.Equal(got, []string{task.ID}) {
		t.Errorf("inbox ids = %v, want [%s]", got, task.ID)
	}
}

func TestQuickCaptureCreatesInboxTaskAndDatedTaskAppearsInView(t *testing.T) {
	f := newFixture(t) // Tuesday 2026-12-29

	inboxTask, err := f.svc.QuickCapture(t.Context(), "买牛奶")
	if err != nil {
		t.Fatalf("capture dateless: %v", err)
	}
	dated, err := f.svc.QuickCapture(t.Context(), "明天 交报告")
	if err != nil {
		t.Fatalf("capture dated: %v", err)
	}
	if dated.PlannedDate != "2026-12-30" {
		t.Errorf("dated planned_date = %q, want 2026-12-30", dated.PlannedDate)
	}
	if got := taskIDs(mustInbox(t, f)); !slices.Equal(got, []string{inboxTask.ID}) {
		t.Errorf("inbox ids = %v, want only the dateless task %s", got, inboxTask.ID)
	}
	sections, err := f.svc.ThisWeek(t.Context())
	if err != nil {
		t.Fatalf("this week: %v", err)
	}
	found := false
	for _, section := range sections {
		if section.Start == "2026-12-30" && slices.Contains(taskIDs(section.Tasks), dated.ID) {
			found = true
		}
	}
	if !found {
		t.Errorf("dated task %s is not in This Week under 2026-12-30; sections %+v", dated.ID, sections)
	}

	todayTask, err := f.svc.QuickCapture(t.Context(), "今天 写周报")
	if err != nil {
		t.Fatalf("capture today: %v", err)
	}
	today, err := f.svc.Today(t.Context())
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	if !slices.Contains(taskIDs(today), todayTask.ID) {
		t.Errorf("Today ids = %v, want today's captured task %s", taskIDs(today), todayTask.ID)
	}
}

func TestQuickCaptureMatchLocatesFragmentByRunes(t *testing.T) {
	f := newFixture(t)
	preview := f.svc.PreviewQuickCapture("交报告 明天 前")
	if preview.Title != "交报告 明天 前" {
		t.Errorf("title = %q, want the raw trimmed line", preview.Title)
	}
	if preview.PlannedDate != "2026-12-30" {
		t.Errorf("planned date = %q, want 2026-12-30", preview.PlannedDate)
	}
	if preview.Match == nil {
		t.Fatal("no match for 明天")
	}
	// Runes: 交(0) 报(1) 告(2) space(3) 明(4) 天(5) space(6) 前(7).
	if preview.Match.Start != 4 || preview.Match.End != 6 || preview.Match.Fragment != "明天" {
		t.Errorf("match = %+v, want runes 4..6 明天", preview.Match)
	}

	// The first date word wins when a draft has more than one.
	multiple := f.svc.PreviewQuickCapture("明天 后天 交报告")
	if multiple.PlannedDate != "2026-12-30" || multiple.Match == nil || multiple.Match.Fragment != "明天" {
		t.Errorf("multiple date words preview = %+v, want first word 明天", multiple)
	}
}

func TestQuickCaptureRejectsEmptyTitle(t *testing.T) {
	f := newFixture(t)
	if _, err := f.svc.QuickCapture(t.Context(), "   "); !errors.Is(err, core.ErrEmptyTitle) {
		t.Errorf("QuickCapture empty line err = %v, want ErrEmptyTitle", err)
	}
	if inbox := mustInbox(t, f); len(inbox) != 0 {
		t.Errorf("inbox has %d tasks after empty capture, want 0", len(inbox))
	}
}

func TestQuickCaptureIgnoresUnsupportedWeekdayPrefix(t *testing.T) {
	f := newFixture(t) // Tuesday 2026-12-29
	// 上周五 and 每星期五 are not supported date words; the scanner must not
	// find a bare 周五 inside them.
	for _, text := range []string{"上周五 交报告", "每星期五 交报告"} {
		preview := f.svc.PreviewQuickCapture(text)
		if preview.PlannedDate != "" || preview.Match != nil {
			t.Errorf("PreviewQuickCapture(%q) = %+v, want no date", text, preview)
		}
	}
}
