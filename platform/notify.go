package platform

import "github.com/egoist/mygo"

// Notifier shows a system notification. MygoNotifier is the production
// implementation; tests supply a fake that records what was shown.
type Notifier interface {
	Notify(title, body string) error
}

// MygoNotifier shows notifications through mygo: notification-area balloons
// on Windows.
type MygoNotifier struct{}

// NewNotifier returns the production Notifier.
func NewNotifier() MygoNotifier { return MygoNotifier{} }

// Notify shows one notification and returns once the system has it.
func (MygoNotifier) Notify(title, body string) error {
	return mygo.NewNotification(mygo.NotificationOptions{Title: title, Body: body}).Show()
}

var _ Notifier = NewNotifier()
