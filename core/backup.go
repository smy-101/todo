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
	if err := s.addBackupAttachments(zw); err != nil {
		return fmt.Errorf("core: backup: %w", err)
	}
	if err := zw.Close(); err != nil {
		return fmt.Errorf("core: backup: %w", err)
	}
	return nil
}

// addBackupAttachments copies every file under the attachments directory into
// zw, skipping the temp files a blob is written through. A directory that
// does not exist yet (no Attachment was ever embedded) adds nothing.
func (s *Service) addBackupAttachments(zw *zip.Writer) error {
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
		return addBackupFile(zw, BackupAttachmentsDir+"/"+filepath.ToSlash(rel), path)
	})
	if err != nil {
		return fmt.Errorf("attachments: %w", err)
	}
	return nil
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
