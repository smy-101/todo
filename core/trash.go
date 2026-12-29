package core

import (
	"context"
	"fmt"
	"time"
)

// TrashGoals lists soft-deleted Goals, most recently deleted first.
func (s *Service) TrashGoals(ctx context.Context) ([]Goal, error) {
	goals, err := s.store.TrashGoals(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: list trash goals: %w", err)
	}
	return goals, nil
}

// CanPurge reports whether an entity deleted at deletedAt may be permanently
// deleted: it must be in the Trash and have spent at least 30 days there.
func (s *Service) CanPurge(deletedAt *time.Time) bool {
	if deletedAt == nil {
		return false
	}
	return !s.nowUTC().Before(deletedAt.Add(trashRetention))
}

// RestoreAllFromTrash restores every soft-deleted Goal, Project and Task back
// to where it was before deletion, with the same cascade semantics as the
// individual restore use cases. Restoring a Goal or Project first brings back
// the children deleted with it; anything individually deleted stays a separate
// restore.
func (s *Service) RestoreAllFromTrash(ctx context.Context) error {
	goals, err := s.store.TrashGoals(ctx)
	if err != nil {
		return fmt.Errorf("core: restore all from trash: %w", err)
	}
	for _, goal := range goals {
		if _, err := s.RestoreGoal(ctx, goal.ID); err != nil {
			return fmt.Errorf("core: restore all from trash: %w", err)
		}
	}
	projects, err := s.store.TrashProjects(ctx)
	if err != nil {
		return fmt.Errorf("core: restore all from trash: %w", err)
	}
	for _, project := range projects {
		if _, err := s.RestoreProject(ctx, project.ID); err != nil {
			return fmt.Errorf("core: restore all from trash: %w", err)
		}
	}
	tasks, err := s.store.TrashTasks(ctx)
	if err != nil {
		return fmt.Errorf("core: restore all from trash: %w", err)
	}
	for _, task := range tasks {
		if _, err := s.RestoreTask(ctx, task.ID); err != nil {
			return fmt.Errorf("core: restore all from trash: %w", err)
		}
	}
	return nil
}
