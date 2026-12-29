// Package store is the SQLite adapter at the core's persistence seam.
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"todo/internal/uuid"
)

// Store is a SQLite-backed store for the todo core.
type Store struct {
	db       *sql.DB
	deviceID string
}

// basePragmas are what every connection sets besides synchronous: a busy
// timeout and the write-ahead log (ADR-0002).
const basePragmas = "?_pragma=busy_timeout(5000)" +
	"&_pragma=journal_mode(WAL)"

// Open opens (and if needed creates) the database at path, applies pending
// migrations and ensures this installation has a device id. Commits are
// fsynced (synchronous=FULL), so a committed write survives a power loss.
func Open(path string) (*Store, error) {
	return open(path, basePragmas+"&_pragma=synchronous(FULL)")
}

// OpenEphemeral opens (and if needed creates) the database at path like
// Open, except that commits are not fsynced (synchronous=NORMAL): writing a
// throwaway data set of thousands of rows, as todo -seed and the
// performance-test fixtures do, takes seconds instead of minutes. The
// database stays consistent if the process dies; only a power loss or an OS
// crash can lose the last commits, which is why the app itself opens with
// Open. The setting lasts as long as the connection; the file is the same.
func OpenEphemeral(path string) (*Store, error) {
	return open(path, basePragmas+"&_pragma=synchronous(NORMAL)")
}

func open(path, pragmas string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("store: create data directory: %w", err)
	}
	db, err := sql.Open("sqlite", dsn(path, pragmas))
	if err != nil {
		return nil, fmt.Errorf("store: open %s: %w", path, err)
	}
	db.SetMaxOpenConns(1)

	s := &Store{db: db}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	if err := s.ensureDevice(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the underlying database handle.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

// DeviceID returns the stable id of this installation's device row.
func (s *Store) DeviceID() string {
	return s.deviceID
}

func (s *Store) ensureDevice() error {
	var id string
	err := s.db.QueryRow(`SELECT device_id FROM device ORDER BY created_at, device_id LIMIT 1`).Scan(&id)
	switch {
	case err == nil:
		s.deviceID = id
		return nil
	case errors.Is(err, sql.ErrNoRows):
		id = uuid.New()
		name, hostErr := os.Hostname()
		if hostErr != nil || name == "" {
			name = "unknown"
		}
		if _, err := s.db.Exec(
			`INSERT INTO device (device_id, name, created_at) VALUES (?, ?, ?)`,
			id, name, formatTime(time.Now()),
		); err != nil {
			return fmt.Errorf("store: create device: %w", err)
		}
		s.deviceID = id
		return nil
	default:
		return fmt.Errorf("store: read device: %w", err)
	}
}

func dsn(path, pragmas string) string {
	return "file:" + filepath.ToSlash(path) + pragmas
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}
