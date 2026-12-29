package core

import (
	"errors"
	"time"
)

// Deps are the dependencies the core takes from its caller instead of
// creating them itself.
type Deps struct {
	// Store persists entities; SQLite in production.
	Store Store
	// Now is the clock. "Today" and every timestamp come from here.
	Now func() time.Time
	// AttachmentsDir is the content-addressed directory embedded Attachments
	// live in. It is optional for tests that never touch Attachments; an
	// Attachment operation that needs it fails with ErrAttachmentDirMissing.
	AttachmentsDir string
}

// Service is the Core: the set of use cases the UI calls.
type Service struct {
	store          Store
	now            func() time.Time
	deviceID       string
	attachmentsDir string
	thumbs         *thumbnailCache
}

// New builds a Service over the given dependencies.
func New(deps Deps) (*Service, error) {
	if deps.Store == nil {
		return nil, errors.New("core: store is required")
	}
	if deps.Now == nil {
		return nil, errors.New("core: clock (Now) is required")
	}
	return &Service{
		store:          deps.Store,
		now:            deps.Now,
		deviceID:       deps.Store.DeviceID(),
		attachmentsDir: deps.AttachmentsDir,
		thumbs:         &thumbnailCache{data: map[string][]byte{}},
	}, nil
}

func (s *Service) nowUTC() time.Time {
	return s.now().UTC()
}
