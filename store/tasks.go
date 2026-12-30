package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"todo/core"
)

const taskColumns = `id, title, notes, parent_type, parent_id, planned_date, deadline,
	sort_order, completed_at, rollover_count, repeat_rule, series_id,
	created_at, updated_at, updated_by_device_id, deleted, deleted_at`

// NextTaskSortOrder returns the Order value that appends a new Task after
// every sibling under the same parent, including trashed ones so that
// restoring a Task can never collide with a newer Task's Order.
func (s *Store) NextTaskSortOrder(ctx context.Context, parentType, parentID string) (int, error) {
	var next int
	query := `SELECT COALESCE(MAX(sort_order), -1) + 1 FROM task
		 WHERE parent_type IS NULL AND parent_id IS NULL`
	args := []any{}
	if parentType != "" {
		query = `SELECT COALESCE(MAX(sort_order), -1) + 1 FROM task
		 WHERE parent_type = ? AND parent_id = ?`
		args = []any{parentType, parentID}
	}
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&next); err != nil {
		return 0, fmt.Errorf("store: next task sort order: %w", err)
	}
	return next, nil
}

// ChildrenTasks returns Tasks directly under one parent in Order. The zero
// parent selects top-level Tasks. Deleted Tasks are left out unless
// includeDeleted asks for them.
func (s *Store) ChildrenTasks(ctx context.Context, parentType, parentID string, includeDeleted bool) ([]core.Task, error) {
	query := `SELECT ` + taskColumns + ` FROM task WHERE `
	var args []any
	if parentType == "" {
		query += `parent_type IS NULL AND parent_id IS NULL`
	} else {
		query += `parent_type = ? AND parent_id = ?`
		args = append(args, parentType, parentID)
	}
	if !includeDeleted {
		query += ` AND deleted = 0`
	}
	query += ` ORDER BY sort_order, created_at, id`
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("store: query children: %w", err)
	}
	defer rows.Close()
	return scanTasks(rows)
}

// ProjectTasks returns every Task in a Project's tree, directly under it or
// nested as Subtasks. Siblings come in Order. Deleted Tasks are left out
// unless includeDeleted asks for them.
func (s *Store) ProjectTasks(ctx context.Context, projectID string, includeDeleted bool) ([]core.Task, error) {
	query := `WITH RECURSIVE tree(id) AS (
		  SELECT id FROM task WHERE parent_type = 'project' AND parent_id = ?
		  UNION ALL
		  SELECT t.id FROM task t JOIN tree ON t.parent_type = 'task' AND t.parent_id = tree.id
		)
		SELECT ` + taskColumns + ` FROM task WHERE id IN (SELECT id FROM tree)`
	if !includeDeleted {
		query += ` AND deleted = 0`
	}
	query += ` ORDER BY parent_type, parent_id, sort_order, created_at, id`
	rows, err := s.db.QueryContext(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("store: query project tasks: %w", err)
	}
	defer rows.Close()
	return scanTasks(rows)
}

// CreateTask inserts a Task row and records the write in the outbox.
func (s *Store) CreateTask(ctx context.Context, task core.Task) error {
	return s.writeTask(ctx, task, core.OpCreate,
		`INSERT INTO task (`+taskColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		taskArgs(task)...)
}

// GetTask returns the Task with the given id, deleted or not.
func (s *Store) GetTask(ctx context.Context, id string) (core.Task, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+taskColumns+` FROM task WHERE id = ?`, id)
	task, err := scanTask(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return core.Task{}, fmt.Errorf("task %s: %w", id, core.ErrNotFound)
	}
	if err != nil {
		return core.Task{}, err
	}
	return task, nil
}

// UpdateTask rewrites an existing Task row and records the write in the
// outbox under op.
func (s *Store) UpdateTask(ctx context.Context, task core.Task, op core.OutboxOp) error {
	return s.writeTask(ctx, task, op,
		`UPDATE task SET
		   title = ?, notes = ?, parent_type = ?, parent_id = ?,
		   planned_date = ?, deadline = ?, sort_order = ?, completed_at = ?,
		   rollover_count = ?, repeat_rule = ?, series_id = ?,
		   updated_at = ?, updated_by_device_id = ?, deleted = ?, deleted_at = ?
		 WHERE id = ?`,
		task.Title, task.Notes,
		nullString(task.ParentType), nullString(task.ParentID),
		nullString(task.PlannedDate), nullString(task.Deadline),
		task.SortOrder, nullTime(task.CompletedAt),
		task.RolloverCount, nullString(task.RepeatRule), nullString(task.SeriesID),
		formatTime(task.UpdatedAt), task.UpdatedByDeviceID,
		boolInt(task.Deleted), nullTime(task.DeletedAt),
		task.ID,
	)
}

// InboxTasks returns uncategorised, unfinished Tasks in Order.
func (s *Store) InboxTasks(ctx context.Context) ([]core.Task, error) {
	return s.inboxTasks(ctx, false)
}

// InboxAllTasks returns the Inbox's Tasks with their Subtasks in Order:
// the uncategorised, dateless Tasks and, nested under them, every live Task
// that is a Subtask of one, whatever its own dates (as ProjectTasks does for
// a Project); completed ones included.
func (s *Store) InboxAllTasks(ctx context.Context) ([]core.Task, error) {
	query := `WITH RECURSIVE tree(id) AS (
		  SELECT id FROM task WHERE deleted = 0 AND parent_type IS NULL AND planned_date IS NULL
		  UNION ALL
		  SELECT t.id FROM task t JOIN tree ON t.parent_type = 'task' AND t.parent_id = tree.id WHERE t.deleted = 0
		)
		SELECT ` + taskColumns + ` FROM task WHERE id IN (SELECT id FROM tree)
		ORDER BY parent_type, parent_id, sort_order, created_at, id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("store: query inbox: %w", err)
	}
	defer rows.Close()
	return scanTasks(rows)
}

// inboxTasks returns uncategorised, dateless Tasks in Order; the zero
// parent's own Tasks, without their Subtasks.
func (s *Store) inboxTasks(ctx context.Context, includeCompleted bool) ([]core.Task, error) {
	query := `SELECT ` + taskColumns + ` FROM task
		 WHERE deleted = 0
		   AND parent_type IS NULL AND planned_date IS NULL`
	if !includeCompleted {
		query += ` AND completed_at IS NULL`
	}
	query += ` ORDER BY sort_order, created_at, id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("store: query inbox: %w", err)
	}
	defer rows.Close()
	return scanTasks(rows)
}

// TasksByIDs returns the live Tasks with the given ids, deleted ones left
// out; an id that matches nothing adds no row.
func (s *Store) TasksByIDs(ctx context.Context, ids []string) ([]core.Task, error) {
	var out []core.Task
	// SQLite keeps the number of host parameters small; a long list is asked
	// in chunks.
	for start := 0; start < len(ids); start += 500 {
		end := min(start+500, len(ids))
		chunk := ids[start:end]
		query := `SELECT ` + taskColumns + ` FROM task WHERE deleted = 0 AND id IN (` +
			strings.TrimSuffix(strings.Repeat("?,", len(chunk)), ",") + `)`
		args := make([]any, len(chunk))
		for i, id := range chunk {
			args[i] = id
		}
		rows, err := s.db.QueryContext(ctx, query, args...)
		if err != nil {
			return nil, fmt.Errorf("store: query tasks by ids: %w", err)
		}
		tasks, err := scanTasks(rows)
		rows.Close()
		if err != nil {
			return nil, err
		}
		out = append(out, tasks...)
	}
	return out, nil
}

// TodayTasks returns unfinished Tasks whose Planned Date is no later than
// today, in Order. Whether a Task is overdue and how overdue Tasks sort are
// the core's rules.
func (s *Store) TodayTasks(ctx context.Context, today string) ([]core.Task, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM task
		 WHERE deleted = 0 AND completed_at IS NULL
		   AND planned_date IS NOT NULL AND planned_date <= ?
		 ORDER BY sort_order, created_at, id`, today)
	if err != nil {
		return nil, fmt.Errorf("store: query today: %w", err)
	}
	defer rows.Close()
	return scanTasks(rows)
}

// TodayAllTasks returns live Tasks whose Planned Date is no later than
// today, completed ones included, in Order. Whether a Task is overdue and
// how overdue Tasks sort are the core's rules.
func (s *Store) TodayAllTasks(ctx context.Context, today string) ([]core.Task, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM task
		 WHERE deleted = 0
		   AND planned_date IS NOT NULL AND planned_date <= ?
		 ORDER BY sort_order, created_at, id`, today)
	if err != nil {
		return nil, fmt.Errorf("store: query today all: %w", err)
	}
	defer rows.Close()
	return scanTasks(rows)
}

// UnfinishedTasks returns every unfinished Task in Order. The core filters
// it for rules such as which Tasks are overdue.
func (s *Store) UnfinishedTasks(ctx context.Context) ([]core.Task, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM task
		 WHERE deleted = 0 AND completed_at IS NULL
		 ORDER BY sort_order, created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("store: query unfinished: %w", err)
	}
	defer rows.Close()
	return scanTasks(rows)
}

// AllTasks returns every live Task in Order, completed ones included. The
// core filters it for the Views that show completed Tasks too.
func (s *Store) AllTasks(ctx context.Context) ([]core.Task, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM task
		 WHERE deleted = 0
		 ORDER BY sort_order, created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("store: query all tasks: %w", err)
	}
	defer rows.Close()
	return scanTasks(rows)
}

// CompletedTasks returns completed Tasks, most recently completed first.
func (s *Store) CompletedTasks(ctx context.Context) ([]core.Task, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM task
		 WHERE deleted = 0 AND completed_at IS NOT NULL
		 ORDER BY completed_at DESC, created_at DESC, id`)
	if err != nil {
		return nil, fmt.Errorf("store: query completed: %w", err)
	}
	defer rows.Close()
	return scanTasks(rows)
}

// PurgeTask permanently deletes a Task row and its Attachment rows and
// records each write in the outbox, in one transaction.
func (s *Store) PurgeTask(ctx context.Context, task core.Task, attachments []core.Attachment) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin purge task: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `DELETE FROM task WHERE id = ?`, task.ID)
	if err != nil {
		return fmt.Errorf("store: purge task: %w", err)
	}
	if affected, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("store: purge task rows: %w", err)
	} else if affected == 0 {
		return fmt.Errorf("task %s: %w", task.ID, core.ErrNotFound)
	}
	if err := appendOutbox(ctx, tx, "task", task.ID, core.OpPurge, task, task.UpdatedAt); err != nil {
		return err
	}
	for _, attachment := range attachments {
		res, err := tx.ExecContext(ctx, `DELETE FROM attachment WHERE id = ?`, attachment.ID)
		if err != nil {
			return fmt.Errorf("store: purge attachment: %w", err)
		}
		if affected, err := res.RowsAffected(); err != nil {
			return fmt.Errorf("store: purge attachment rows: %w", err)
		} else if affected == 0 {
			return fmt.Errorf("attachment %s: %w", attachment.ID, core.ErrNotFound)
		}
		if err := appendOutbox(ctx, tx, "attachment", attachment.ID, core.OpPurge, attachment, task.UpdatedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// writeTask runs one Task write and its outbox entry in a single transaction.
func (s *Store) writeTask(ctx context.Context, task core.Task, op core.OutboxOp, query string, args ...any) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin %s task: %w", op, err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("store: %s task: %w", op, err)
	}
	if affected, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("store: %s task rows: %w", op, err)
	} else if affected == 0 {
		return fmt.Errorf("task %s: %w", task.ID, core.ErrNotFound)
	}
	if err := appendOutbox(ctx, tx, "task", task.ID, op, task, task.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

// TrashTasks returns soft-deleted Tasks, most recently deleted first.
func (s *Store) TrashTasks(ctx context.Context) ([]core.Task, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM task
		 WHERE deleted = 1
		 ORDER BY deleted_at DESC, id`)
	if err != nil {
		return nil, fmt.Errorf("store: query trash: %w", err)
	}
	defer rows.Close()
	return scanTasks(rows)
}

func scanTasks(rows *sql.Rows) ([]core.Task, error) {
	var tasks []core.Task
	for rows.Next() {
		task, err := scanTask(rows.Scan)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate tasks: %w", err)
	}
	return tasks, nil
}

func scanTask(scan func(dest ...any) error) (core.Task, error) {
	var (
		t           core.Task
		parentType  sql.NullString
		parentID    sql.NullString
		plannedDate sql.NullString
		deadline    sql.NullString
		completedAt sql.NullString
		repeatRule  sql.NullString
		seriesID    sql.NullString
		deletedAt   sql.NullString
		createdAt   string
		updatedAt   string
		deleted     int
	)
	if err := scan(
		&t.ID, &t.Title, &t.Notes, &parentType, &parentID, &plannedDate, &deadline,
		&t.SortOrder, &completedAt, &t.RolloverCount, &repeatRule, &seriesID,
		&createdAt, &updatedAt, &t.UpdatedByDeviceID, &deleted, &deletedAt,
	); err != nil {
		return core.Task{}, fmt.Errorf("store: scan task: %w", err)
	}

	t.ParentType = parentType.String
	t.ParentID = parentID.String
	t.PlannedDate = plannedDate.String
	t.Deadline = deadline.String
	t.RepeatRule = repeatRule.String
	t.SeriesID = seriesID.String
	t.Deleted = deleted != 0

	var err error
	if t.CreatedAt, err = parseTime(createdAt); err != nil {
		return core.Task{}, err
	}
	if t.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return core.Task{}, err
	}
	if t.CompletedAt, err = parseNullTime(completedAt); err != nil {
		return core.Task{}, err
	}
	if t.DeletedAt, err = parseNullTime(deletedAt); err != nil {
		return core.Task{}, err
	}
	return t, nil
}

func taskArgs(t core.Task) []any {
	return []any{
		t.ID, t.Title, t.Notes,
		nullString(t.ParentType), nullString(t.ParentID),
		nullString(t.PlannedDate), nullString(t.Deadline),
		t.SortOrder, nullTime(t.CompletedAt), t.RolloverCount,
		nullString(t.RepeatRule), nullString(t.SeriesID),
		formatTime(t.CreatedAt), formatTime(t.UpdatedAt), t.UpdatedByDeviceID,
		boolInt(t.Deleted), nullTime(t.DeletedAt),
	}
}

func appendOutbox(ctx context.Context, tx *sql.Tx, entityType, entityID string, op core.OutboxOp, payload any, at time.Time) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("store: marshal outbox payload: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO outbox (entity_type, entity_id, op, payload, created_at) VALUES (?, ?, ?, ?, ?)`,
		entityType, entityID, string(op), string(data), formatTime(at),
	); err != nil {
		return fmt.Errorf("store: insert outbox entry: %w", err)
	}
	return nil
}

func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return formatTime(*t)
}

func parseNullTime(s sql.NullString) (*time.Time, error) {
	if !s.Valid || s.String == "" {
		return nil, nil
	}
	t, err := parseTime(s.String)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func parseTime(s string) (time.Time, error) {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("store: parse timestamp %q: %w", s, err)
	}
	return t.UTC(), nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
