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
	// ErrEmptyTitle reports that a Task or Project title is empty or only
	// whitespace.
	ErrEmptyTitle = errors.New("core: title is empty")
	// ErrInvalidDate reports that a date is not a local calendar day written
	// as YYYY-MM-DD.
	ErrInvalidDate = errors.New("core: date is not YYYY-MM-DD")
	// ErrInvalidParent reports that a Task parent is malformed or does not
	// exist.
	ErrInvalidParent = errors.New("core: invalid task parent")
	// ErrCycle reports that a Task would become its own ancestor.
	ErrCycle = errors.New("core: task cannot be moved under its own descendant")
	// ErrInvalidOrder reports that a reorder names a Task that is not a
	// sibling under the given parent, or names one twice.
	ErrInvalidOrder = errors.New("core: invalid task order")
	// ErrInvalidRepeatRule reports that a Repeat Rule is not a supported
	// RRULE: daily, every N days, weekly on chosen weekdays, or monthly on a
	// day of the month.
	ErrInvalidRepeatRule = errors.New("core: invalid repeat rule")
	// ErrInvalidWeekStart reports that a week-start setting is not one of
	// the supported days (Monday, Sunday or Saturday).
	ErrInvalidWeekStart = errors.New("core: invalid week start")
	// ErrInvalidRolloverPeriod reports that a Rollover names neither This
	// Week nor This Month.
	ErrInvalidRolloverPeriod = errors.New("core: invalid rollover period")
	// ErrInvalidGlobalHotkey reports that a global hotkey setting is empty.
	ErrInvalidGlobalHotkey = errors.New("core: invalid global hotkey")
	// ErrAttachmentMissing reports that an Attachment's file is not on disk:
	// a linked Attachment's original file, or an embedded blob.
	ErrAttachmentMissing = errors.New("core: attachment file is missing")
	// ErrAttachmentTooLarge reports that an Attachment is over 50 MB and was
	// not confirmed with ConfirmLarge.
	ErrAttachmentTooLarge = errors.New("core: attachment exceeds 50 MB")
	// ErrInvalidAttachmentMode reports that an Attachment mode is neither
	// embedded nor linked.
	ErrInvalidAttachmentMode = errors.New("core: invalid attachment mode")
	// ErrAttachmentNotImage reports that a thumbnail was requested for an
	// Attachment that is not an image.
	ErrAttachmentNotImage = errors.New("core: attachment is not an image")
	// ErrAttachmentPathRequired reports that adding a file Attachment named no
	// path and supplied no data.
	ErrAttachmentPathRequired = errors.New("core: attachment path is required")
	// ErrAttachmentNotFile reports that an Attachment path names a directory
	// or another non-file entry.
	ErrAttachmentNotFile = errors.New("core: attachment path is not a file")
	// ErrAttachmentDirMissing reports that an Attachment operation needed the
	// attachments directory, which the core was built without.
	ErrAttachmentDirMissing = errors.New("core: attachments directory is not configured")
)
