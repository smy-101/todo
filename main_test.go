package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"todo/internal/datadir"
)

func TestParseFlagsLeavesANormalStartAlone(t *testing.T) {
	for _, tc := range []struct {
		name        string
		args        []string
		wantN       int
		wantDir     string
		wantSeeding bool
	}{
		{"no arguments", nil, 0, "", false},
		{"a file opened with the app", []string{`C:\Users\me\notes.txt`}, 0, "", false},
		{"an unknown flag", []string{"-bogus"}, 0, "", false},
		{"help", []string{"-h"}, 0, "", false},
		{"seed", []string{"-seed", "10000"}, 10000, "", true},
		{"seed with a directory", []string{"-seed", "100", "-seed-dir", `D:\scratch\todo`}, 100, `D:\scratch\todo`, true},
		{"a negative count is refused, not ignored", []string{"-seed", "-5"}, -5, "", true},
	} {
		gotN, gotDir, gotSeeding := parseFlags(tc.args)
		if gotN != tc.wantN || gotDir != tc.wantDir || gotSeeding != tc.wantSeeding {
			t.Errorf("%s: parseFlags(%q) = %d, %q, %v; want %d, %q, %v",
				tc.name, tc.args, gotN, gotDir, gotSeeding, tc.wantN, tc.wantDir, tc.wantSeeding)
		}
	}
}

// TestSeedRunEndsWithoutOpeningTheWindow runs main with -seed in a child
// process, as `todo -seed 5 -seed-dir <dir>` does, and checks that the
// process ends by itself with the Tasks in place: once the seed is done,
// nothing of the window start (store on the real data directory, login
// item, window, tray icon, hotkey) runs.
func TestSeedRunEndsWithoutOpeningTheWindow(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "data")
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestSeedRunHelper$", "-test.v")
	// The data directory the window start would use is pointed at the temp
	// dir too, so should the seed ever fall through to it, the test fails
	// without touching the real data.
	cmd.Env = append(os.Environ(),
		"TODO_TEST_SEED_DIR="+dataDir,
		"XDG_CACHE_HOME="+filepath.Join(dataDir, "..", "cache"),
		"LOCALAPPDATA="+filepath.Join(dataDir, "..", "cache"),
	)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("todo -seed did not end within 60 s (the window start ran after the seed); output:\n%s", out)
	}
	if err != nil {
		t.Fatalf("todo -seed ended with %v; output:\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(dataDir, "todo.db")); err != nil {
		t.Errorf("todo.db in the seed directory: %v", err)
	}
	if !strings.Contains(string(out), "创建 5 个任务") {
		t.Errorf("seed output does not say what it wrote; output:\n%s", out)
	}
}

// TestSeedRunHelper is the child TestSeedRunEndsWithoutOpeningTheWindow
// starts: it runs main with the seed arguments and, when main returns,
// ends well.
func TestSeedRunHelper(t *testing.T) {
	dir := os.Getenv("TODO_TEST_SEED_DIR")
	if dir == "" {
		t.Skip("helper process of TestSeedRunEndsWithoutOpeningTheWindow")
	}
	os.Args = []string{"todo", "-seed", "5", "-seed-dir", dir}
	main()
}

// TestDataDirFollowsTheDirectoryTheUserChose: the app opens its data in the
// directory remembered for it, and in the default one until one is.
func TestDataDirFollowsTheDirectoryTheUserChose(t *testing.T) {
	base := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", base)
	t.Setenv("LOCALAPPDATA", base)

	defaultDir, err := dataDir()
	if err != nil || defaultDir != filepath.Join(base, "todo") {
		t.Fatalf("dataDir() = %q, %v; want the default %q", defaultDir, err, filepath.Join(base, "todo"))
	}
	moved := filepath.Join(t.TempDir(), "moved")
	if err := datadir.Remember(moved); err != nil {
		t.Fatalf("remember %s: %v", moved, err)
	}
	if got, err := dataDir(); err != nil || got != moved {
		t.Errorf("dataDir() after the change = %q, %v; want %q", got, err, moved)
	}
}
