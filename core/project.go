package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"todo/internal/uuid"
)

// Project is a body of work with an end but no fixed completion time. Its
// Tasks show under it instead of in Inbox; the user decides when it is
// complete.
type Project struct {
	ID                string
	Title             string
	Notes             string
	GoalID            string
	Deadline          string
	CompletedAt       *time.Time
	ArchivedAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
	UpdatedByDeviceID string
	Deleted           bool
	DeletedAt         *time.Time
}

// Equal reports whether two Projects hold the same field values.
func (p Project) Equal(other Project) bool {
	return p.ID == other.ID &&
		p.Title == other.Title &&
		p.Notes == other.Notes &&
		p.GoalID == other.GoalID &&
		p.Deadline == other.Deadline &&
		p.CreatedAt.Equal(other.CreatedAt) &&
		p.UpdatedAt.Equal(other.UpdatedAt) &&
		p.UpdatedByDeviceID == other.UpdatedByDeviceID &&
		p.Deleted == other.Deleted &&
		equalTimePtr(p.CompletedAt, other.CompletedAt) &&
		equalTimePtr(p.ArchivedAt, other.ArchivedAt) &&
		equalTimePtr(p.DeletedAt, other.DeletedAt)
}

// NewProject is the input for creating a Project. GoalID optionally assigns
// the Project to a Goal.
type NewProject struct {
	Title    string
	Notes    string
	GoalID   string
	Deadline string
}

// ProjectPatch describes the fields of a Project to change. Nil fields stay
// as they are. A Deadline pointing at the empty string clears it; GoalID
// pointing at the empty string removes the Project from its Goal.
type ProjectPatch struct {
	Title    *string
	Notes    *string
	GoalID   *string
	Deadline *string
}

// CreateProject creates a Project. The title is trimmed and must not be
// empty; the optional Deadline is a local calendar day as YYYY-MM-DD.
func (s *Service) CreateProject(ctx context.Context, in NewProject) (Project, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return Project{}, fmt.Errorf("core: create project: %w", ErrEmptyTitle)
	}
	deadline, err := normalizeDate(in.Deadline)
	if err != nil {
		return Project{}, fmt.Errorf("core: create project: %w", err)
	}
	goalID, err := s.resolveGoal(ctx, in.GoalID)
	if err != nil {
		return Project{}, fmt.Errorf("core: create project: %w", err)
	}
	now := s.nowUTC()
	project := Project{
		ID:                uuid.New(),
		Title:             title,
		Notes:             in.Notes,
		GoalID:            goalID,
		Deadline:          deadline,
		CreatedAt:         now,
		UpdatedAt:         now,
		UpdatedByDeviceID: s.deviceID,
	}
	if err := s.store.CreateProject(ctx, project); err != nil {
		return Project{}, fmt.Errorf("core: create project: %w", err)
	}
	return project, nil
}

// changeProject loads a Project, applies change and persists it. If change
// reports no modification, nothing is written.
func (s *Service) changeProject(ctx context.Context, id string, op OutboxOp, change func(project *Project, now time.Time) bool) (Project, error) {
	project, err := s.store.GetProject(ctx, id)
	if err != nil {
		return Project{}, fmt.Errorf("core: %s project: %w", op, err)
	}
	now := s.nowUTC()
	if !change(&project, now) {
		return project, nil
	}
	project.UpdatedAt = now
	project.UpdatedByDeviceID = s.deviceID
	if err := s.store.UpdateProject(ctx, project, op); err != nil {
		return Project{}, fmt.Errorf("core: %s project: %w", op, err)
	}
	return project, nil
}

// UpdateProject edits a Project's title, notes and/or Deadline. A title that
// is empty or only whitespace is refused with ErrEmptyTitle; an invalid
// Deadline is refused with ErrInvalidDate.
func (s *Service) UpdateProject(ctx context.Context, id string, patch ProjectPatch) (Project, error) {
	if patch.Title != nil {
		title := strings.TrimSpace(*patch.Title)
		if title == "" {
			return Project{}, fmt.Errorf("core: update project: %w", ErrEmptyTitle)
		}
		patch.Title = &title
	}
	if patch.Deadline != nil {
		deadline, err := normalizeDate(*patch.Deadline)
		if err != nil {
			return Project{}, fmt.Errorf("core: update project: %w", err)
		}
		patch.Deadline = &deadline
	}
	if patch.GoalID != nil {
		goalID, err := s.resolveGoal(ctx, *patch.GoalID)
		if err != nil {
			return Project{}, fmt.Errorf("core: update project: %w", err)
		}
		patch.GoalID = &goalID
	}
	return s.changeProject(ctx, id, OpUpdate, func(project *Project, _ time.Time) bool {
		if patch.Title != nil {
			project.Title = *patch.Title
		}
		if patch.Notes != nil {
			project.Notes = *patch.Notes
		}
		if patch.GoalID != nil {
			project.GoalID = *patch.GoalID
		}
		if patch.Deadline != nil {
			project.Deadline = *patch.Deadline
		}
		return true
	})
}

// CompleteProject marks a Project complete by hand. An already completed
// Project is left as it is.
func (s *Service) CompleteProject(ctx context.Context, id string) (Project, error) {
	return s.changeProject(ctx, id, OpComplete, func(project *Project, now time.Time) bool {
		if project.CompletedAt != nil {
			return false
		}
		project.CompletedAt = &now
		return true
	})
}

// ArchiveProject archives a Project, taking it out of the sidebar's active
// and completed groups without deleting it. An already archived Project is
// left as it is.
func (s *Service) ArchiveProject(ctx context.Context, id string) (Project, error) {
	return s.changeProject(ctx, id, OpUpdate, func(project *Project, now time.Time) bool {
		if project.ArchivedAt != nil {
			return false
		}
		project.ArchivedAt = &now
		return true
	})
}

// DeleteProject soft-deletes a Project together with every live Task in its
// tree, Subtasks included, and their Attachments. Tasks deleted earlier on
// their own keep their original deletion time and are not restored with the
// Project.
func (s *Service) DeleteProject(ctx context.Context, id string) (Project, error) {
	project, err := s.store.GetProject(ctx, id)
	if err != nil {
		return Project{}, fmt.Errorf("core: delete project: %w", err)
	}
	if project.Deleted {
		return project, nil
	}
	tasks, err := s.store.ProjectTasks(ctx, id, false)
	if err != nil {
		return Project{}, fmt.Errorf("core: delete project: %w", err)
	}
	now := s.nowUTC()
	project.Deleted = true
	project.DeletedAt = &now
	project.UpdatedAt = now
	project.UpdatedByDeviceID = s.deviceID
	for i := range tasks {
		tasks[i].Deleted = true
		tasks[i].DeletedAt = &now
		tasks[i].UpdatedAt = now
		tasks[i].UpdatedByDeviceID = s.deviceID
	}
	if err := s.store.DeleteProjectCascade(ctx, project, tasks); err != nil {
		return Project{}, fmt.Errorf("core: delete project: %w", err)
	}
	return project, nil
}

// RestoreProject restores a soft-deleted Project and the Tasks and
// Attachments that were deleted with it. Restoring a live Project changes
// nothing.
func (s *Service) RestoreProject(ctx context.Context, id string) (Project, error) {
	project, err := s.store.GetProject(ctx, id)
	if err != nil {
		return Project{}, fmt.Errorf("core: restore project: %w", err)
	}
	if !project.Deleted {
		return project, nil
	}
	if project.DeletedAt == nil {
		return Project{}, fmt.Errorf("core: restore project %s: deleted without deletion time", id)
	}
	cascadeAt := *project.DeletedAt
	tasks, err := s.store.ProjectTasks(ctx, id, true)
	if err != nil {
		return Project{}, fmt.Errorf("core: restore project: %w", err)
	}
	now := s.nowUTC()
	restored := make([]Task, 0, len(tasks))
	for _, task := range tasks {
		if !task.Deleted || task.DeletedAt == nil || !task.DeletedAt.Equal(cascadeAt) {
			continue
		}
		task.Deleted = false
		task.DeletedAt = nil
		task.UpdatedAt = now
		task.UpdatedByDeviceID = s.deviceID
		restored = append(restored, task)
	}
	project.Deleted = false
	project.DeletedAt = nil
	project.UpdatedAt = now
	project.UpdatedByDeviceID = s.deviceID
	if err := s.store.RestoreProjectCascade(ctx, project, restored, cascadeAt); err != nil {
		return Project{}, fmt.Errorf("core: restore project: %w", err)
	}
	return project, nil
}

// PurgeProject permanently deletes a Project, every Task in its tree and their
// Attachment records from the Trash. It is refused until the Project has spent
// at least 30 days in the Trash. After the records are gone, blobs no longer
// referenced by any Attachment are deleted.
func (s *Service) PurgeProject(ctx context.Context, id string) error {
	project, err := s.store.GetProject(ctx, id)
	if err != nil {
		return fmt.Errorf("core: purge project: %w", err)
	}
	if !project.Deleted || project.DeletedAt == nil {
		return fmt.Errorf("core: purge project %s: %w", id, ErrNotInTrash)
	}
	now := s.nowUTC()
	if now.Before(project.DeletedAt.Add(trashRetention)) {
		return fmt.Errorf("core: purge project %s: %w", id, ErrPurgeTooEarly)
	}
	tasks, err := s.store.ProjectTasks(ctx, id, true)
	if err != nil {
		return fmt.Errorf("core: purge project: %w", err)
	}
	attachments, err := s.taskAttachmentsAll(ctx, tasks)
	if err != nil {
		return fmt.Errorf("core: purge project: %w", err)
	}
	project.UpdatedAt = now
	project.UpdatedByDeviceID = s.deviceID
	for i := range tasks {
		tasks[i].UpdatedAt = now
		tasks[i].UpdatedByDeviceID = s.deviceID
	}
	for i := range attachments {
		attachments[i].UpdatedAt = now
		attachments[i].UpdatedByDeviceID = s.deviceID
	}
	if err := s.store.PurgeProject(ctx, project, tasks, attachments); err != nil {
		return fmt.Errorf("core: purge project: %w", err)
	}
	if err := s.purgeBlobs(ctx, attachments); err != nil {
		return fmt.Errorf("core: purge project: %w", err)
	}
	return nil
}

// Projects lists live, non-archived Projects, oldest first. Completed
// Projects stay in the list so the sidebar can group them under "已完成".
func (s *Service) Projects(ctx context.Context) ([]Project, error) {
	projects, err := s.store.Projects(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("core: list projects: %w", err)
	}
	return projects, nil
}

// TrashProjects lists soft-deleted Projects, most recently deleted first.
func (s *Service) TrashProjects(ctx context.Context) ([]Project, error) {
	projects, err := s.store.TrashProjects(ctx)
	if err != nil {
		return nil, fmt.Errorf("core: list trash projects: %w", err)
	}
	return projects, nil
}

// ProjectTasks lists every live Task in a Project's tree, completed ones
// included, in Order within each parent. Tasks under a deleted Project are
// gone with it and yield nothing here.
func (s *Service) ProjectTasks(ctx context.Context, projectID string) ([]Task, error) {
	project, err := s.store.GetProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("core: list project tasks: %w", err)
	}
	if project.Deleted {
		return nil, nil
	}
	tasks, err := s.store.ProjectTasks(ctx, projectID, false)
	if err != nil {
		return nil, fmt.Errorf("core: list project tasks: %w", err)
	}
	return tasks, nil
}

// ProjectCanComplete reports whether every live Task in a Project's tree is
// complete and there is at least one. It is the fact the UI turns into the
// "是否把项目标为完成？" prompt; it does not complete the Project itself. A
// completed, archived or deleted Project cannot be prompted.
func (s *Service) ProjectCanComplete(ctx context.Context, projectID string) (bool, error) {
	project, err := s.store.GetProject(ctx, projectID)
	if err != nil {
		return false, fmt.Errorf("core: project can complete: %w", err)
	}
	if project.Deleted || project.CompletedAt != nil || project.ArchivedAt != nil {
		return false, nil
	}
	tasks, err := s.store.ProjectTasks(ctx, projectID, false)
	if err != nil {
		return false, fmt.Errorf("core: project can complete: %w", err)
	}
	if len(tasks) == 0 {
		return false, nil
	}
	for _, task := range tasks {
		if task.CompletedAt == nil {
			return false, nil
		}
	}
	return true, nil
}

// ProjectDeadlineOverdue reports whether an unfinished, live Project's
// Deadline is before today.
func (s *Service) ProjectDeadlineOverdue(project Project) bool {
	if project.Deleted || project.CompletedAt != nil {
		return false
	}
	return project.Deadline != "" && project.Deadline < s.today()
}

// ProjectForTask finds the Project a Task belongs to, directly or through
// its parent Tasks. A Task outside any Project reports false.
func (s *Service) ProjectForTask(ctx context.Context, taskID string) (Project, bool, error) {
	task, err := s.store.GetTask(ctx, taskID)
	if err != nil {
		return Project{}, false, fmt.Errorf("core: project of task: %w", err)
	}
	seen := map[string]bool{task.ID: true}
	current := task
	for {
		if current.ParentType == "" || current.ParentID == "" {
			return Project{}, false, nil
		}
		switch current.ParentType {
		case ParentProject:
			project, err := s.store.GetProject(ctx, current.ParentID)
			if errors.Is(err, ErrNotFound) {
				return Project{}, false, nil
			}
			if err != nil {
				return Project{}, false, fmt.Errorf("core: project of task: %w", err)
			}
			return project, true, nil
		case ParentTask:
			if seen[current.ParentID] {
				return Project{}, false, nil
			}
			parent, err := s.store.GetTask(ctx, current.ParentID)
			if errors.Is(err, ErrNotFound) {
				return Project{}, false, nil
			}
			if err != nil {
				return Project{}, false, fmt.Errorf("core: project of task: %w", err)
			}
			seen[parent.ID] = true
			current = parent
		default:
			return Project{}, false, nil
		}
	}
}
