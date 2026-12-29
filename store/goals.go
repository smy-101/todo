package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"todo/core"
)

const goalColumns = `id, title, notes, target_month, target_value, unit,
	checkin_cadence, last_checkin_at, archived_at, created_at, updated_at,
	updated_by_device_id, deleted, deleted_at`

const goalLogColumns = `id, goal_id, value, logged_at, notes, created_at,
	updated_at, updated_by_device_id, deleted, deleted_at`

// CreateGoal inserts a Goal row and records the write in the outbox.
func (s *Store) CreateGoal(ctx context.Context, goal core.Goal) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin create goal: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO goal (`+goalColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		goalArgs(goal)...,
	); err != nil {
		return fmt.Errorf("store: create goal: %w", err)
	}
	if err := appendOutbox(ctx, tx, "goal", goal.ID, core.OpCreate, goal, goal.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

// GetGoal returns the Goal with the given id, deleted or not.
func (s *Store) GetGoal(ctx context.Context, id string) (core.Goal, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+goalColumns+` FROM goal WHERE id = ?`, id)
	goal, err := scanGoal(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return core.Goal{}, fmt.Errorf("goal %s: %w", id, core.ErrNotFound)
	}
	if err != nil {
		return core.Goal{}, err
	}
	return goal, nil
}

// UpdateGoal rewrites an existing Goal row and records the write in the
// outbox under op.
func (s *Store) UpdateGoal(ctx context.Context, goal core.Goal, op core.OutboxOp) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin %s goal: %w", op, err)
	}
	defer tx.Rollback()

	if err := updateGoalTx(ctx, tx, goal, op); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteGoalCascade soft-deletes a Goal together with the Goal Logs, Projects
// and Tasks deleted with it in one transaction, recording each write in the
// outbox. Attachments of the Tasks are soft-deleted as well.
func (s *Store) DeleteGoalCascade(ctx context.Context, goal core.Goal, logs []core.GoalLog, projects []core.Project, tasks []core.Task) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin delete goal: %w", err)
	}
	defer tx.Rollback()

	if err := updateGoalTx(ctx, tx, goal, core.OpDelete); err != nil {
		return err
	}
	for _, log := range logs {
		if err := updateGoalLogTx(ctx, tx, log, core.OpDelete); err != nil {
			return err
		}
	}
	for _, project := range projects {
		if err := updateProjectTx(ctx, tx, project, core.OpDelete); err != nil {
			return err
		}
	}
	for _, task := range tasks {
		if err := updateTaskTx(ctx, tx, task, core.OpDelete); err != nil {
			return err
		}
	}
	if err := cascadeAttachmentDelete(ctx, tx, tasks, goal.UpdatedAt, goal.UpdatedByDeviceID); err != nil {
		return err
	}
	return tx.Commit()
}

// RestoreGoalCascade restores a Goal together with the Goal Logs, Projects and
// Tasks deleted with it, along with the Attachments deleted with them, in one
// transaction.
func (s *Store) RestoreGoalCascade(ctx context.Context, goal core.Goal, logs []core.GoalLog, projects []core.Project, tasks []core.Task, cascadeDeletedAt time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin restore goal: %w", err)
	}
	defer tx.Rollback()

	if err := updateGoalTx(ctx, tx, goal, core.OpRestore); err != nil {
		return err
	}
	for _, log := range logs {
		if err := updateGoalLogTx(ctx, tx, log, core.OpRestore); err != nil {
			return err
		}
	}
	for _, project := range projects {
		if err := updateProjectTx(ctx, tx, project, core.OpRestore); err != nil {
			return err
		}
	}
	for _, task := range tasks {
		if err := updateTaskTx(ctx, tx, task, core.OpRestore); err != nil {
			return err
		}
	}
	if err := cascadeAttachmentRestore(ctx, tx, tasks, cascadeDeletedAt, goal.UpdatedAt, goal.UpdatedByDeviceID); err != nil {
		return err
	}
	return tx.Commit()
}

// PurgeGoal permanently deletes a Goal, its Goal Logs, assigned Projects, their
// Tasks and Attachments, recording each write in the outbox, in one
// transaction.
func (s *Store) PurgeGoal(ctx context.Context, goal core.Goal, logs []core.GoalLog, projects []core.Project, tasks []core.Task, attachments []core.Attachment) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin purge goal: %w", err)
	}
	defer tx.Rollback()

	if err := purgeAttachmentsTx(ctx, tx, attachments, goal.UpdatedAt); err != nil {
		return err
	}
	if err := purgeTasksTx(ctx, tx, tasks, goal.UpdatedAt); err != nil {
		return err
	}
	if err := purgeProjectsTx(ctx, tx, projects, goal.UpdatedAt); err != nil {
		return err
	}
	if err := purgeGoalLogsTx(ctx, tx, logs, goal.UpdatedAt); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM goal WHERE id = ?`, goal.ID)
	if err != nil {
		return fmt.Errorf("store: purge goal: %w", err)
	}
	if affected, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("store: purge goal rows: %w", err)
	} else if affected == 0 {
		return fmt.Errorf("goal %s: %w", goal.ID, core.ErrNotFound)
	}
	if err := appendOutbox(ctx, tx, "goal", goal.ID, core.OpPurge, goal, goal.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

// Goals returns non-deleted Goals, optionally including archived ones, oldest
// first.
func (s *Store) Goals(ctx context.Context, includeArchived bool) ([]core.Goal, error) {
	query := `SELECT ` + goalColumns + ` FROM goal WHERE deleted = 0`
	if !includeArchived {
		query += ` AND archived_at IS NULL`
	}
	query += ` ORDER BY created_at, id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("store: query goals: %w", err)
	}
	defer rows.Close()
	return scanGoals(rows)
}

// TrashGoals returns soft-deleted Goals, most recently deleted first.
func (s *Store) TrashGoals(ctx context.Context) ([]core.Goal, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+goalColumns+` FROM goal
		 WHERE deleted = 1
		 ORDER BY deleted_at DESC, id`)
	if err != nil {
		return nil, fmt.Errorf("store: query trash goals: %w", err)
	}
	defer rows.Close()
	return scanGoals(rows)
}

// CreateGoalLog inserts a Goal Log row and records the write in the outbox.
func (s *Store) CreateGoalLog(ctx context.Context, log core.GoalLog) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin create goal log: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO goal_log (`+goalLogColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		goalLogArgs(log)...,
	); err != nil {
		return fmt.Errorf("store: create goal log: %w", err)
	}
	if err := appendOutbox(ctx, tx, "goal_log", log.ID, core.OpCreate, log, log.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

// GetGoalLog returns the Goal Log with the given id, deleted or not.
func (s *Store) GetGoalLog(ctx context.Context, id string) (core.GoalLog, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+goalLogColumns+` FROM goal_log WHERE id = ?`, id)
	log, err := scanGoalLog(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return core.GoalLog{}, fmt.Errorf("goal log %s: %w", id, core.ErrNotFound)
	}
	if err != nil {
		return core.GoalLog{}, err
	}
	return log, nil
}

// UpdateGoalLog rewrites an existing Goal Log row and records the write in the
// outbox under op.
func (s *Store) UpdateGoalLog(ctx context.Context, log core.GoalLog, op core.OutboxOp) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin %s goal log: %w", op, err)
	}
	defer tx.Rollback()

	if err := updateGoalLogTx(ctx, tx, log, op); err != nil {
		return err
	}
	return tx.Commit()
}

// GoalLogs returns a Goal's Goal Logs, most recently logged first. Deleted
// logs are left out unless includeDeleted asks for them.
func (s *Store) GoalLogs(ctx context.Context, goalID string, includeDeleted bool) ([]core.GoalLog, error) {
	query := `SELECT ` + goalLogColumns + ` FROM goal_log WHERE goal_id = ?`
	if !includeDeleted {
		query += ` AND deleted = 0`
	}
	query += ` ORDER BY logged_at DESC, created_at DESC, id`
	rows, err := s.db.QueryContext(ctx, query, goalID)
	if err != nil {
		return nil, fmt.Errorf("store: query goal logs: %w", err)
	}
	defer rows.Close()
	return scanGoalLogs(rows)
}

// GoalTasks returns every Task in a Goal's own task tree: Tasks directly under
// the Goal and their Subtasks. Siblings come in Order. Deleted Tasks are left
// out unless includeDeleted asks for them.
func (s *Store) GoalTasks(ctx context.Context, goalID string, includeDeleted bool) ([]core.Task, error) {
	query := `WITH RECURSIVE tree(id) AS (
		  SELECT id FROM task WHERE parent_type = 'goal' AND parent_id = ?
		  UNION ALL
		  SELECT t.id FROM task t JOIN tree ON t.parent_type = 'task' AND t.parent_id = tree.id
		)
		SELECT ` + taskColumns + ` FROM task WHERE id IN (SELECT id FROM tree)`
	if !includeDeleted {
		query += ` AND deleted = 0`
	}
	query += ` ORDER BY parent_type, parent_id, sort_order, created_at, id`
	rows, err := s.db.QueryContext(ctx, query, goalID)
	if err != nil {
		return nil, fmt.Errorf("store: query goal tasks: %w", err)
	}
	defer rows.Close()
	return scanTasks(rows)
}

// GoalProjects returns the Projects whose goal_id names goalID, oldest first.
// Deleted Projects are left out unless includeDeleted asks for them.
func (s *Store) GoalProjects(ctx context.Context, goalID string, includeDeleted bool) ([]core.Project, error) {
	query := `SELECT ` + projectColumns + ` FROM project WHERE goal_id = ?`
	if !includeDeleted {
		query += ` AND deleted = 0`
	}
	query += ` ORDER BY created_at, id`
	rows, err := s.db.QueryContext(ctx, query, goalID)
	if err != nil {
		return nil, fmt.Errorf("store: query goal projects: %w", err)
	}
	defer rows.Close()
	return scanProjects(rows)
}

func updateGoalTx(ctx context.Context, tx *sql.Tx, goal core.Goal, op core.OutboxOp) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE goal SET
		   title = ?, notes = ?, target_month = ?, target_value = ?, unit = ?,
		   checkin_cadence = ?, last_checkin_at = ?, archived_at = ?,
		   updated_at = ?, updated_by_device_id = ?, deleted = ?, deleted_at = ?
		 WHERE id = ?`,
		goal.Title, goal.Notes, goal.TargetMonth, nullFloat(goal.TargetValue),
		nullString(goal.Unit), string(goal.CheckinCadence),
		nullTime(goal.LastCheckinAt), nullTime(goal.ArchivedAt),
		formatTime(goal.UpdatedAt), goal.UpdatedByDeviceID,
		boolInt(goal.Deleted), nullTime(goal.DeletedAt),
		goal.ID,
	)
	if err != nil {
		return fmt.Errorf("store: %s goal: %w", op, err)
	}
	if affected, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("store: %s goal rows: %w", op, err)
	} else if affected == 0 {
		return fmt.Errorf("goal %s: %w", goal.ID, core.ErrNotFound)
	}
	return appendOutbox(ctx, tx, "goal", goal.ID, op, goal, goal.UpdatedAt)
}

func updateGoalLogTx(ctx context.Context, tx *sql.Tx, log core.GoalLog, op core.OutboxOp) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE goal_log SET
		   value = ?, logged_at = ?, notes = ?, updated_at = ?,
		   updated_by_device_id = ?, deleted = ?, deleted_at = ?
		 WHERE id = ?`,
		log.Value, formatTime(log.LoggedAt), log.Notes, formatTime(log.UpdatedAt),
		log.UpdatedByDeviceID, boolInt(log.Deleted), nullTime(log.DeletedAt),
		log.ID,
	)
	if err != nil {
		return fmt.Errorf("store: %s goal log: %w", op, err)
	}
	if affected, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("store: %s goal log rows: %w", op, err)
	} else if affected == 0 {
		return fmt.Errorf("goal log %s: %w", log.ID, core.ErrNotFound)
	}
	return appendOutbox(ctx, tx, "goal_log", log.ID, op, log, log.UpdatedAt)
}

func scanGoals(rows *sql.Rows) ([]core.Goal, error) {
	var goals []core.Goal
	for rows.Next() {
		goal, err := scanGoal(rows.Scan)
		if err != nil {
			return nil, err
		}
		goals = append(goals, goal)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate goals: %w", err)
	}
	return goals, nil
}

func scanGoal(scan func(dest ...any) error) (core.Goal, error) {
	var (
		g             core.Goal
		targetValue   sql.NullFloat64
		unit          sql.NullString
		cadence       string
		lastCheckinAt sql.NullString
		archivedAt    sql.NullString
		deletedAt     sql.NullString
		createdAt     string
		updatedAt     string
		deleted       int
	)
	if err := scan(
		&g.ID, &g.Title, &g.Notes, &g.TargetMonth, &targetValue, &unit,
		&cadence, &lastCheckinAt, &archivedAt, &createdAt, &updatedAt,
		&g.UpdatedByDeviceID, &deleted, &deletedAt,
	); err != nil {
		return core.Goal{}, fmt.Errorf("store: scan goal: %w", err)
	}
	g.Unit = unit.String
	g.CheckinCadence = core.CheckinCadence(cadence)
	g.Deleted = deleted != 0
	if targetValue.Valid {
		value := targetValue.Float64
		g.TargetValue = &value
	}
	var err error
	if g.CreatedAt, err = parseTime(createdAt); err != nil {
		return core.Goal{}, err
	}
	if g.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return core.Goal{}, err
	}
	if g.LastCheckinAt, err = parseNullTime(lastCheckinAt); err != nil {
		return core.Goal{}, err
	}
	if g.ArchivedAt, err = parseNullTime(archivedAt); err != nil {
		return core.Goal{}, err
	}
	if g.DeletedAt, err = parseNullTime(deletedAt); err != nil {
		return core.Goal{}, err
	}
	return g, nil
}

func goalArgs(g core.Goal) []any {
	return []any{
		g.ID, g.Title, g.Notes, g.TargetMonth, nullFloat(g.TargetValue),
		nullString(g.Unit), string(g.CheckinCadence), nullTime(g.LastCheckinAt),
		nullTime(g.ArchivedAt), formatTime(g.CreatedAt), formatTime(g.UpdatedAt),
		g.UpdatedByDeviceID, boolInt(g.Deleted), nullTime(g.DeletedAt),
	}
}

func scanGoalLogs(rows *sql.Rows) ([]core.GoalLog, error) {
	var logs []core.GoalLog
	for rows.Next() {
		log, err := scanGoalLog(rows.Scan)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate goal logs: %w", err)
	}
	return logs, nil
}

func scanGoalLog(scan func(dest ...any) error) (core.GoalLog, error) {
	var (
		l         core.GoalLog
		loggedAt  string
		createdAt string
		updatedAt string
		deletedAt sql.NullString
		deleted   int
	)
	if err := scan(
		&l.ID, &l.GoalID, &l.Value, &loggedAt, &l.Notes, &createdAt,
		&updatedAt, &l.UpdatedByDeviceID, &deleted, &deletedAt,
	); err != nil {
		return core.GoalLog{}, fmt.Errorf("store: scan goal log: %w", err)
	}
	l.Deleted = deleted != 0
	var err error
	if l.LoggedAt, err = parseTime(loggedAt); err != nil {
		return core.GoalLog{}, err
	}
	if l.CreatedAt, err = parseTime(createdAt); err != nil {
		return core.GoalLog{}, err
	}
	if l.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return core.GoalLog{}, err
	}
	if l.DeletedAt, err = parseNullTime(deletedAt); err != nil {
		return core.GoalLog{}, err
	}
	return l, nil
}

func goalLogArgs(l core.GoalLog) []any {
	return []any{
		l.ID, l.GoalID, l.Value, formatTime(l.LoggedAt), l.Notes,
		formatTime(l.CreatedAt), formatTime(l.UpdatedAt), l.UpdatedByDeviceID,
		boolInt(l.Deleted), nullTime(l.DeletedAt),
	}
}

func nullFloat(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}
