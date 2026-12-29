package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"todo/core"
)

// purgeAttachmentsTx permanently deletes Attachment rows and records each
// write in the outbox.
func purgeAttachmentsTx(ctx context.Context, tx *sql.Tx, attachments []core.Attachment, at time.Time) error {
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
		if err := appendOutbox(ctx, tx, "attachment", attachment.ID, core.OpPurge, attachment, at); err != nil {
			return err
		}
	}
	return nil
}

// purgeTasksTx permanently deletes Task rows and records each write in the
// outbox.
func purgeTasksTx(ctx context.Context, tx *sql.Tx, tasks []core.Task, at time.Time) error {
	for _, task := range tasks {
		res, err := tx.ExecContext(ctx, `DELETE FROM task WHERE id = ?`, task.ID)
		if err != nil {
			return fmt.Errorf("store: purge task: %w", err)
		}
		if affected, err := res.RowsAffected(); err != nil {
			return fmt.Errorf("store: purge task rows: %w", err)
		} else if affected == 0 {
			return fmt.Errorf("task %s: %w", task.ID, core.ErrNotFound)
		}
		if err := appendOutbox(ctx, tx, "task", task.ID, core.OpPurge, task, at); err != nil {
			return err
		}
	}
	return nil
}

// purgeProjectsTx permanently deletes Project rows and records each write in
// the outbox.
func purgeProjectsTx(ctx context.Context, tx *sql.Tx, projects []core.Project, at time.Time) error {
	for _, project := range projects {
		res, err := tx.ExecContext(ctx, `DELETE FROM project WHERE id = ?`, project.ID)
		if err != nil {
			return fmt.Errorf("store: purge project: %w", err)
		}
		if affected, err := res.RowsAffected(); err != nil {
			return fmt.Errorf("store: purge project rows: %w", err)
		} else if affected == 0 {
			return fmt.Errorf("project %s: %w", project.ID, core.ErrNotFound)
		}
		if err := appendOutbox(ctx, tx, "project", project.ID, core.OpPurge, project, at); err != nil {
			return err
		}
	}
	return nil
}

// purgeGoalLogsTx permanently deletes Goal Log rows and records each write in
// the outbox.
func purgeGoalLogsTx(ctx context.Context, tx *sql.Tx, logs []core.GoalLog, at time.Time) error {
	for _, log := range logs {
		res, err := tx.ExecContext(ctx, `DELETE FROM goal_log WHERE id = ?`, log.ID)
		if err != nil {
			return fmt.Errorf("store: purge goal log: %w", err)
		}
		if affected, err := res.RowsAffected(); err != nil {
			return fmt.Errorf("store: purge goal log rows: %w", err)
		} else if affected == 0 {
			return fmt.Errorf("goal log %s: %w", log.ID, core.ErrNotFound)
		}
		if err := appendOutbox(ctx, tx, "goal_log", log.ID, core.OpPurge, log, at); err != nil {
			return err
		}
	}
	return nil
}
