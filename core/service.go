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
}

// Service is the Core: the set of use cases the UI calls.
type Service struct {
	store    Store
	now      func() time.Time
	deviceID string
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
		store:    deps.Store,
		now:      deps.Now,
		deviceID: deps.Store.DeviceID(),
	}, nil
}

func (s *Service) nowUTC() time.Time {
	return s.now().UTC()
}
