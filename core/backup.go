package core

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ErrDirHasDatabase reports that CopyDataTo was asked to copy the data set
// into a directory that already holds a todo.db, which it would overwrite.
var ErrDirHasDatabase = errors.New("core: directory already holds a database")

const (
	// BackupDatabaseName is the zip entry holding the database snapshot.
	BackupDatabaseName = "todo.db"
	// BackupAttachmentsDir is the zip directory the attachments directory is
	// copied under, keeping its content-addressed layout (<sha256[:2]>/<sha256>).
	BackupAttachmentsDir = "attachments"
	// backupTempPrefix matches the temp files AddAttachment writes a blob
	// through; a backup leaves them out.
	backupTempPrefix = ".tmp-"
)

// Backup writes a zip to w holding the app's whole data set: a consistent
// snapshot of the database (VACUUM INTO, so rows still in the write-ahead
// log are included) as todo.db, and every file of the attachments directory
// under attachments/. Linked Attachments keep their files outside the app
// and are not copied. It needs the attachments directory; without one it
// fails with ErrAttachmentDirMissing. v1 has no import.
func (s *Service) Backup(ctx context.Context, w io.Writer) error {
	if s.attachmentsDir == "" {
		return fmt.Errorf("core: backup: %w", ErrAttachmentDirMissing)
	}
	dir, err := os.MkdirTemp("", "todo-backup-*")
	if err != nil {
		return fmt.Errorf("core: backup: %w", err)
	}
	defer os.RemoveAll(dir)
	snapshot := filepath.Join(dir, BackupDatabaseName)
	if err := s.store.Snapshot(ctx, snapshot); err != nil {
		return fmt.Errorf("core: backup: %w", err)
	}
	zw := zip.NewWriter(w)
	if err := addBackupFile(zw, BackupDatabaseName, snapshot); err != nil {
		return fmt.Errorf("core: backup: %w", err)
	}
	if err := s.eachAttachmentFile(func(rel, path string) error {
		return addBackupFile(zw, BackupAttachmentsDir+"/"+filepath.ToSlash(rel), path)
	}); err != nil {
		return fmt.Errorf("core: backup: %w", err)
	}
	if err := zw.Close(); err != nil {
		return fmt.Errorf("core: backup: %w", err)
	}
	return nil
}

// eachAttachmentFile calls fn with every file under the attachments
// directory, by its path relative to that directory and its full path,
// skipping the temp files a blob is written through. A directory that does
// not exist yet (no Attachment was ever embedded) adds nothing.
func (s *Service) eachAttachmentFile(fn func(rel, path string) error) error {
	err := filepath.WalkDir(s.attachmentsDir, func(path string, d fs.DirEntry, err error) error {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if d.IsDir() || strings.HasPrefix(d.Name(), backupTempPrefix) {
			return nil
		}
		rel, err := filepath.Rel(s.attachmentsDir, path)
		if err != nil {
			return err
		}
		return fn(rel, path)
	})
	if err != nil {
		return fmt.Errorf("attachments: %w", err)
	}
	return nil
}

// CopyDataTo copies the app's whole data set into dir, laid out as the app
// keeps it, so the app can open its data from there instead: a consistent
// snapshot of the database (VACUUM INTO, as the Backup's) as todo.db and
// every file of the attachments directory under attachments/, linked
// Attachments' files aside as in a Backup. dir is made when missing; a
// todo.db already there is refused with ErrDirHasDatabase rather than
// overwritten. The copy is staged beside its place and moved in once
// complete, so a failed copy leaves dir without a half-written database.
// The current files stay where they are: nothing is moved or deleted. It
// needs the attachments directory; without one it fails with
// ErrAttachmentDirMissing.
func (s *Service) CopyDataTo(ctx context.Context, dir string) error {
	if s.attachmentsDir == "" {
		return fmt.Errorf("core: copy data: %w", ErrAttachmentDirMissing)
	}
	if _, err := os.Stat(filepath.Join(dir, BackupDatabaseName)); err == nil {
		return fmt.Errorf("core: copy data: %w: %s", ErrDirHasDatabase, dir)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("core: copy data: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("core: copy data: %w", err)
	}
	staging, err := os.MkdirTemp(dir, ".todo-copying-")
	if err != nil {
		return fmt.Errorf("core: copy data: %w", err)
	}
	defer os.RemoveAll(staging)
	if err := s.store.Snapshot(ctx, filepath.Join(staging, BackupDatabaseName)); err != nil {
		return fmt.Errorf("core: copy data: %w", err)
	}
	copyAttachments := filepath.Join(staging, BackupAttachmentsDir)
	if err := os.MkdirAll(copyAttachments, 0o755); err != nil {
		return fmt.Errorf("core: copy data: %w", err)
	}
	if err := s.eachAttachmentFile(func(rel, path string) error {
		return copyFile(path, filepath.Join(copyAttachments, rel))
	}); err != nil {
		return fmt.Errorf("core: copy data: %w", err)
	}
	for _, name := range []string{BackupDatabaseName, BackupAttachmentsDir} {
		if err := os.Rename(filepath.Join(staging, name), filepath.Join(dir, name)); err != nil {
			return fmt.Errorf("core: copy data: %w", err)
		}
	}
	return nil
}

// copyFile copies the file at from to the file at to, making to's directory.
func copyFile(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

// addBackupFile adds the file at path to zw under name.
func addBackupFile(zw *zip.Writer, name, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	entry, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = io.Copy(entry, f)
	return err
}
