//go:build !windows

package platform

// unsupportedAutostart is the login-item manager of platforms v1 does not
// support autostart on: every change reports ErrAutostartUnsupported, so the
// app stays buildable and testable there.
type unsupportedAutostart struct{}

func (unsupportedAutostart) SetEnabled(bool) error { return ErrAutostartUnsupported }

// NewAutostart returns the login-item manager of this installation, which on
// platforms other than Windows reports ErrAutostartUnsupported.
func NewAutostart() Autostart { return unsupportedAutostart{} }
