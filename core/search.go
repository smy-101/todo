package core

import (
	"context"
	"fmt"
	"strings"
)

// SearchTasks filters tasks to those matching query against their Title,
// Notes, or the OriginalName of any live Attachment on the Task. Matching is a
// case-insensitive substring match; leading and trailing whitespace in query is
// ignored, and an empty query matches every live Task. Returned Tasks keep their
// input order, and deleted Tasks never match.
func (s *Service) SearchTasks(ctx context.Context, tasks []Task, query string) ([]Task, error) {
	needle := strings.ToLower(strings.TrimSpace(query))
	if needle == "" {
		out := make([]Task, 0, len(tasks))
		for _, task := range tasks {
			if !task.Deleted {
				out = append(out, task)
			}
		}
		return out, nil
	}
	ids := make([]string, 0, len(tasks))
	for _, task := range tasks {
		if !task.Deleted {
			ids = append(ids, task.ID)
		}
	}
	namesByTask, err := s.store.AttachmentNamesForTasks(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("core: search tasks: %w", err)
	}
	out := make([]Task, 0, len(tasks))
	for _, task := range tasks {
		if task.Deleted {
			continue
		}
		if strings.Contains(strings.ToLower(task.Title), needle) ||
			strings.Contains(strings.ToLower(task.Notes), needle) ||
			attachmentNameMatches(namesByTask[task.ID], needle) {
			out = append(out, task)
		}
	}
	return out, nil
}

func attachmentNameMatches(names []string, needle string) bool {
	for _, name := range names {
		if strings.Contains(strings.ToLower(name), needle) {
			return true
		}
	}
	return false
}
