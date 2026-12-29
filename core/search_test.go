package core_test

import (
	"slices"
	"testing"

	"todo/core"
)

func TestSearchTasksMatchesTitleNotesAndAttachmentNamesCaseInsensitive(t *testing.T) {
	f := newFixture(t)
	titleMatch := f.createTask("Buy MILK")
	notesMatch, err := f.svc.CreateTask(t.Context(), core.NewTask{Title: "购物清单", Notes: "Remember Apples"})
	if err != nil {
		t.Fatalf("create notes task: %v", err)
	}
	attachmentMatch := f.createTask("整理材料")
	dir := t.TempDir()
	f.addEmbedded(attachmentMatch.ID, writeSourceFile(t, dir, "Final-Report.PDF", "report content"))
	unmatched := f.createTask("无关任务")

	all := []core.Task{titleMatch, notesMatch, attachmentMatch, unmatched}

	cases := []struct {
		query string
		want  []string
	}{
		{query: "milk", want: []string{titleMatch.ID}},
		{query: "MILK", want: []string{titleMatch.ID}},
		{query: "apples", want: []string{notesMatch.ID}},
		{query: "REMEMBER", want: []string{notesMatch.ID}},
		{query: "final-report", want: []string{attachmentMatch.ID}},
		{query: ".pdf", want: []string{attachmentMatch.ID}},
		{query: "材料", want: []string{attachmentMatch.ID}},
		{query: "不存在", want: []string{}},
	}
	for _, tc := range cases {
		got, err := f.svc.SearchTasks(t.Context(), all, tc.query)
		if err != nil {
			t.Fatalf("search %q: %v", tc.query, err)
		}
		if !slices.Equal(taskIDs(got), tc.want) {
			t.Errorf("search %q ids = %v, want %v", tc.query, taskIDs(got), tc.want)
		}
	}
}

func TestSearchTasksEmptyQueryMatchesEverythingInOrderAndSkipsDeleted(t *testing.T) {
	f := newFixture(t)
	first := f.createTask("第一")
	second := f.createTask("题名 Two")
	deleted := f.createTask("已删除")
	if _, err := f.svc.DeleteTask(t.Context(), deleted.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	all := []core.Task{first, second, f.storedTask(deleted.ID)}

	for _, query := range []string{"", "   ", "\t\n"} {
		got, err := f.svc.SearchTasks(t.Context(), all, query)
		if err != nil {
			t.Fatalf("search %q: %v", query, err)
		}
		if want := []string{first.ID, second.ID}; !slices.Equal(taskIDs(got), want) {
			t.Errorf("search %q ids = %v, want %v", query, taskIDs(got), want)
		}
	}

	got, err := f.svc.SearchTasks(t.Context(), all, "two")
	if err != nil {
		t.Fatalf("search two: %v", err)
	}
	if want := []string{second.ID}; !slices.Equal(taskIDs(got), want) {
		t.Errorf("search two ids = %v, want %v", taskIDs(got), want)
	}
}

func TestSearchTasksKeepsInputOrderForMultipleMatches(t *testing.T) {
	f := newFixture(t)
	a := f.createTask("报告 A")
	b := f.createTask("无关")
	c := f.createTask("报告 B")
	got, err := f.svc.SearchTasks(t.Context(), []core.Task{a, b, c}, "报告")
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if want := []string{a.ID, c.ID}; !slices.Equal(taskIDs(got), want) {
		t.Errorf("search ids = %v, want %v", taskIDs(got), want)
	}
}
