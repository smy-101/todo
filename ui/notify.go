package ui

import (
	"context"
	"fmt"
	"strings"

	"todo/core"
)

// Notifier shows a system notification. platform.MygoNotifier is the
// production implementation; tests supply a fake that records what was shown.
type Notifier interface {
	Notify(title, body string) error
}

// deadlineNotificationTitles is how many Task titles the notification body
// lists before summing up the rest; a Windows balloon shows about 255
// characters.
const deadlineNotificationTitles = 5

// DeadlineNotifier turns core's morning Deadline check into one system
// notification: main.go runs Check on a timer, and when core reports the
// Tasks to notify about, one notification lists them all. Which Tasks count,
// when the day's check is due and that it never repeats are core's rules;
// this only words the notification in Simplified Chinese.
type DeadlineNotifier struct {
	svc      Service
	notifier Notifier
}

// NewDeadlineNotifier builds a DeadlineNotifier over a core service and the
// system notifier.
func NewDeadlineNotifier(svc Service, notifier Notifier) *DeadlineNotifier {
	return &DeadlineNotifier{svc: svc, notifier: notifier}
}

// Check runs the Deadline notification check once and shows the notification
// when core has Tasks to notify about.
func (d *DeadlineNotifier) Check(ctx context.Context) error {
	tasks, err := d.svc.DueDeadlineNotifications(ctx)
	if err != nil {
		return err
	}
	if len(tasks) == 0 {
		return nil
	}
	title, body := deadlineNotificationText(tasks)
	return d.notifier.Notify(title, body)
}

// deadlineNotificationText words the notification for the Tasks whose
// Deadline is today: one title saying how many, and a body naming them.
func deadlineNotificationText(tasks []core.Task) (title, body string) {
	title = fmt.Sprintf("今天有 %d 个任务到期", len(tasks))
	shown := tasks
	if len(shown) > deadlineNotificationTitles {
		shown = shown[:deadlineNotificationTitles]
	}
	titles := make([]string, len(shown))
	for i, task := range shown {
		titles[i] = task.Title
	}
	body = strings.Join(titles, "、")
	if len(tasks) > len(shown) {
		body += fmt.Sprintf(" 等共 %d 个任务", len(tasks))
	}
	return title, body
}
