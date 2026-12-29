package platform

import "errors"

// ErrAutostartUnsupported reports that this platform cannot make the app
// launch at login: only Windows can in v1.
var ErrAutostartUnsupported = errors.New("platform: autostart is not supported on this system")

// Autostart makes the app launch at login, or not. Setting a state the app
// is already in is harmless: enabling rewrites the login item with the
// current executable's path, and disabling an app that is not among the
// login items does nothing.
type Autostart interface {
	SetEnabled(enabled bool) error
}

// autostartValueName names the app's login item.
const autostartValueName = "Todo"

// runCommand is the command a login item runs the app with: the executable's
// path in quotes, so a path with spaces stays one argument.
func runCommand(exePath string) string {
	return `"` + exePath + `"`
}
