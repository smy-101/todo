package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"todo/core"
)

const projectColumns = `id, title, notes, goal_id, deadline, completed_at,
	archived_at, created_at, updated_at, updated_by_device_id, deleted, deleted_at`

// CreateProject inserts a Project row and records the write in the outbox.
func (s *Store) CreateProject(ctx context.Context, project core.Project) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin create project: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO project (`+projectColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		projectArgs(project)...,
	); err != nil {
		return fmt.Errorf("store: create project: %w", err)
	}
	if err := appendOutbox(ctx, tx, "project", project.ID, core.OpCreate, project, project.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

// GetProject returns the Project with the given id, deleted or not.
func (s *Store) GetProject(ctx context.Context, id string) (core.Project, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+projectColumns+` FROM project WHERE id = ?`, id)
	project, err := scanProject(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return core.Project{}, fmt.Errorf("project %s: %w", id, core.ErrNotFound)
	}
	if err != nil {
		return core.Project{}, err
	}
	return project, nil
}

// UpdateProject rewrites an existing Project row and records the write in
// the outbox under op.
func (s *Store) UpdateProject(ctx context.Context, project core.Project, op core.OutboxOp) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin %s project: %w", op, err)
	}
	defer tx.Rollback()

	if err := updateProjectTx(ctx, tx, project, op); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteProjectCascade soft-deletes a Project, its Tasks and their
// Attachments in one transaction, recording each write in the outbox.
func (s *Store) DeleteProjectCascade(ctx context.Context, project core.Project, tasks []core.Task) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin delete project: %w", err)
	}
	defer tx.Rollback()

	if err := updateProjectTx(ctx, tx, project, core.OpDelete); err != nil {
		return err
	}
	for _, task := range tasks {
		if err := updateTaskTx(ctx, tx, task, core.OpDelete); err != nil {
			return err
		}
	}
	if err := cascadeAttachmentDelete(ctx, tx, tasks, project.UpdatedAt, project.UpdatedByDeviceID); err != nil {
		return err
	}
	return tx.Commit()
}

// RestoreProjectCascade restores a Project and the Tasks that were
// soft-deleted with it, along with the Attachments deleted with them, in
// one transaction.
func (s *Store) RestoreProjectCascade(ctx context.Context, project core.Project, tasks []core.Task, cascadeDeletedAt time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin restore project: %w", err)
	}
	defer tx.Rollback()

	if err := updateProjectTx(ctx, tx, project, core.OpRestore); err != nil {
		return err
	}
	for _, task := range tasks {
		if err := updateTaskTx(ctx, tx, task, core.OpRestore); err != nil {
			return err
		}
	}
	if err := cascadeAttachmentRestore(ctx, tx, tasks, cascadeDeletedAt, project.UpdatedAt, project.UpdatedByDeviceID); err != nil {
		return err
	}
	return tx.Commit()
}

// PurgeProject permanently deletes a Project, every Task in its tree and their
// Attachment rows, recording each write in the outbox, in one transaction.
func (s *Store) PurgeProject(ctx context.Context, project core.Project, tasks []core.Task, attachments []core.Attachment) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin purge project: %w", err)
	}
	defer tx.Rollback()

	if err := purgeAttachmentsTx(ctx, tx, attachments, project.UpdatedAt); err != nil {
		return err
	}
	if err := purgeTasksTx(ctx, tx, tasks, project.UpdatedAt); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM project WHERE id = ?`, project.ID)
	if err != nil {
		return fmt.Errorf("store: purge project: %w", err)
	}
	if affected, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("store: purge project rows: %w", err)
	} else if affected == 0 {
		return fmt.Errorf("project %s: %w", project.ID, core.ErrNotFound)
	}
	if err := appendOutbox(ctx, tx, "project", project.ID, core.OpPurge, project, project.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

// Projects returns non-deleted Projects, optionally including archived
// ones, oldest first.
func (s *Store) Projects(ctx context.Context, includeArchived bool) ([]core.Project, error) {
	query := `SELECT ` + projectColumns + ` FROM project WHERE deleted = 0`
	if !includeArchived {
		query += ` AND archived_at IS NULL`
	}
	query += ` ORDER BY created_at, id`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("store: query projects: %w", err)
	}
	defer rows.Close()
	return scanProjects(rows)
}

// TrashProjects returns soft-deleted Projects, most recently deleted first.
func (s *Store) TrashProjects(ctx context.Context) ([]core.Project, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+projectColumns+` FROM project
		 WHERE deleted = 1
		 ORDER BY deleted_at DESC, id`)
	if err != nil {
		return nil, fmt.Errorf("store: query trash projects: %w", err)
	}
	defer rows.Close()
	return scanProjects(rows)
}

func updateProjectTx(ctx context.Context, tx *sql.Tx, project core.Project, op core.OutboxOp) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE project SET
		   title = ?, notes = ?, goal_id = ?, deadline = ?, completed_at = ?,
		   archived_at = ?, updated_at = ?, updated_by_device_id = ?,
		   deleted = ?, deleted_at = ?
		 WHERE id = ?`,
		project.Title, project.Notes,
		nullString(project.GoalID), nullString(project.Deadline),
		nullTime(project.CompletedAt), nullTime(project.ArchivedAt),
		formatTime(project.UpdatedAt), project.UpdatedByDeviceID,
		boolInt(project.Deleted), nullTime(project.DeletedAt),
		project.ID,
	)
	if err != nil {
		return fmt.Errorf("store: %s project: %w", op, err)
	}
	if affected, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("store: %s project rows: %w", op, err)
	} else if affected == 0 {
		return fmt.Errorf("project %s: %w", project.ID, core.ErrNotFound)
	}
	return appendOutbox(ctx, tx, "project", project.ID, op, project, project.UpdatedAt)
}

func updateTaskTx(ctx context.Context, tx *sql.Tx, task core.Task, op core.OutboxOp) error {
	res, err := tx.ExecContext(ctx,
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
	if err != nil {
		return fmt.Errorf("store: %s task: %w", op, err)
	}
	if affected, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("store: %s task rows: %w", op, err)
	} else if affected == 0 {
		return fmt.Errorf("task %s: %w", task.ID, core.ErrNotFound)
	}
	return appendOutbox(ctx, tx, "task", task.ID, op, task, task.UpdatedAt)
}

func cascadeAttachmentDelete(ctx context.Context, tx *sql.Tx, tasks []core.Task, at time.Time, deviceID string) error {
	for _, task := range tasks {
		ids, err := attachmentIDs(ctx, tx, `SELECT id FROM attachment WHERE task_id = ? AND deleted = 0`, task.ID)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if _, err := tx.ExecContext(ctx,
				`UPDATE attachment SET deleted = 1, deleted_at = ?, updated_at = ?, updated_by_device_id = ? WHERE id = ?`,
				formatTime(at), formatTime(at), deviceID, id,
			); err != nil {
				return fmt.Errorf("store: delete attachment %s: %w", id, err)
			}
			if err := appendOutbox(ctx, tx, "attachment", id, core.OpDelete, map[string]any{"id": id, "task_id": task.ID, "deleted_at": formatTime(at)}, at); err != nil {
				return err
			}
		}
	}
	return nil
}

func cascadeAttachmentRestore(ctx context.Context, tx *sql.Tx, tasks []core.Task, cascadeDeletedAt, at time.Time, deviceID string) error {
	for _, task := range tasks {
		ids, err := attachmentIDs(ctx, tx,
			`SELECT id FROM attachment WHERE task_id = ? AND deleted = 1 AND deleted_at = ?`,
			task.ID, formatTime(cascadeDeletedAt))
		if err != nil {
			return err
		}
		for _, id := range ids {
			if _, err := tx.ExecContext(ctx,
				`UPDATE attachment SET deleted = 0, deleted_at = NULL, updated_at = ?, updated_by_device_id = ? WHERE id = ?`,
				formatTime(at), deviceID, id,
			); err != nil {
				return fmt.Errorf("store: restore attachment %s: %w", id, err)
			}
			if err := appendOutbox(ctx, tx, "attachment", id, core.OpRestore, map[string]any{"id": id, "task_id": task.ID}, at); err != nil {
				return err
			}
		}
	}
	return nil
}

func attachmentIDs(ctx context.Context, tx *sql.Tx, query string, args ...any) ([]string, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("store: query attachments: %w", err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("store: scan attachment id: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate attachments: %w", err)
	}
	return ids, nil
}

func scanProjects(rows *sql.Rows) ([]core.Project, error) {
	var projects []core.Project
	for rows.Next() {
		project, err := scanProject(rows.Scan)
		if err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate projects: %w", err)
	}
	return projects, nil
}

func scanProject(scan func(dest ...any) error) (core.Project, error) {
	var (
		p           core.Project
		goalID      sql.NullString
		deadline    sql.NullString
		completedAt sql.NullString
		archivedAt  sql.NullString
		deletedAt   sql.NullString
		createdAt   string
		updatedAt   string
		deleted     int
	)
	if err := scan(
		&p.ID, &p.Title, &p.Notes, &goalID, &deadline, &completedAt,
		&archivedAt, &createdAt, &updatedAt, &p.UpdatedByDeviceID, &deleted, &deletedAt,
	); err != nil {
		return core.Project{}, fmt.Errorf("store: scan project: %w", err)
	}
	p.GoalID = goalID.String
	p.Deadline = deadline.String
	p.Deleted = deleted != 0

	var err error
	if p.CreatedAt, err = parseTime(createdAt); err != nil {
		return core.Project{}, err
	}
	if p.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return core.Project{}, err
	}
	if p.CompletedAt, err = parseNullTime(completedAt); err != nil {
		return core.Project{}, err
	}
	if p.ArchivedAt, err = parseNullTime(archivedAt); err != nil {
		return core.Project{}, err
	}
	if p.DeletedAt, err = parseNullTime(deletedAt); err != nil {
		return core.Project{}, err
	}
	return p, nil
}

func projectArgs(p core.Project) []any {
	return []any{
		p.ID, p.Title, p.Notes,
		nullString(p.GoalID), nullString(p.Deadline), nullTime(p.CompletedAt),
		nullTime(p.ArchivedAt),
		formatTime(p.CreatedAt), formatTime(p.UpdatedAt), p.UpdatedByDeviceID,
		boolInt(p.Deleted), nullTime(p.DeletedAt),
	}
}
