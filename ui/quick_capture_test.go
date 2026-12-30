package ui_test

import (
	"context"
	"image/color"
	"path/filepath"
	"slices"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
	"todo/store"
	appui "todo/ui"
)

type captureHarness struct {
	t        *testing.T
	now      time.Time
	store    *store.Store
	svc      *core.Service
	capture  *appui.Capture
	tt       *mui.Tester
	closed   int
	captured []core.Task
}

func newCaptureHarness(t *testing.T) *captureHarness {
	t.Helper()
	h := &captureHarness{
		t:   t,
		now: time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC),
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "todo.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	svc, err := core.New(core.Deps{
		Store: st,
		Now:   func() time.Time { return h.now },
	})
	if err != nil {
		_ = st.Close()
		t.Fatalf("new core service: %v", err)
	}
	capture, err := appui.NewCapture(svc, func(task core.Task) {
		h.captured = append(h.captured, task)
	}, func() {
		h.closed++
	})
	if err != nil {
		_ = st.Close()
		t.Fatalf("new capture: %v", err)
	}
	h.store, h.svc, h.capture = st, svc, capture
	h.tt = mui.NewTester(capture.View, 520, 108)
	t.Cleanup(func() {
		if h.tt != nil {
			h.tt.Close()
			h.tt = nil
		}
		if h.store != nil {
			_ = h.store.Close()
			h.store = nil
		}
	})
	return h
}

func (h *captureHarness) inboxTitles() []string {
	h.t.Helper()
	tasks, err := h.svc.Inbox(context.Background())
	if err != nil {
		h.t.Fatalf("inbox: %v", err)
	}
	return titles(tasks)
}

// dateHighlightPixels counts pixels of the capture highlight color inside
// the Quick Capture input box in the last rendered frame.
func dateHighlightPixels(tt *mui.Tester) int {
	rect, ok := tt.Find("快速捕获")
	if !ok {
		return 0
	}
	img := tt.Image()
	want := color.RGBA{R: 254, G: 240, B: 138, A: 255}
	n := 0
	for y := int(rect.Y); y < int(rect.Y+rect.H); y++ {
		for x := int(rect.X); x < int(rect.X+rect.W); x++ {
			if img.RGBAAt(x, y) == want {
				n++
			}
		}
	}
	return n
}

func TestQuickCaptureEnterCreatesInboxTaskAndCloses(t *testing.T) {
	h := newCaptureHarness(t)
	h.tt.Frame()
	if !h.tt.Focused("快速捕获") {
		t.Fatalf("Quick Capture input is not focused; texts %q", h.tt.Texts())
	}
	h.tt.Type("买牛奶")
	h.tt.Key(0, mui.KeyEnter)
	if h.closed != 1 {
		t.Errorf("panel closed %d times, want 1", h.closed)
	}
	if len(h.captured) != 1 {
		t.Fatalf("captured %d tasks, want 1", len(h.captured))
	}
	if got, want := h.captured[0].Title, "买牛奶"; got != want {
		t.Errorf("created title = %q, want %q", got, want)
	}
	if h.captured[0].PlannedDate != "" {
		t.Errorf("planned date = %q, want empty", h.captured[0].PlannedDate)
	}
	if got, want := h.inboxTitles(), []string{"买牛奶"}; !slices.Equal(got, want) {
		t.Errorf("inbox titles = %v, want %v", got, want)
	}
	if h.tt.HasText("买牛奶") {
		t.Errorf("draft was not cleared after Enter; texts %q", h.tt.Texts())
	}
}

func TestQuickCaptureEscClosesWithoutCreating(t *testing.T) {
	h := newCaptureHarness(t)
	h.tt.Frame()
	h.tt.Type("写周报")
	h.tt.Key(0, mui.KeyEscape)
	if h.closed != 1 {
		t.Errorf("panel closed %d times, want 1", h.closed)
	}
	if len(h.captured) != 0 {
		t.Errorf("Esc created %d tasks, want 0", len(h.captured))
	}
	if inbox := h.inboxTitles(); len(inbox) != 0 {
		t.Errorf("inbox titles = %v, want none", inbox)
	}
	trash, err := h.svc.Trash(context.Background())
	if err != nil {
		t.Fatalf("trash: %v", err)
	}
	if len(trash) != 0 {
		t.Errorf("trash has %d tasks after Esc, want 0", len(trash))
	}
	if h.tt.HasText("写周报") {
		t.Errorf("draft remained after Esc; texts %q", h.tt.Texts())
	}
}

func TestQuickCaptureEnterWithDateWordSetsPlannedDateAndPlacesTaskInView(t *testing.T) {
	h := newCaptureHarness(t) // Tuesday 2026-12-29
	h.tt.Frame()
	h.tt.Type("明天 交报告")
	if !h.tt.HasText("计划日：2026-12-30") {
		t.Fatalf("date hint missing; texts %q", h.tt.Texts())
	}
	h.tt.Key(0, mui.KeyEnter)
	if len(h.captured) != 1 {
		t.Fatalf("captured %d tasks, want 1", len(h.captured))
	}
	task := h.captured[0]
	if task.Title != "明天 交报告" {
		t.Errorf("title = %q, want %q", task.Title, "明天 交报告")
	}
	if task.PlannedDate != "2026-12-30" {
		t.Errorf("planned date = %q, want 2026-12-30", task.PlannedDate)
	}
	if inbox := h.inboxTitles(); len(inbox) != 0 {
		t.Errorf("dated capture stayed in Inbox: %v", inbox)
	}
	sections, err := h.svc.ThisWeek(context.Background())
	if err != nil {
		t.Fatalf("this week: %v", err)
	}
	found := false
	for _, section := range sections {
		for _, candidate := range section.Tasks {
			if candidate.ID == task.ID && section.Start == "2026-12-30" {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("captured task %s is not in This Week under 2026-12-30", task.ID)
	}
}

func TestQuickCaptureHighlightsDateWordAndDeletingItCancelsPlannedDate(t *testing.T) {
	h := newCaptureHarness(t)
	h.tt.Frame()
	h.tt.Type("明天 买牛奶")
	if !h.tt.HasText("计划日：2026-12-30") {
		t.Fatalf("date hint missing; texts %q", h.tt.Texts())
	}
	if n := dateHighlightPixels(h.tt); n == 0 {
		t.Fatalf("recognized date word is not highlighted in the input; texts %q", h.tt.Texts())
	}

	// Delete the date word, keeping the rest, and the Planned Date cancels.
	h.tt.Key(mui.Cmd, mui.KeyA)
	h.tt.Type("买牛奶")
	if !h.tt.HasText("计划日：未设置") {
		t.Fatalf("deleting the date word did not clear the hint; texts %q", h.tt.Texts())
	}
	if n := dateHighlightPixels(h.tt); n != 0 {
		t.Errorf("%d highlight pixels remain after deleting the date word", n)
	}

	h.tt.Key(0, mui.KeyEnter)
	if len(h.captured) != 1 {
		t.Fatalf("captured %d tasks, want 1", len(h.captured))
	}
	task := h.captured[0]
	if task.Title != "买牛奶" || task.PlannedDate != "" {
		t.Errorf("task = title %q planned %q, want 买牛奶 with no planned date", task.Title, task.PlannedDate)
	}
	if got, want := h.inboxTitles(), []string{"买牛奶"}; !slices.Equal(got, want) {
		t.Errorf("inbox titles = %v, want %v", got, want)
	}
}

func TestQuickCaptureEnterWhileComposingDoesNotSubmit(t *testing.T) {
	h := newCaptureHarness(t)
	h.tt.Frame()
	// An input method composes in the same TextInput; Enter picks a candidate
	// rather than submitting the capture.
	h.tt.Compose("ni", 2)
	h.tt.Key(0, mui.KeyEnter)
	if h.closed != 0 || len(h.captured) != 0 {
		t.Fatalf("Enter while composing closed %d times and captured %d tasks, want 0 and 0", h.closed, len(h.captured))
	}
	h.tt.Type("你")
	if !h.tt.HasText("你") {
		t.Errorf("composed text did not land in the capture field; texts %q", h.tt.Texts())
	}
}

// TestQuickCaptureHintMentionsDateWords: until a date word is recognized
// the hint under the field says that 今天, 明天 or 周三 in the line becomes
// the Planned Date; once one is, the hint names the date alone.
func TestQuickCaptureHintMentionsDateWords(t *testing.T) {
	h := newCaptureHarness(t)
	h.tt.Frame()
	if !h.tt.HasText("计划日：未设置") || !h.tt.HasText("可写「今天」「明天」「周三」等日期词") {
		t.Fatalf("empty capture hint = %q, want the date-word hint", h.tt.Texts())
	}
	h.tt.Type("明天 买牛奶")
	if !h.tt.HasText("计划日：2026-12-30") {
		t.Errorf("recognized hint = %q, want 计划日：2026-12-30", h.tt.Texts())
	}
	if h.tt.HasText("可写「今天」") {
		t.Errorf("the date-word hint still shows with a date recognized; texts %q", h.tt.Texts())
	}
}
