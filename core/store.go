package core

import (
	"context"
	"time"
)

// OutboxOp names the kind of write recorded in the outbox. v1 only writes to
// the outbox; the sync engine will read it later.
type OutboxOp string

const (
	OpCreate   OutboxOp = "create"
	OpUpdate   OutboxOp = "update"
	OpComplete OutboxOp = "complete"
	OpReopen   OutboxOp = "reopen"
	OpDelete   OutboxOp = "delete"
	OpRestore  OutboxOp = "restore"
	OpPurge    OutboxOp = "purge"
)

// Store is the persistence seam the core needs. Its only adapter is SQLite
// (todo/store); core itself imports no UI framework and no database driver.
type Store interface {
	DeviceID() string

	NextTaskSortOrder(ctx context.Context, parentType, parentID string) (int, error)
	CreateTask(ctx context.Context, task Task) error
	GetTask(ctx context.Context, id string) (Task, error)
	UpdateTask(ctx context.Context, task Task, op OutboxOp) error
	DeleteTaskCascade(ctx context.Context, task Task, attachments []Attachment) error
	RestoreTaskCascade(ctx context.Context, task Task, attachments []Attachment) error
	PurgeTask(ctx context.Context, task Task, attachments []Attachment) error
	ChildrenTasks(ctx context.Context, parentType, parentID string, includeDeleted bool) ([]Task, error)
	TasksByIDs(ctx context.Context, ids []string) ([]Task, error)
	ProjectTasks(ctx context.Context, projectID string, includeDeleted bool) ([]Task, error)
	InboxTasks(ctx context.Context) ([]Task, error)
	InboxAllTasks(ctx context.Context) ([]Task, error)
	TodayTasks(ctx context.Context, today string) ([]Task, error)
	TodayAllTasks(ctx context.Context, today string) ([]Task, error)
	UnfinishedTasks(ctx context.Context) ([]Task, error)
	AllTasks(ctx context.Context) ([]Task, error)
	CompletedTasks(ctx context.Context) ([]Task, error)
	TrashTasks(ctx context.Context) ([]Task, error)

	CreateProject(ctx context.Context, project Project) error
	GetProject(ctx context.Context, id string) (Project, error)
	UpdateProject(ctx context.Context, project Project, op OutboxOp) error
	DeleteProjectCascade(ctx context.Context, project Project, tasks []Task) error
	RestoreProjectCascade(ctx context.Context, project Project, tasks []Task, cascadeDeletedAt time.Time) error
	PurgeProject(ctx context.Context, project Project, tasks []Task, attachments []Attachment) error
	Projects(ctx context.Context, includeArchived bool) ([]Project, error)
	TrashProjects(ctx context.Context) ([]Project, error)

	CreateGoal(ctx context.Context, goal Goal) error
	GetGoal(ctx context.Context, id string) (Goal, error)
	UpdateGoal(ctx context.Context, goal Goal, op OutboxOp) error
	DeleteGoalCascade(ctx context.Context, goal Goal, logs []GoalLog, projects []Project, tasks []Task) error
	RestoreGoalCascade(ctx context.Context, goal Goal, logs []GoalLog, projects []Project, tasks []Task, cascadeDeletedAt time.Time) error
	PurgeGoal(ctx context.Context, goal Goal, logs []GoalLog, projects []Project, tasks []Task, attachments []Attachment) error
	Goals(ctx context.Context, includeArchived bool) ([]Goal, error)
	TrashGoals(ctx context.Context) ([]Goal, error)
	CreateGoalLog(ctx context.Context, log GoalLog) error
	GetGoalLog(ctx context.Context, id string) (GoalLog, error)
	UpdateGoalLog(ctx context.Context, log GoalLog, op OutboxOp) error
	GoalLogs(ctx context.Context, goalID string, includeDeleted bool) ([]GoalLog, error)
	GoalTasks(ctx context.Context, goalID string, includeDeleted bool) ([]Task, error)
	GoalProjects(ctx context.Context, goalID string, includeDeleted bool) ([]Project, error)

	GetSetting(ctx context.Context, key string) (string, error)
	SetSetting(ctx context.Context, key, value string) error
	Snapshot(ctx context.Context, path string) error

	CreateAttachment(ctx context.Context, attachment Attachment) error
	GetAttachment(ctx context.Context, id string) (Attachment, error)
	UpdateAttachment(ctx context.Context, attachment Attachment, op OutboxOp) error
	TaskAttachments(ctx context.Context, taskID string, includeDeleted bool) ([]Attachment, error)
	AttachmentNamesForTasks(ctx context.Context, taskIDs []string) (map[string][]string, error)
	CountAttachmentsBySHA(ctx context.Context, sha256 string) (int, error)
}
