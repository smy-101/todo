package core

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	xdraw "golang.org/x/image/draw"

	"todo/internal/uuid"
)

// AttachmentMode says where an Attachment's file lives.
type AttachmentMode string

const (
	// AttachmentEmbedded copies the file into the content-addressed
	// attachments directory, so moving or deleting the original later does
	// not affect the Attachment. It is the default.
	AttachmentEmbedded AttachmentMode = "embedded"
	// AttachmentLinked records the original file's path and opens it there.
	// Nothing is copied.
	AttachmentLinked AttachmentMode = "linked"
)

const (
	// AttachmentSizeWarningThreshold is the size above which adding an
	// Attachment needs the user's confirmation. It is 50 MB.
	AttachmentSizeWarningThreshold int64 = 50 * 1024 * 1024
	// DefaultAttachmentThumbnailSize is the longest side of a thumbnail when
	// the caller does not name one.
	DefaultAttachmentThumbnailSize = 128
)

// Attachment is a file hanging off a Task. Its metadata is stored in the
// database; an embedded Attachment's content is a blob under the attachments
// directory named by its SHA-256, shared by every record with the same
// content.
type Attachment struct {
	ID                string
	TaskID            string
	SHA256            string
	SizeBytes         int64
	MIMEType          string
	OriginalName      string
	Mode              AttachmentMode
	SourcePath        string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	UpdatedByDeviceID string
	Deleted           bool
	DeletedAt         *time.Time
}

// Equal reports whether two Attachments hold the same field values.
func (a Attachment) Equal(other Attachment) bool {
	return a.ID == other.ID &&
		a.TaskID == other.TaskID &&
		a.SHA256 == other.SHA256 &&
		a.SizeBytes == other.SizeBytes &&
		a.MIMEType == other.MIMEType &&
		a.OriginalName == other.OriginalName &&
		a.Mode == other.Mode &&
		a.SourcePath == other.SourcePath &&
		a.CreatedAt.Equal(other.CreatedAt) &&
		a.UpdatedAt.Equal(other.UpdatedAt) &&
		a.UpdatedByDeviceID == other.UpdatedByDeviceID &&
		a.Deleted == other.Deleted &&
		equalTimePtr(a.DeletedAt, other.DeletedAt)
}

// IsImage reports whether the Attachment's media type is an image, so the
// details panel offers a thumbnail for it.
func (a Attachment) IsImage() bool {
	return strings.HasPrefix(a.MIMEType, "image/")
}

// NewAttachment is the input for adding an Attachment to a Task. Exactly one
// of Path and Data is used: Path names a file on disk, while Data carries the
// bytes of an in-memory file such as a pasted image. Mode defaults to
// AttachmentEmbedded. ConfirmLarge allows a file over 50 MB through; without
// it such a file is refused with ErrAttachmentTooLarge so the UI can ask
// first.
type NewAttachment struct {
	Path         string
	Data         []byte
	OriginalName string
	Mode         AttachmentMode
	ConfirmLarge bool
}

// thumbnailCache keeps generated thumbnails in memory by content hash and
// size, so repeated details-panel renders do not decode and scale the image
// again.
type thumbnailCache struct {
	mu   sync.Mutex
	data map[string][]byte
}

func (c *thumbnailCache) get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	data, ok := c.data[key]
	if !ok {
		return nil, false
	}
	return bytes.Clone(data), true
}

func (c *thumbnailCache) put(key string, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = bytes.Clone(data)
}

// Attachments lists a live Task's live Attachments in creation order. A
// deleted Task's Attachments are invisible and yield nothing.
func (s *Service) Attachments(ctx context.Context, taskID string) ([]Attachment, error) {
	task, err := s.store.GetTask(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("core: list attachments: %w", err)
	}
	if task.Deleted {
		return nil, nil
	}
	attachments, err := s.store.TaskAttachments(ctx, taskID, false)
	if err != nil {
		return nil, fmt.Errorf("core: list attachments: %w", err)
	}
	return attachments, nil
}

// AddAttachment adds a file to a live Task. Embedded Attachments copy their
// content into <attachments dir>/<sha256[:2]>/<sha256>; identical content
// shares one blob while each Attachment keeps its own record. Linked
// Attachments record the original path without copying anything. A file over
// 50 MB is refused with ErrAttachmentTooLarge unless ConfirmLarge is set.
func (s *Service) AddAttachment(ctx context.Context, taskID string, in NewAttachment) (Attachment, error) {
	task, err := s.store.GetTask(ctx, taskID)
	if err != nil {
		return Attachment{}, fmt.Errorf("core: add attachment: %w", err)
	}
	if task.Deleted {
		return Attachment{}, fmt.Errorf("core: add attachment: task %s is deleted: %w", taskID, ErrNotFound)
	}
	mode := in.Mode
	if mode == "" {
		mode = AttachmentEmbedded
	}
	if mode != AttachmentEmbedded && mode != AttachmentLinked {
		return Attachment{}, fmt.Errorf("core: add attachment: %w", ErrInvalidAttachmentMode)
	}

	var (
		sha        string
		size       int64
		mimeType   string
		name       string
		sourcePath string
		data       []byte
	)
	if in.Data != nil {
		if mode == AttachmentLinked {
			return Attachment{}, fmt.Errorf("core: add attachment: linked mode needs a file path: %w", ErrInvalidAttachmentMode)
		}
		data = in.Data
		size = int64(len(data))
		if size > AttachmentSizeWarningThreshold && !in.ConfirmLarge {
			return Attachment{}, fmt.Errorf("core: add attachment: %w", ErrAttachmentTooLarge)
		}
		sum := sha256.Sum256(data)
		sha = hex.EncodeToString(sum[:])
		name = strings.TrimSpace(in.OriginalName)
		if name == "" {
			name = "image.png"
		}
		mimeType = detectAttachmentMIME(name, data)
	} else {
		rawPath := strings.TrimSpace(in.Path)
		if rawPath == "" {
			return Attachment{}, fmt.Errorf("core: add attachment: %w", ErrAttachmentPathRequired)
		}
		abs, err := filepath.Abs(rawPath)
		if err != nil {
			return Attachment{}, fmt.Errorf("core: add attachment: %w", err)
		}
		info, err := os.Stat(abs)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return Attachment{}, fmt.Errorf("core: add attachment: %w: %s", ErrAttachmentMissing, abs)
			}
			return Attachment{}, fmt.Errorf("core: add attachment: %w", err)
		}
		if info.IsDir() {
			return Attachment{}, fmt.Errorf("core: add attachment: %s: %w", abs, ErrAttachmentNotFile)
		}
		size = info.Size()
		if size > AttachmentSizeWarningThreshold && !in.ConfirmLarge {
			return Attachment{}, fmt.Errorf("core: add attachment: %s: %w", abs, ErrAttachmentTooLarge)
		}
		hashedSHA, head, hashedSize, err := hashAttachmentFile(abs)
		if err != nil {
			return Attachment{}, fmt.Errorf("core: add attachment: %w", err)
		}
		sha = hashedSHA
		size = hashedSize
		sourcePath = abs
		name = filepath.Base(abs)
		if trimmed := strings.TrimSpace(in.OriginalName); trimmed != "" {
			name = trimmed
		}
		mimeType = detectAttachmentMIME(name, head)
		if mode == AttachmentEmbedded {
			if err := s.ensureBlobFromFile(sha, abs); err != nil {
				return Attachment{}, fmt.Errorf("core: add attachment: %w", err)
			}
		}
	}
	if in.Data != nil {
		if err := s.ensureBlobFromBytes(sha, data); err != nil {
			return Attachment{}, fmt.Errorf("core: add attachment: %w", err)
		}
	}

	now := s.nowUTC()
	attachment := Attachment{
		ID:                uuid.New(),
		TaskID:            task.ID,
		SHA256:            sha,
		SizeBytes:         size,
		MIMEType:          mimeType,
		OriginalName:      name,
		Mode:              mode,
		SourcePath:        sourcePath,
		CreatedAt:         now,
		UpdatedAt:         now,
		UpdatedByDeviceID: s.deviceID,
	}
	if err := s.store.CreateAttachment(ctx, attachment); err != nil {
		return Attachment{}, fmt.Errorf("core: add attachment: %w", err)
	}
	return attachment, nil
}

// UpdateAttachmentMode switches an Attachment between embedded and linked.
// Switching to linked needs the original file to still exist; switching to
// embedded copies the original file unless a blob for the same content is
// already in the attachments directory.
func (s *Service) UpdateAttachmentMode(ctx context.Context, id string, mode AttachmentMode) (Attachment, error) {
	if mode != AttachmentEmbedded && mode != AttachmentLinked {
		return Attachment{}, fmt.Errorf("core: update attachment mode: %w", ErrInvalidAttachmentMode)
	}
	attachment, err := s.liveAttachment(ctx, id)
	if err != nil {
		return Attachment{}, fmt.Errorf("core: update attachment mode: %w", err)
	}
	if attachment.Mode == mode {
		return attachment, nil
	}
	switch mode {
	case AttachmentLinked:
		if attachment.SourcePath == "" {
			return Attachment{}, fmt.Errorf("core: update attachment mode: %w", ErrAttachmentMissing)
		}
		if _, err := os.Stat(attachment.SourcePath); err != nil {
			return Attachment{}, fmt.Errorf("core: update attachment mode: %w: %s", ErrAttachmentMissing, attachment.SourcePath)
		}
	case AttachmentEmbedded:
		if err := s.ensureBlobForAttachment(attachment); err != nil {
			return Attachment{}, fmt.Errorf("core: update attachment mode: %w", err)
		}
	}
	attachment.Mode = mode
	attachment.UpdatedAt = s.nowUTC()
	attachment.UpdatedByDeviceID = s.deviceID
	if err := s.store.UpdateAttachment(ctx, attachment, OpUpdate); err != nil {
		return Attachment{}, fmt.Errorf("core: update attachment mode: %w", err)
	}
	return attachment, nil
}

// AttachmentPath returns the file to open for an Attachment: the original
// path for linked mode, the content-addressed blob for embedded mode. A
// missing original or blob is reported with ErrAttachmentMissing.
func (s *Service) AttachmentPath(ctx context.Context, id string) (string, error) {
	attachment, err := s.liveAttachment(ctx, id)
	if err != nil {
		return "", fmt.Errorf("core: attachment path: %w", err)
	}
	path, err := s.attachmentFilePath(attachment)
	if err != nil {
		return "", fmt.Errorf("core: attachment path: %w", err)
	}
	return path, nil
}

// AttachmentThumbnail returns a PNG thumbnail of an image Attachment, no
// longer on either side than maxSide pixels (DefaultAttachmentThumbnailSize
// when maxSide is not positive). Thumbnails are generated on demand with
// golang.org/x/image/draw and cached in memory by content hash and size.
func (s *Service) AttachmentThumbnail(ctx context.Context, id string, maxSide int) ([]byte, error) {
	if maxSide <= 0 {
		maxSide = DefaultAttachmentThumbnailSize
	}
	attachment, err := s.liveAttachment(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("core: attachment thumbnail: %w", err)
	}
	if !attachment.IsImage() {
		return nil, fmt.Errorf("core: attachment %s: %w", id, ErrAttachmentNotImage)
	}
	key := fmt.Sprintf("%s:%d", attachment.SHA256, maxSide)
	if cached, ok := s.thumbs.get(key); ok {
		return cached, nil
	}
	path, err := s.attachmentFilePath(attachment)
	if err != nil {
		return nil, fmt.Errorf("core: attachment thumbnail: %w", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("core: attachment thumbnail: %w", err)
	}
	thumbnail, err := generateThumbnail(data, maxSide)
	if err != nil {
		return nil, fmt.Errorf("core: attachment thumbnail: %w", err)
	}
	s.thumbs.put(key, thumbnail)
	return thumbnail, nil
}

func (s *Service) liveAttachment(ctx context.Context, id string) (Attachment, error) {
	attachment, err := s.store.GetAttachment(ctx, id)
	if err != nil {
		return Attachment{}, err
	}
	if attachment.Deleted {
		return Attachment{}, fmt.Errorf("attachment %s: %w", id, ErrNotFound)
	}
	return attachment, nil
}

func (s *Service) attachmentFilePath(attachment Attachment) (string, error) {
	if attachment.Mode == AttachmentLinked {
		if attachment.SourcePath == "" {
			return "", fmt.Errorf("attachment %s: %w", attachment.ID, ErrAttachmentMissing)
		}
		if _, err := os.Stat(attachment.SourcePath); err != nil {
			return "", fmt.Errorf("attachment %s: %w: %s", attachment.ID, ErrAttachmentMissing, attachment.SourcePath)
		}
		return attachment.SourcePath, nil
	}
	path, err := s.blobPath(attachment.SHA256)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("attachment %s: %w: %s", attachment.ID, ErrAttachmentMissing, path)
	}
	return path, nil
}

func (s *Service) blobPath(sha string) (string, error) {
	if s.attachmentsDir == "" {
		return "", ErrAttachmentDirMissing
	}
	if len(sha) < 2 {
		return "", fmt.Errorf("core: invalid attachment hash %q", sha)
	}
	return filepath.Join(s.attachmentsDir, sha[:2], sha), nil
}

func (s *Service) ensureBlobFromBytes(sha string, data []byte) error {
	path, err := s.blobPath(sha)
	if err != nil {
		return err
	}
	if blobExists(path) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create attachment bucket: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return fmt.Errorf("create attachment temp file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return fmt.Errorf("write attachment blob: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("close attachment blob: %w", err)
	}
	if err := installBlob(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

func (s *Service) ensureBlobFromFile(sha, src string) error {
	path, err := s.blobPath(sha)
	if err != nil {
		return err
	}
	if blobExists(path) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create attachment bucket: %w", err)
	}
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return fmt.Errorf("create attachment temp file: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := io.Copy(tmp, source); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return fmt.Errorf("copy attachment blob: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("close attachment blob: %w", err)
	}
	if err := installBlob(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

func (s *Service) ensureBlobForAttachment(attachment Attachment) error {
	path, err := s.blobPath(attachment.SHA256)
	if err != nil {
		return err
	}
	if blobExists(path) {
		return nil
	}
	if attachment.SourcePath == "" {
		return fmt.Errorf("attachment %s: %w", attachment.ID, ErrAttachmentMissing)
	}
	if _, err := os.Stat(attachment.SourcePath); err != nil {
		return fmt.Errorf("attachment %s: %w: %s", attachment.ID, ErrAttachmentMissing, attachment.SourcePath)
	}
	return s.ensureBlobFromFile(attachment.SHA256, attachment.SourcePath)
}

// removeBlob deletes the blob for sha and its bucket directory when empty.
// A missing blob is not an error; GC runs after records are gone.
func (s *Service) removeBlob(sha string) error {
	if s.attachmentsDir == "" {
		return nil
	}
	path, err := s.blobPath(sha)
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	_ = os.Remove(filepath.Dir(path))
	return nil
}

// taskAttachmentsAll loads every Attachment record, deleted ones included, of
// the named Tasks. It is used when purging a Task tree or Project/Goal cascade.
func (s *Service) taskAttachmentsAll(ctx context.Context, tasks []Task) ([]Attachment, error) {
	var out []Attachment
	for _, task := range tasks {
		list, err := s.store.TaskAttachments(ctx, task.ID, true)
		if err != nil {
			return nil, err
		}
		out = append(out, list...)
	}
	return out, nil
}

// purgeBlobs deletes every blob referenced by attachments whose record has
// already been purged, unless another Attachment record still references the
// same content hash.
func (s *Service) purgeBlobs(ctx context.Context, attachments []Attachment) error {
	seen := make(map[string]bool, len(attachments))
	for _, attachment := range attachments {
		if seen[attachment.SHA256] {
			continue
		}
		seen[attachment.SHA256] = true
		count, err := s.store.CountAttachmentsBySHA(ctx, attachment.SHA256)
		if err != nil {
			return fmt.Errorf("count attachments for %s: %w", attachment.SHA256, err)
		}
		if count > 0 {
			continue
		}
		if err := s.removeBlob(attachment.SHA256); err != nil {
			return fmt.Errorf("remove blob %s: %w", attachment.SHA256, err)
		}
	}
	return nil
}

func blobExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// installBlob moves a fully written temp file into its content-addressed
// path. If another record installed the same blob meanwhile, the existing
// file wins and the temp file is dropped.
func installBlob(tmpName, path string) error {
	if err := os.Rename(tmpName, path); err != nil {
		if blobExists(path) {
			return nil
		}
		return fmt.Errorf("install attachment blob: %w", err)
	}
	return nil
}

// hashAttachmentFile streams path through SHA-256 and returns the digest, the
// first bytes for media type detection, and the byte count actually read.
func hashAttachmentFile(path string) (sha string, head []byte, size int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return "", nil, 0, err
	}
	defer f.Close()
	h := sha256.New()
	var buf [32 * 1024]byte
	for {
		n, readErr := f.Read(buf[:])
		if n > 0 {
			_, _ = h.Write(buf[:n])
			if len(head) < 512 {
				take := min(512-len(head), n)
				head = append(head, buf[:take]...)
			}
			size += int64(n)
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return "", nil, 0, readErr
		}
	}
	return hex.EncodeToString(h.Sum(nil)), head, size, nil
}

func detectAttachmentMIME(name string, head []byte) string {
	if ext := filepath.Ext(name); ext != "" {
		if t := mime.TypeByExtension(strings.ToLower(ext)); t != "" {
			return normalizeMIME(t)
		}
	}
	return normalizeMIME(http.DetectContentType(head))
}

func normalizeMIME(t string) string {
	if i := strings.IndexByte(t, ';'); i >= 0 {
		t = t[:i]
	}
	return strings.TrimSpace(t)
}

func generateThumbnail(data []byte, maxSide int) ([]byte, error) {
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	bounds := src.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("image has no pixels")
	}
	tw, th := w, h
	if w > maxSide || h > maxSide {
		if w >= h {
			tw = maxSide
			th = max(1, int(float64(h)*float64(maxSide)/float64(w)+0.5))
		} else {
			th = maxSide
			tw = max(1, int(float64(w)*float64(maxSide)/float64(h)+0.5))
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, tw, th))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, xdraw.Over, nil)
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
