package ui_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"
)

// mountedRows returns the titles of the task rows the window shows, one
// 拖动 handle per mounted row, labeled 拖动：<title>. A virtualized list
// mounts only the rows near the viewport, however many Tasks there are.
func mountedRows(tt *mui.Tester) []string {
	var titles []string
	for _, text := range tt.Texts() {
		if title, ok := strings.CutPrefix(text, "拖动："); ok {
			titles = append(titles, title)
		}
	}
	return titles
}

// scrollList scrolls the task list down by step DIPs, times, and returns the
// rows mounted after each step, after the scroll has settled.
func scrollList(t *testing.T, tt *mui.Tester, step float32, times int) [][]string {
	t.Helper()
	rect, ok := tt.Find("任务列表")
	if !ok {
		t.Fatal("task list not shown")
	}
	at := mui.Point{X: rect.Center().X, Y: rect.Center().Y}
	frames := make([][]string, 0, times)
	for range times {
		tt.Scroll(at, 0, step)
		tt.Advance(200 * time.Millisecond)
		frames = append(frames, mountedRows(tt))
	}
	return frames
}

// TestTenThousandTasksMountOnlyVisibleRows is the automated half of the
// 10,000-Task check (ticket 14): with that many Tasks, Today, This Week and
// a Project each mount only the rows near the viewport, a small fraction of
// the Tasks, and scrolling brings other rows in while the count stays low.
// Whether the scrolling feels smooth on Windows is the manual half; the
// first frame's time is logged here for the record.
func TestTenThousandTasksMountOnlyVisibleRows(t *testing.T) {
	const (
		tasks        = 10000
		maxRows      = 200   // a viewport holds about 25; 10,000 is never mounted
		maxMadeNodes = 20000 // 10,000 mounted rows would be well over 100,000
		scrollSteps  = 20
	)
	h := newHarnessSeeded(t, tasks)
	project := h.projects()[0]

	views := []struct {
		name string
		open func(t *testing.T)
	}{
		{"Today", func(*testing.T) { h.tt.Key(mui.Cmd, mui.Key2) }},
		{"ThisWeek", func(*testing.T) { h.tt.Key(mui.Cmd, mui.Key3) }},
		{"Project", func(t *testing.T) {
			if err := h.tt.Click(project.Title); err != nil {
				t.Fatalf("open project %q: %v", project.Title, err)
			}
		}},
	}
	for _, view := range views {
		t.Run(view.name, func(t *testing.T) {
			// Start every view from the Inbox, so the frame measured is the
			// one that switched to it.
			h.tt.Key(mui.Cmd, mui.Key1)
			before := h.tt.Stats().Made
			start := time.Now()
			view.open(t)
			firstFrame := time.Since(start)
			made := h.tt.Stats().Made - before

			rows := mountedRows(h.tt)
			t.Logf("10,000 Tasks: %s first frame %v, %d nodes made, %d rows mounted", view.name, firstFrame, made, len(rows))
			if len(rows) == 0 {
				t.Fatalf("%s shows no task rows; texts %q", view.name, h.tt.Texts())
			}
			if len(rows) >= maxRows {
				t.Errorf("%s mounted %d rows, want fewer than %d: the list is not virtualized", view.name, len(rows), maxRows)
			}
			if made >= maxMadeNodes {
				t.Errorf("%s made %d nodes for its first frame, want fewer than %d: rows outside the viewport were built", view.name, made, maxMadeNodes)
			}

			frames := scrollList(t, h.tt, 300, scrollSteps)
			seen := slices.Clone(rows)
			maxMounted := len(rows)
			for _, frame := range frames {
				if len(frame) >= maxRows {
					t.Errorf("%s mounted %d rows while scrolling, want fewer than %d", view.name, len(frame), maxRows)
				}
				maxMounted = max(maxMounted, len(frame))
				seen = append(seen, frame...)
			}
			slices.Sort(seen)
			seen = slices.Compact(seen)
			t.Logf("10,000 Tasks: %s after %d scroll steps: %d distinct rows mounted in all, at most %d at once, %d nodes made in all",
				view.name, scrollSteps, len(seen), maxMounted, h.tt.Stats().Made-before)
			if first := frames[0][0]; first == rows[0] {
				t.Errorf("%s did not scroll: %q is still the first row after one step", view.name, first)
			}
			if len(seen) <= len(rows) {
				t.Errorf("%s kept showing the same %d rows over %d scroll steps, want new rows to come in", view.name, len(rows), scrollSteps)
			}
		})
	}
	h.noUntracked()
}
