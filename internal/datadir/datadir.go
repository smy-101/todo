// Package datadir says where the app keeps its data. The default is a
// directory under the user's cache directory (%LOCALAPPDATA%\todo on
// Windows), never in a folder a cloud drive may take over (ADR-0002). The
// user can move the data elsewhere (settings › 数据目录); the choice is kept
// in a small pointer file at the default location, since it has to be found
// before the data itself can be opened. Nothing here opens the data: it
// only names the directory.
package datadir

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
)

// LocationFile, under the default directory, names the data directory the
// user chose; absent when they did not.
const LocationFile = "data-location.json"

// location is the content of LocationFile.
type location struct {
	Dir string `json:"dir"`
}

// Default returns the data directory the app uses unless the user moved it.
func Default() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("datadir: user cache directory: %w", err)
	}
	return filepath.Join(base, "todo"), nil
}

// Current returns the data directory in use: the one the user chose, or the
// default when they did not. A pointer that cannot be read or understood
// falls back to the default, with the reason logged: the app opens on an
// empty directory rather than refusing to start.
func Current() (string, error) {
	dir, err := Chosen()
	if err != nil {
		log.Printf("using the default data directory: %v", err)
		return Default()
	}
	if dir == "" {
		return Default()
	}
	return dir, nil
}

// Chosen returns the data directory the user chose, "" when they did not.
func Chosen() (string, error) {
	path, err := locationPath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("datadir: read %s: %w", path, err)
	}
	var loc location
	if err := json.Unmarshal(data, &loc); err != nil {
		return "", fmt.Errorf("datadir: parse %s: %w", path, err)
	}
	if loc.Dir == "" {
		return "", nil
	}
	if !filepath.IsAbs(loc.Dir) {
		return "", fmt.Errorf("datadir: %s names the relative path %q", path, loc.Dir)
	}
	return filepath.Clean(loc.Dir), nil
}

// Remember records dir as the data directory for the app to use from its
// next start on. The pointer is written whole or not at all.
func Remember(dir string) error {
	if !filepath.IsAbs(dir) {
		return fmt.Errorf("datadir: %q is not an absolute path", dir)
	}
	path, err := locationPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("datadir: create %s: %w", filepath.Dir(path), err)
	}
	data, err := json.Marshal(location{Dir: filepath.Clean(dir)})
	if err != nil {
		return fmt.Errorf("datadir: record %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".data-location-*")
	if err != nil {
		return fmt.Errorf("datadir: record %s: %w", dir, err)
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(name)
		return fmt.Errorf("datadir: record %s: %w", dir, err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("datadir: record %s: %w", dir, err)
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("datadir: record %s: %w", dir, err)
	}
	return nil
}

// Forget drops the user's choice: the app uses the default directory again.
func Forget() error {
	path, err := locationPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("datadir: forget %s: %w", path, err)
	}
	return nil
}

func locationPath() (string, error) {
	base, err := Default()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, LocationFile), nil
}
