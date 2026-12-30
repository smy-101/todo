package datadir

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// isolate points the default directory at a temp dir of the test's, as the
// app's would be under the user's cache directory, and returns it.
func isolate(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", base)
	t.Setenv("LOCALAPPDATA", base)
	defaultDir, err := Default()
	if err != nil {
		t.Fatalf("default: %v", err)
	}
	return defaultDir
}

func TestCurrentIsTheDefaultUntilADirectoryIsRemembered(t *testing.T) {
	defaultDir := isolate(t)

	got, err := Current()
	if err != nil || got != defaultDir {
		t.Fatalf("Current() = %q, %v; want the default %q", got, err, defaultDir)
	}
	chosen, err := Chosen()
	if err != nil || chosen != "" {
		t.Errorf("Chosen() = %q, %v; want none", chosen, err)
	}

	moved := filepath.Join(t.TempDir(), "moved")
	if err := Remember(moved); err != nil {
		t.Fatalf("remember: %v", err)
	}
	// The pointer sits in the default directory, which is made for it.
	if _, err := os.Stat(filepath.Join(defaultDir, LocationFile)); err != nil {
		t.Errorf("the pointer file in the default directory: %v", err)
	}
	if got, err := Current(); err != nil || got != moved {
		t.Errorf("Current() = %q, %v; want the remembered %q", got, err, moved)
	}
	// Remembering another directory replaces the first, and the path is
	// cleaned.
	other := filepath.Join(t.TempDir(), "other", "..", "other")
	if err := Remember(other); err != nil {
		t.Fatalf("remember another: %v", err)
	}
	if want := filepath.Join(filepath.Dir(other), "other"); want != filepath.Clean(other) {
		t.Fatalf("test path: %q cleaned is %q", other, want)
	}
	if got, err := Current(); err != nil || got != filepath.Clean(other) {
		t.Errorf("Current() = %q, %v; want the last remembered %q", got, err, filepath.Clean(other))
	}

	if err := Forget(); err != nil {
		t.Fatalf("forget: %v", err)
	}
	if got, err := Current(); err != nil || got != defaultDir {
		t.Errorf("Current() after Forget = %q, %v; want the default again", got, err)
	}
	// Forgetting twice is fine.
	if err := Forget(); err != nil {
		t.Errorf("forget twice: %v", err)
	}
}

func TestARelativeDirectoryIsRefusedAndABrokenPointerFallsBack(t *testing.T) {
	defaultDir := isolate(t)

	if err := Remember("relative/path"); err == nil {
		t.Error("Remember accepted a relative path")
	}
	pointer := filepath.Join(defaultDir, LocationFile)
	if err := os.MkdirAll(defaultDir, 0o755); err != nil {
		t.Fatalf("make the default directory: %v", err)
	}
	for name, content := range map[string]string{
		"not json":           "D:\\todo",
		"relative directory": `{"dir": "todo"}`,
	} {
		if err := os.WriteFile(pointer, []byte(content), 0o644); err != nil {
			t.Fatalf("write the pointer: %v", err)
		}
		if _, err := Chosen(); err == nil {
			t.Errorf("%s: Chosen() accepted %q", name, content)
		}
		got, err := Current()
		if err != nil || got != defaultDir {
			t.Errorf("%s: Current() = %q, %v; want the default %q", name, got, err, defaultDir)
		}
	}
	// A pointer naming no directory is as good as none.
	if err := os.WriteFile(pointer, []byte(`{"dir": ""}`), 0o644); err != nil {
		t.Fatalf("write the pointer: %v", err)
	}
	if chosen, err := Chosen(); err != nil || chosen != "" {
		t.Errorf("Chosen() of an empty pointer = %q, %v; want none", chosen, err)
	}
	if err := os.Remove(pointer); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("remove the pointer: %v", err)
	}
}
