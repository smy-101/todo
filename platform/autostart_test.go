package platform

import (
	"errors"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRunCommandQuotesTheExecutablePath(t *testing.T) {
	cases := []struct{ exePath, want string }{
		{`C:\Users\me\AppData\Local\Todo\todo.exe`, `"C:\Users\me\AppData\Local\Todo\todo.exe"`},
		{`C:\Users\My Name\AppData\Local\Todo\todo.exe`, `"C:\Users\My Name\AppData\Local\Todo\todo.exe"`},
		{filepath.Join("dir with space", "todo.exe"), `"` + filepath.Join("dir with space", "todo.exe") + `"`},
	}
	for _, c := range cases {
		// The login item is the bare quoted executable, so a path with spaces
		// stays one argument and Windows launches the app as a double-click does.
		if got := runCommand(c.exePath); got != c.want {
			t.Errorf("runCommand(%q) = %q, want %q", c.exePath, got, c.want)
		}
	}
	if autostartValueName != "Todo" {
		t.Errorf("autostart value name = %q, want Todo", autostartValueName)
	}
}

func TestAutostartOnOtherPlatformsReportsUnsupported(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows writes the real HKCU Run key; verified by hand in ticket 14")
	}
	autostart := NewAutostart()
	for _, enabled := range []bool{true, false} {
		if err := autostart.SetEnabled(enabled); !errors.Is(err, ErrAutostartUnsupported) {
			t.Errorf("SetEnabled(%v) err = %v, want ErrAutostartUnsupported", enabled, err)
		}
	}
}
