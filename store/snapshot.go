package store

import (
	"context"
	"fmt"
)

// Snapshot writes a consistent copy of the whole database to path with
// VACUUM INTO. The copy includes rows that are still in the write-ahead log
// and is a standalone database SQLite opens on its own, without the live
// file's -wal or -shm. path must not exist yet; its directory must.
func (s *Store) Snapshot(ctx context.Context, path string) error {
	if _, err := s.db.ExecContext(ctx, `VACUUM INTO ?`, path); err != nil {
		return fmt.Errorf("store: snapshot into %s: %w", path, err)
	}
	return nil
}
