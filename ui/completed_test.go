package ui_test

import (
	"testing"
	"time"

	mui "github.com/egoist/mygo/ui"
)

func TestCompletedViewGroupsByCompletionWeekViaCtrl6AndWeekStart(t *testing.T) {
	h := newHarness(t)
	h.completeOn(time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC), "上周完成")
	h.completeOn(time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC), "周一完成")
	h.completeOn(time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC), "跨年三十")
	h.completeOn(time.Date(2027, 1, 1, 8, 0, 0, 0, time.UTC), "跨年一月一")
	h.completeOn(time.Date(2027, 1, 3, 10, 0, 0, 0, time.UTC), "周日完成")
	h.completeOn(time.Date(2027, 1, 5, 9, 0, 0, 0, time.UTC), "一月五日")
	h.now = time.Date(2027, 1, 6, 9, 0, 0, 0, time.UTC)
	h.restart()

	h.tt.Key(mui.Cmd, mui.Key6)
	if got := exactCount(h.tt, "已完成"); got != 2 {
		t.Errorf("已完成 texts = %d, want sidebar item and heading; texts %q", got, h.tt.Texts())
	}
	for _, header := range []string{
		"1月4日 – 1月10日",
		"12月28日 – 1月3日",
		"12月21日 – 12月27日",
	} {
		if !h.tt.HasExactText(header) {
			t.Errorf("Completed is missing week header %q; texts %q", header, h.tt.Texts())
		}
	}
	if h.tt.HasExactText("12月14日 – 12月20日") {
		t.Errorf("empty week header shown; texts %q", h.tt.Texts())
	}
	for _, title := range []string{"上周完成", "周一完成", "跨年三十", "跨年一月一", "周日完成", "一月五日"} {
		if !h.tt.HasExactText(title) {
			t.Errorf("Completed is missing %q; texts %q", title, h.tt.Texts())
		}
	}
	if h.top("1月4日 – 1月10日") >= h.top("一月五日") {
		t.Errorf("newest week header not above its task")
	}
	if h.top("一月五日") >= h.top("12月28日 – 1月3日") {
		t.Errorf("newest week task not above the cross-year header")
	}
	if h.top("12月28日 – 1月3日") >= h.top("跨年一月一") {
		t.Errorf("cross-year week header not above Jan 1 task")
	}
	if h.top("跨年一月一") >= h.top("跨年三十") {
		t.Errorf("within a week later completion should come first")
	}
	if h.top("周日完成") >= h.top("12月21日 – 12月27日") {
		t.Errorf("cross-year week task not above the older week header")
	}

	// Sunday-start weeks split Jan 3 into the following week.
	if err := h.tt.Click("周起始日"); err != nil {
		t.Fatalf("open week-start select: %v", err)
	}
	if err := h.tt.Click("周日"); err != nil {
		t.Fatalf("choose Sunday week start: %v", err)
	}
	for _, header := range []string{
		"1月3日 – 1月9日",
		"12月27日 – 1月2日",
		"12月20日 – 12月26日",
	} {
		if !h.tt.HasExactText(header) {
			t.Errorf("Sunday-start Completed is missing week header %q; texts %q", header, h.tt.Texts())
		}
	}
	if h.top("1月3日 – 1月9日") >= h.top("一月五日") {
		t.Errorf("Jan 3 Sunday header not above its tasks")
	}
	if h.top("一月五日") >= h.top("周日完成") {
		t.Errorf("Jan 5 task should be above Jan 3 within the Sunday-started week")
	}
	if h.top("周日完成") >= h.top("12月27日 – 1月2日") {
		t.Errorf("Jan 3 task not above the previous Sunday-started week")
	}
	h.noUntracked()
}
