package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"todo/core"
)

const attachmentColumns = `id, task_id, sha256, size_bytes, mime_type, original_name,
	mode, source_path, created_at, updated_at, updated_by_device_id, deleted, deleted_at`

// CreateAttachment inserts an Attachment row and records the write in the
// outbox.
func (s *Store) CreateAttachment(ctx context.Context, attachment core.Attachment) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin create attachment: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO attachment (`+attachmentColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		attachmentArgs(attachment)...,
	); err != nil {
		return fmt.Errorf("store: create attachment: %w", err)
	}
	if err := appendOutbox(ctx, tx, "attachment", attachment.ID, core.OpCreate, attachment, attachment.UpdatedAt); err != nil {
		return err
	}
	return tx.Commit()
}

// GetAttachment returns the Attachment with the given id, deleted or not.
func (s *Store) GetAttachment(ctx context.Context, id string) (core.Attachment, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+attachmentColumns+` FROM attachment WHERE id = ?`, id)
	attachment, err := scanAttachment(row.Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return core.Attachment{}, fmt.Errorf("attachment %s: %w", id, core.ErrNotFound)
	}
	if err != nil {
		return core.Attachment{}, err
	}
	return attachment, nil
}

// UpdateAttachment rewrites an existing Attachment row and records the write
// in the outbox under op.
func (s *Store) UpdateAttachment(ctx context.Context, attachment core.Attachment, op core.OutboxOp) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin %s attachment: %w", op, err)
	}
	defer tx.Rollback()

	if err := updateAttachmentTx(ctx, tx, attachment, op); err != nil {
		return err
	}
	return tx.Commit()
}

// TaskAttachments returns the Attachments of one Task in creation order.
// Deleted Attachments are left out unless includeDeleted asks for them.
func (s *Store) TaskAttachments(ctx context.Context, taskID string, includeDeleted bool) ([]core.Attachment, error) {
	query := `SELECT ` + attachmentColumns + ` FROM attachment WHERE task_id = ?`
	if !includeDeleted {
		query += ` AND deleted = 0`
	}
	query += ` ORDER BY created_at, id`
	rows, err := s.db.QueryContext(ctx, query, taskID)
	if err != nil {
		return nil, fmt.Errorf("store: query attachments: %w", err)
	}
	defer rows.Close()
	return scanAttachments(rows)
}

// AttachmentNamesForTasks returns the OriginalName of every live Attachment on
// the named Tasks, keyed by Task id, in creation order. Tasks without live
// Attachments are absent from the map.
func (s *Store) AttachmentNamesForTasks(ctx context.Context, taskIDs []string) (map[string][]string, error) {
	names := make(map[string][]string)
	if len(taskIDs) == 0 {
		return names, nil
	}
	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(taskIDs)), ",")
	args := make([]any, len(taskIDs))
	for i, id := range taskIDs {
		args[i] = id
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT task_id, original_name FROM attachment
		 WHERE deleted = 0 AND task_id IN (`+placeholders+`)
		 ORDER BY task_id, created_at, id`, args...)
	if err != nil {
		return nil, fmt.Errorf("store: query attachment names: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var taskID, name string
		if err := rows.Scan(&taskID, &name); err != nil {
			return nil, fmt.Errorf("store: scan attachment name: %w", err)
		}
		names[taskID] = append(names[taskID], name)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate attachment names: %w", err)
	}
	return names, nil
}

// CountAttachmentsBySHA counts every Attachment record that still references
// a blob, deleted ones included: a Task in the Trash can still be restored.
func (s *Store) CountAttachmentsBySHA(ctx context.Context, sha256 string) (int, error) {
	var count int
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM attachment WHERE sha256 = ?`, sha256,
	).Scan(&count); err != nil {
		return 0, fmt.Errorf("store: count attachments for %s: %w", sha256, err)
	}
	return count, nil
}

// DeleteTaskCascade soft-deletes a Task and its Attachments in one
// transaction, recording each write in the outbox.
func (s *Store) DeleteTaskCascade(ctx context.Context, task core.Task, attachments []core.Attachment) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin delete task: %w", err)
	}
	defer tx.Rollback()

	if err := updateTaskTx(ctx, tx, task, core.OpDelete); err != nil {
		return err
	}
	for _, attachment := range attachments {
		if err := updateAttachmentTx(ctx, tx, attachment, core.OpDelete); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// RestoreTaskCascade restores a Task and the Attachments deleted with it in
// one transaction.
func (s *Store) RestoreTaskCascade(ctx context.Context, task core.Task, attachments []core.Attachment) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: begin restore task: %w", err)
	}
	defer tx.Rollback()

	if err := updateTaskTx(ctx, tx, task, core.OpRestore); err != nil {
		return err
	}
	for _, attachment := range attachments {
		if err := updateAttachmentTx(ctx, tx, attachment, core.OpRestore); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func updateAttachmentTx(ctx context.Context, tx *sql.Tx, attachment core.Attachment, op core.OutboxOp) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE attachment SET
		   task_id = ?, sha256 = ?, size_bytes = ?, mime_type = ?,
		   original_name = ?, mode = ?, source_path = ?,
		   updated_at = ?, updated_by_device_id = ?, deleted = ?, deleted_at = ?
		 WHERE id = ?`,
		attachment.TaskID, attachment.SHA256, attachment.SizeBytes,
		attachment.MIMEType, attachment.OriginalName, string(attachment.Mode),
		nullString(attachment.SourcePath),
		formatTime(attachment.UpdatedAt), attachment.UpdatedByDeviceID,
		boolInt(attachment.Deleted), nullTime(attachment.DeletedAt),
		attachment.ID,
	)
	if err != nil {
		return fmt.Errorf("store: %s attachment: %w", op, err)
	}
	if affected, err := res.RowsAffected(); err != nil {
		return fmt.Errorf("store: %s attachment rows: %w", op, err)
	} else if affected == 0 {
		return fmt.Errorf("attachment %s: %w", attachment.ID, core.ErrNotFound)
	}
	return appendOutbox(ctx, tx, "attachment", attachment.ID, op, attachment, attachment.UpdatedAt)
}

func scanAttachments(rows *sql.Rows) ([]core.Attachment, error) {
	var attachments []core.Attachment
	for rows.Next() {
		attachment, err := scanAttachment(rows.Scan)
		if err != nil {
			return nil, err
		}
		attachments = append(attachments, attachment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate attachments: %w", err)
	}
	return attachments, nil
}

func scanAttachment(scan func(dest ...any) error) (core.Attachment, error) {
	var (
		a          core.Attachment
		sourcePath sql.NullString
		deletedAt  sql.NullString
		createdAt  string
		updatedAt  string
		mode       string
		deleted    int
	)
	if err := scan(
		&a.ID, &a.TaskID, &a.SHA256, &a.SizeBytes, &a.MIMEType, &a.OriginalName,
		&mode, &sourcePath, &createdAt, &updatedAt, &a.UpdatedByDeviceID, &deleted, &deletedAt,
	); err != nil {
		return core.Attachment{}, fmt.Errorf("store: scan attachment: %w", err)
	}
	a.Mode = core.AttachmentMode(mode)
	a.SourcePath = sourcePath.String
	a.Deleted = deleted != 0

	var err error
	if a.CreatedAt, err = parseTime(createdAt); err != nil {
		return core.Attachment{}, err
	}
	if a.UpdatedAt, err = parseTime(updatedAt); err != nil {
		return core.Attachment{}, err
	}
	if a.DeletedAt, err = parseNullTime(deletedAt); err != nil {
		return core.Attachment{}, err
	}
	return a, nil
}

func attachmentArgs(a core.Attachment) []any {
	return []any{
		a.ID, a.TaskID, a.SHA256, a.SizeBytes, a.MIMEType, a.OriginalName,
		string(a.Mode), nullString(a.SourcePath),
		formatTime(a.CreatedAt), formatTime(a.UpdatedAt), a.UpdatedByDeviceID,
		boolInt(a.Deleted), nullTime(a.DeletedAt),
	}
}
