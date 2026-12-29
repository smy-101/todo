package ui_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	appui "todo/ui"
)

// fakeNotifier records the notifications the app shows, standing in for the
// system's.
type fakeNotifier struct {
	shown []string
	err   error
}

func (f *fakeNotifier) Notify(title, body string) error {
	if f.err != nil {
		return f.err
	}
	f.shown = append(f.shown, title+"|"+body)
	return nil
}

func TestDeadlineNotifierShowsOneNotificationAtNineAndThenStaysQuiet(t *testing.T) {
	h := newHarness(t)
	h.createDated("交报告", "", "2026-12-29")
	h.createDated("只有计划日", "2026-12-29", "")
	notifier := &fakeNotifier{}
	reminder := appui.NewDeadlineNotifier(h.svc, notifier)
	ctx := context.Background()

	h.now = time.Date(2026, 12, 29, 8, 59, 0, 0, time.UTC)
	if err := reminder.Check(ctx); err != nil {
		t.Fatalf("check before nine: %v", err)
	}
	if len(notifier.shown) != 0 {
		t.Fatalf("notified before 09:00: %q", notifier.shown)
	}

	// At 09:00 one notification names the Task with today's Deadline; the
	// Planned Date alone does not notify.
	h.now = time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	if err := reminder.Check(ctx); err != nil {
		t.Fatalf("check at nine: %v", err)
	}
	if want := []string{"今天有 1 个任务到期|交报告"}; !slices.Equal(notifier.shown, want) {
		t.Fatalf("notifications = %q, want %q", notifier.shown, want)
	}

	// The same day never repeats, and the switch off keeps the next morning
	// quiet.
	h.now = time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	if err := reminder.Check(ctx); err != nil {
		t.Fatalf("check later: %v", err)
	}
	if _, err := h.svc.SetDeadlineNotify(ctx, false); err != nil {
		t.Fatalf("turn deadline notify off: %v", err)
	}
	h.createDated("明天截止", "", "2026-12-30")
	h.now = time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	if err := reminder.Check(ctx); err != nil {
		t.Fatalf("check next day switched off: %v", err)
	}
	if len(notifier.shown) != 1 {
		t.Errorf("notifications = %q, want only the first one", notifier.shown)
	}

	// A notifier that fails is reported to the caller, which logs it.
	notifier.err = errors.New("no notification service")
	if _, err := h.svc.SetDeadlineNotify(ctx, true); err != nil {
		t.Fatalf("turn deadline notify on: %v", err)
	}
	h.now = time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	h.createDated("后天截止", "", "2026-12-31")
	if err := reminder.Check(ctx); err == nil {
		t.Error("a failing notifier was not reported")
	}
}

func TestDeadlineNotificationListsFiveTasksAndSumsUpTheRest(t *testing.T) {
	h := newHarness(t)
	for _, title := range []string{"一", "二", "三", "四", "五", "六", "七"} {
		h.createDated(title, "", "2026-12-29")
	}
	notifier := &fakeNotifier{}
	h.now = time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC)
	if err := appui.NewDeadlineNotifier(h.svc, notifier).Check(context.Background()); err != nil {
		t.Fatalf("check: %v", err)
	}
	if want := []string{"今天有 7 个任务到期|一、二、三、四、五 等共 7 个任务"}; !slices.Equal(notifier.shown, want) {
		t.Errorf("notification = %q, want %q", notifier.shown, want)
	}
}
