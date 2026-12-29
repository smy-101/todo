package core_test

import (
	"slices"
	"testing"
	"time"

	"todo/core"
	"todo/store"
)

// setClock moves the fixture's clock to a local time of day on 2026-12-29.
func (f *fixture) setClock(hour, minute int) {
	f.now = time.Date(2026, 12, 29, hour, minute, 0, 0, time.UTC)
}

func (f *fixture) due() []core.Task {
	f.t.Helper()
	tasks, err := f.svc.DueDeadlineNotifications(f.t.Context())
	if err != nil {
		f.t.Fatalf("due deadline notifications: %v", err)
	}
	return tasks
}

func TestDeadlineNotificationFiresOnceAtNineOnlyForTodaysDeadlines(t *testing.T) {
	f := newFixture(t)
	f.setClock(8, 30)
	deadlineToday := "2026-12-29"
	f.createDated("截止今天", "2026-12-29", deadlineToday)
	f.createDated("只有计划日", "2026-12-29", "")
	f.createDated("截止明天", "", "2026-12-30")
	f.createDated("已经逾期", "", "2026-12-28")
	completed := f.createDated("已完成", "", deadlineToday)
	if _, err := f.svc.CompleteTask(f.t.Context(), completed.ID); err != nil {
		t.Fatalf("complete task: %v", err)
	}
	deleted := f.createDated("已删除", "", deadlineToday)
	if _, err := f.svc.DeleteTask(f.t.Context(), deleted.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	f.createDated("没有日期", "", "")

	// Before 09:00 nothing is due, and the day is not spent.
	if got := f.due(); got != nil {
		t.Fatalf("before 09:00 = %v, want nothing", titlesOf(got))
	}
	f.setClock(8, 59)
	if got := f.due(); got != nil {
		t.Fatalf("at 08:59 = %v, want nothing", titlesOf(got))
	}

	// At 09:00 the one unfinished Task whose Deadline is today is returned.
	f.setClock(9, 0)
	got := f.due()
	if want := []string{"截止今天"}; !slices.Equal(titlesOf(got), want) {
		t.Fatalf("at 09:00 = %v, want %v", titlesOf(got), want)
	}

	// The same day never repeats, even when more Tasks become due.
	f.setClock(9, 1)
	f.createDated("九点后到期", "", deadlineToday)
	f.setClock(23, 59)
	if got := f.due(); got != nil {
		t.Errorf("later the same day = %v, want nothing", titlesOf(got))
	}

	// The next morning the newly due Tasks are returned, yesterday's are not.
	f.now = time.Date(2026, 12, 30, 8, 59, 0, 0, time.UTC)
	if got := f.due(); got != nil {
		t.Fatalf("next day at 08:59 = %v, want nothing", titlesOf(got))
	}
	f.now = time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	got = f.due()
	if want := []string{"截止明天"}; !slices.Equal(titlesOf(got), want) {
		t.Errorf("next day at 09:00 = %v, want %v", titlesOf(got), want)
	}
}

func TestDeadlineNotificationListsEveryDueTaskInOrder(t *testing.T) {
	f := newFixture(t)
	first := f.createDated("甲", "", "2026-12-29")
	second := f.createDated("乙", "", "2026-12-29")
	f.createDated("丙", "", "2026-12-29")
	if _, err := f.svc.ReorderTasks(f.t.Context(), core.TaskParent{}, []string{second.ID, first.ID}); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	f.setClock(12, 0)

	// An app started after 09:00 still gets the morning's notification, with
	// the Tasks in their Order.
	got := f.due()
	if want := []string{"乙", "甲", "丙"}; !slices.Equal(titlesOf(got), want) {
		t.Errorf("due = %v, want %v in Order", titlesOf(got), want)
	}

	// Subtasks and Tasks under a Project or a Goal count like any other Task.
	goal := f.createGoal(core.NewGoal{})
	project := f.createProject("项目")
	inProject := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "项目任务")
	subtask := f.createTaskIn(core.TaskParent{Type: core.ParentTask, ID: inProject.ID}, "子任务")
	inGoal := f.createTaskIn(core.TaskParent{Type: core.ParentGoal, ID: goal.ID}, "目标任务")
	for _, task := range []core.Task{inProject, subtask, inGoal} {
		f.setTask(task.ID, core.TaskPatch{Deadline: datePtr("2026-12-30")})
	}
	f.now = time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	got = f.due()
	// Order is per parent, so across parents only the membership is fixed.
	if want := sortedTaskIDs([]core.Task{inProject, subtask, inGoal}); !slices.Equal(sortedTaskIDs(got), want) {
		t.Errorf("due next day = %v, want exactly %v", titlesOf(got), titlesOf([]core.Task{inProject, subtask, inGoal}))
	}
}

func TestDeadlineNotificationRespectsTheSwitch(t *testing.T) {
	f := newFixture(t)
	f.createDated("截止今天", "", "2026-12-29")

	// Off: nothing at 09:00, and the day is not spent.
	if _, err := f.svc.SetDeadlineNotify(t.Context(), false); err != nil {
		t.Fatalf("turn off: %v", err)
	}
	f.setClock(9, 0)
	if got := f.due(); got != nil {
		t.Fatalf("switched off = %v, want nothing", titlesOf(got))
	}

	// Turned back on the same day, the first check after 09:00 notifies once.
	if _, err := f.svc.SetDeadlineNotify(t.Context(), true); err != nil {
		t.Fatalf("turn on: %v", err)
	}
	f.setClock(15, 0)
	if got := f.due(); !slices.Equal(titlesOf(got), []string{"截止今天"}) {
		t.Fatalf("after turning on = %v, want 截止今天", titlesOf(got))
	}
	if got := f.due(); got != nil {
		t.Errorf("second check after turning on = %v, want nothing", titlesOf(got))
	}

	// A day spent while on stays spent when the switch is toggled again.
	if _, err := f.svc.SetDeadlineNotify(t.Context(), false); err != nil {
		t.Fatalf("turn off again: %v", err)
	}
	if _, err := f.svc.SetDeadlineNotify(t.Context(), true); err != nil {
		t.Fatalf("turn on again: %v", err)
	}
	if got := f.due(); got != nil {
		t.Errorf("after toggling the switch = %v, want nothing", titlesOf(got))
	}
}

func TestDeadlineNotificationDoesNotRepeatAfterRestart(t *testing.T) {
	f := newFixture(t)
	f.createDated("截止今天", "", "2026-12-29")
	f.setClock(9, 0)
	if got := f.due(); !slices.Equal(titlesOf(got), []string{"截止今天"}) {
		t.Fatalf("first run = %v, want 截止今天", titlesOf(got))
	}

	// The spent day is in the database: an app restarted later that day, or
	// the next morning before nine, stays quiet.
	if err := f.store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}
	for _, at := range []time.Time{
		time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC),
		time.Date(2026, 12, 30, 8, 59, 0, 0, time.UTC),
	} {
		reopened, err := store.Open(f.dbPath)
		if err != nil {
			t.Fatalf("reopen store: %v", err)
		}
		svc, err := core.New(core.Deps{Store: reopened, Now: func() time.Time { return at }})
		if err != nil {
			t.Fatalf("new core service: %v", err)
		}
		tasks, err := svc.DueDeadlineNotifications(t.Context())
		if err != nil {
			t.Fatalf("due deadline notifications at %s: %v", at, err)
		}
		if tasks != nil {
			t.Errorf("reopened at %s = %v, want nothing", at.Format(time.RFC3339), titlesOf(tasks))
		}
		if err := reopened.Close(); err != nil {
			t.Fatalf("close reopened store: %v", err)
		}
	}
}

func TestDeadlineNotificationSpendsTheDayEvenWithNothingDue(t *testing.T) {
	f := newFixture(t)
	f.setClock(9, 0)
	if got := f.due(); got != nil {
		t.Fatalf("nothing due = %v, want nothing", titlesOf(got))
	}
	// A Task given today's Deadline after the morning check does not notify:
	// the user just set it.
	f.createDated("上午后到期", "", "2026-12-29")
	f.setClock(9, 30)
	if got := f.due(); got != nil {
		t.Errorf("after adding a due task post-check = %v, want nothing", titlesOf(got))
	}
}
