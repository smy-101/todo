package core

import "context"

// OutboxOp names the kind of write recorded in the outbox. v1 only writes to
// the outbox; the sync engine will read it later.
type OutboxOp string

const (
	OpCreate   OutboxOp = "create"
	OpUpdate   OutboxOp = "update"
	OpComplete OutboxOp = "complete"
	OpDelete   OutboxOp = "delete"
	OpRestore  OutboxOp = "restore"
	OpPurge    OutboxOp = "purge"
)

// Store is the persistence seam the core needs. Its only adapter is SQLite
// (todo/store); core itself imports no UI framework and no database driver.
type Store interface {
	DeviceID() string

	NextTaskSortOrder(ctx context.Context) (int, error)
	CreateTask(ctx context.Context, task Task) error
	GetTask(ctx context.Context, id string) (Task, error)
	UpdateTask(ctx context.Context, task Task, op OutboxOp) error
	PurgeTask(ctx context.Context, task Task) error
	InboxTasks(ctx context.Context) ([]Task, error)
	InboxAllTasks(ctx context.Context) ([]Task, error)
	TodayTasks(ctx context.Context, today string) ([]Task, error)
	UnfinishedTasks(ctx context.Context) ([]Task, error)
	CompletedTasks(ctx context.Context) ([]Task, error)
	TrashTasks(ctx context.Context) ([]Task, error)
}
