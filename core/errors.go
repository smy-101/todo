package core

import "errors"

var (
	// ErrNotFound reports that the requested entity does not exist.
	ErrNotFound = errors.New("core: not found")
	// ErrNotInTrash reports that a permanent delete was attempted on an entity
	// that is not in the Trash.
	ErrNotInTrash = errors.New("core: not in trash")
	// ErrPurgeTooEarly reports that an entity has not spent 30 days in the
	// Trash yet and cannot be permanently deleted.
	ErrPurgeTooEarly = errors.New("core: cannot purge before 30 days in trash")
	// ErrEmptyTitle reports that a Task title is empty or only whitespace.
	ErrEmptyTitle = errors.New("core: task title is empty")
	// ErrInvalidDate reports that a date is not a local calendar day written
	// as YYYY-MM-DD.
	ErrInvalidDate = errors.New("core: date is not YYYY-MM-DD")
)
