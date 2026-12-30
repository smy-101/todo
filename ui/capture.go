package ui

import (
	"context"
	"errors"
	"log"
	"strings"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// captureHighlightColor fills the recognized date word inside the Quick
// Capture field. It is opaque and distinct from the field's surface in both
// appearances so the fragment reads as a highlighted token.
var captureHighlightColor = s.LightDark(s.RGB(254, 240, 138), s.RGB(113, 63, 18))

var (
	capturePageStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(space3),
		s.Gap(space2),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Radius(radiusControl),
	)
	captureHintStyle = s.Of(s.FontSize(fontCaption), s.TextColor(s.Palette.TextMuted))
)

// captureDateWordsHint says that a Chinese date word in the line becomes
// the Task's Planned Date: the hint under the field says so until one is
// recognized, then names the date alone.
const captureDateWordsHint = "可写「今天」「明天」「周三」等日期词"

// Capture is the Quick Capture panel's model: one text field whose Chinese
// date word core recognizes, highlights and turns into the Task's Planned
// Date. Enter creates the Task and closes the panel; Esc closes it without
// creating anything.
type Capture struct {
	svc        Service
	draft      *mui.Signal[string]
	input      mui.Element
	onCaptured func(core.Task)
	onClose    func()
}

// NewCapture builds the Quick Capture panel over a core service. onCaptured
// runs after a Task is created, so the main window can refresh; onClose asks
// the window host to hide the panel.
func NewCapture(svc Service, onCaptured func(core.Task), onClose func()) (*Capture, error) {
	if svc == nil {
		return nil, errors.New("ui: service is required")
	}
	if onCaptured == nil {
		onCaptured = func(core.Task) {}
	}
	if onClose == nil {
		onClose = func() {}
	}
	return &Capture{
		svc:        svc,
		draft:      mui.NewSignal(""),
		onCaptured: onCaptured,
		onClose:    onClose,
	}, nil
}

// View is the panel's view: a single focused line, the recognized date word
// highlighted in place, and a hint naming the Planned Date it implies.
func (c *Capture) View() {
	useAppTheme(mui.Current())
	mui.Shortcut(0, mui.KeyEscape, c.dismiss)
	mui.Column().Style(capturePageStyle).Children(func() {
		mui.TextInput(c.draft).
			Placeholder("快速捕获：输入任务，回车保存，Esc 取消").
			TextRanges(c.highlightRanges).
			OnTextKey(func(k mui.TextKey) bool {
				if k.Key == mui.KeyEscape && k.Mods == 0 {
					c.dismiss()
					return true
				}
				return false
			}).
			OnSubmit(c.submit).
			AutoFocus().
			Ref(&c.input).
			Label("快速捕获").
			Style(s.Width(s.Fill))
		mui.Text(func() string { return captureDateHint(c.preview()) }).Style(captureHintStyle)
	})
}

// Begin readies the panel for a fresh capture: it clears any earlier draft
// and moves the focus into the field.
func (c *Capture) Begin() {
	c.draft.Set("")
	c.FocusInput()
}

// FocusInput moves the keyboard focus into the capture field.
func (c *Capture) FocusInput() {
	c.input.Focus()
}

func (c *Capture) preview() core.QuickCapturePreview {
	return c.svc.PreviewQuickCapture(c.draft.Get())
}

// highlightRanges styles the recognized date word in the input's text.
func (c *Capture) highlightRanges() []mui.TextRange {
	preview := c.svc.PreviewQuickCapture(c.draft.Get())
	if preview.Match == nil {
		return nil
	}
	return []mui.TextRange{{
		Start:      preview.Match.Start,
		End:        preview.Match.End,
		Background: captureHighlightColor,
		Radius:     3,
		PaddingX:   1,
	}}
}

func captureDateHint(preview core.QuickCapturePreview) string {
	if preview.PlannedDate == "" {
		return "计划日：未设置 · " + captureDateWordsHint
	}
	return "计划日：" + preview.PlannedDate
}

// submit creates the Task from the draft's current text and closes the
// panel. A blank line creates nothing and leaves the panel open.
func (c *Capture) submit() {
	text := c.draft.Peek()
	if strings.TrimSpace(text) == "" {
		return
	}
	task, err := c.svc.QuickCapture(context.Background(), text)
	if err != nil {
		if !errors.Is(err, core.ErrEmptyTitle) {
			log.Printf("ui: quick capture: %v", err)
		}
		return
	}
	c.draft.Set("")
	c.onCaptured(task)
	c.onClose()
}

// dismiss closes the panel without creating anything, dropping the draft so
// the next capture starts clean.
func (c *Capture) dismiss() {
	c.draft.Set("")
	c.onClose()
}
