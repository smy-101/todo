package core_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"todo/core"
	"todo/store"
)

func writeSourceFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write source file %s: %v", path, err)
	}
	return path
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func (f *fixture) blobPath(sha string) string {
	return filepath.Join(f.attachmentsDir, sha[:2], sha)
}

func (f *fixture) addEmbedded(taskID, path string) core.Attachment {
	f.t.Helper()
	attachment, err := f.svc.AddAttachment(f.t.Context(), taskID, core.NewAttachment{Path: path})
	if err != nil {
		f.t.Fatalf("add embedded attachment %s: %v", path, err)
	}
	return attachment
}

func (f *fixture) attachments(taskID string) []core.Attachment {
	f.t.Helper()
	list, err := f.svc.Attachments(f.t.Context(), taskID)
	if err != nil {
		f.t.Fatalf("list attachments of %s: %v", taskID, err)
	}
	return list
}

func makePNGBytes(t *testing.T, width, height int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestAddEmbeddedAttachmentStoresBlobBySHA256(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("带附件的任务")
	dir := t.TempDir()
	src := writeSourceFile(t, dir, "报告.txt", "hello attachment")
	wantSHA := sha256Hex([]byte("hello attachment"))

	attachment, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{Path: src})
	if err != nil {
		t.Fatalf("add embedded attachment: %v", err)
	}
	if !isUUID(attachment.ID) {
		t.Errorf("attachment id %q is not a UUID", attachment.ID)
	}
	if attachment.TaskID != task.ID {
		t.Errorf("task_id = %q, want %q", attachment.TaskID, task.ID)
	}
	if attachment.SHA256 != wantSHA {
		t.Errorf("sha256 = %q, want %q", attachment.SHA256, wantSHA)
	}
	if attachment.SizeBytes != int64(len("hello attachment")) {
		t.Errorf("size_bytes = %d, want %d", attachment.SizeBytes, len("hello attachment"))
	}
	if attachment.MIMEType != "text/plain" {
		t.Errorf("mime_type = %q, want text/plain", attachment.MIMEType)
	}
	if attachment.OriginalName != "报告.txt" {
		t.Errorf("original_name = %q, want 报告.txt", attachment.OriginalName)
	}
	if attachment.Mode != core.AttachmentEmbedded {
		t.Errorf("mode = %q, want embedded by default", attachment.Mode)
	}
	if attachment.SourcePath != src {
		t.Errorf("source_path = %q, want %q", attachment.SourcePath, src)
	}
	if !attachment.CreatedAt.Equal(f.now) || !attachment.UpdatedAt.Equal(f.now) {
		t.Errorf("timestamps = %v / %v, want %v", attachment.CreatedAt, attachment.UpdatedAt, f.now)
	}
	if attachment.UpdatedByDeviceID != f.store.DeviceID() {
		t.Errorf("updated_by_device_id = %q, want %q", attachment.UpdatedByDeviceID, f.store.DeviceID())
	}
	if attachment.Deleted || attachment.DeletedAt != nil {
		t.Errorf("new attachment is deleted: %+v", attachment)
	}

	blob := f.blobPath(wantSHA)
	got, err := os.ReadFile(blob)
	if err != nil {
		t.Fatalf("read blob %s: %v", blob, err)
	}
	if string(got) != "hello attachment" {
		t.Errorf("blob content = %q, want hello attachment", got)
	}

	list := f.attachments(task.ID)
	if len(list) != 1 || !list[0].Equal(attachment) {
		t.Fatalf("attachments = %+v, want the created attachment", list)
	}
	path, err := f.svc.AttachmentPath(f.t.Context(), attachment.ID)
	if err != nil {
		t.Fatalf("attachment path: %v", err)
	}
	if path != blob {
		t.Errorf("attachment path = %q, want blob %q", path, blob)
	}

	// The embedded copy is independent of the original: moving it away must
	// not break opening the attachment.
	moved := src + ".moved"
	if err := os.Rename(src, moved); err != nil {
		t.Fatalf("move source file: %v", err)
	}
	path, err = f.svc.AttachmentPath(f.t.Context(), attachment.ID)
	if err != nil {
		t.Fatalf("attachment path after source moved: %v", err)
	}
	if path != blob {
		t.Errorf("attachment path after move = %q, want %q", path, blob)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("blob missing after source moved: %v", err)
	}
}

func TestDuplicateContentStoresOneBlobAndTwoRecords(t *testing.T) {
	f := newFixture(t)
	firstTask := f.createTask("任务一")
	secondTask := f.createTask("任务二")
	dir := t.TempDir()
	fileA := writeSourceFile(t, dir, "a.txt", "same content")
	fileB := writeSourceFile(t, dir, "b.txt", "same content")
	wantSHA := sha256Hex([]byte("same content"))

	first := f.addEmbedded(firstTask.ID, fileA)
	second := f.addEmbedded(firstTask.ID, fileA)
	third := f.addEmbedded(secondTask.ID, fileB)

	if first.ID == second.ID || second.ID == third.ID || first.ID == third.ID {
		t.Fatalf("attachment ids are not distinct: %s %s %s", first.ID, second.ID, third.ID)
	}
	for _, attachment := range []core.Attachment{first, second, third} {
		if attachment.SHA256 != wantSHA {
			t.Errorf("sha256 = %q, want %q", attachment.SHA256, wantSHA)
		}
	}
	if got := len(f.attachments(firstTask.ID)); got != 2 {
		t.Errorf("first task attachments = %d, want 2 records", got)
	}
	if got := len(f.attachments(secondTask.ID)); got != 1 {
		t.Errorf("second task attachments = %d, want 1 record", got)
	}

	bucket := filepath.Join(f.attachmentsDir, wantSHA[:2])
	entries, err := os.ReadDir(bucket)
	if err != nil {
		t.Fatalf("read attachment bucket %s: %v", bucket, err)
	}
	if len(entries) != 1 || entries[0].Name() != wantSHA {
		t.Errorf("bucket entries = %v, want only blob %s", entries, wantSHA)
	}
	data, err := os.ReadFile(f.blobPath(wantSHA))
	if err != nil || string(data) != "same content" {
		t.Errorf("shared blob = %q, err %v; want same content", data, err)
	}
}

func TestLinkedAttachmentRecordsSourceWithoutCopyingAndReportsMissing(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("链接任务")
	dir := t.TempDir()
	src := writeSourceFile(t, dir, "linked.txt", "linked content")
	wantSHA := sha256Hex([]byte("linked content"))

	attachment, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{
		Path: src,
		Mode: core.AttachmentLinked,
	})
	if err != nil {
		t.Fatalf("add linked attachment: %v", err)
	}
	if attachment.Mode != core.AttachmentLinked {
		t.Errorf("mode = %q, want linked", attachment.Mode)
	}
	if attachment.SourcePath != src {
		t.Errorf("source_path = %q, want %q", attachment.SourcePath, src)
	}
	if attachment.SHA256 != wantSHA {
		t.Errorf("sha256 = %q, want %q", attachment.SHA256, wantSHA)
	}
	blob := f.blobPath(wantSHA)
	if _, err := os.Stat(blob); !os.IsNotExist(err) {
		t.Errorf("linked attachment copied a blob at %s: err = %v", blob, err)
	}
	path, err := f.svc.AttachmentPath(f.t.Context(), attachment.ID)
	if err != nil {
		t.Fatalf("linked attachment path: %v", err)
	}
	if path != src {
		t.Errorf("linked attachment path = %q, want original %q", path, src)
	}

	if err := os.Remove(src); err != nil {
		t.Fatalf("remove linked source: %v", err)
	}
	if _, err := f.svc.AttachmentPath(f.t.Context(), attachment.ID); !errors.Is(err, core.ErrAttachmentMissing) {
		t.Errorf("attachment path with missing source err = %v, want ErrAttachmentMissing", err)
	}
	if list := f.attachments(task.ID); len(list) != 1 {
		t.Errorf("attachments after source removed = %d, want record kept", len(list))
	}
}

func TestAttachmentModeCanSwitchBothWays(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("切换模式")
	dir := t.TempDir()
	src := writeSourceFile(t, dir, "doc.txt", "switch me")

	attachment := f.addEmbedded(task.ID, src)
	blob := f.blobPath(attachment.SHA256)

	linked, err := f.svc.UpdateAttachmentMode(f.t.Context(), attachment.ID, core.AttachmentLinked)
	if err != nil {
		t.Fatalf("switch to linked: %v", err)
	}
	if linked.Mode != core.AttachmentLinked {
		t.Errorf("mode after switch to linked = %q, want linked", linked.Mode)
	}
	path, err := f.svc.AttachmentPath(f.t.Context(), attachment.ID)
	if err != nil || path != src {
		t.Errorf("linked path = %q, err %v; want original %q", path, err, src)
	}
	if err := os.Remove(src); err != nil {
		t.Fatalf("remove source: %v", err)
	}
	if _, err := f.svc.AttachmentPath(f.t.Context(), attachment.ID); !errors.Is(err, core.ErrAttachmentMissing) {
		t.Errorf("linked path after source removed err = %v, want ErrAttachmentMissing", err)
	}
	// Switching back to embedded can reuse the blob that is still there.
	embedded, err := f.svc.UpdateAttachmentMode(f.t.Context(), attachment.ID, core.AttachmentEmbedded)
	if err != nil {
		t.Fatalf("switch back to embedded with existing blob: %v", err)
	}
	if embedded.Mode != core.AttachmentEmbedded {
		t.Errorf("mode after switching back = %q, want embedded", embedded.Mode)
	}
	path, err = f.svc.AttachmentPath(f.t.Context(), attachment.ID)
	if err != nil || path != blob {
		t.Errorf("embedded path = %q, err %v; want blob %q", path, err, blob)
	}

	// A linked Attachment switching to embedded needs its source if no blob
	// exists yet; once copied it opens from the blob after the source goes.
	otherSrc := writeSourceFile(t, dir, "other.txt", "other content")
	other, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{
		Path: otherSrc,
		Mode: core.AttachmentLinked,
	})
	if err != nil {
		t.Fatalf("add linked attachment: %v", err)
	}
	otherBlob := f.blobPath(other.SHA256)
	if _, err := os.Stat(otherBlob); !os.IsNotExist(err) {
		t.Fatalf("linked attachment unexpectedly has a blob: %v", err)
	}
	if _, err := f.svc.UpdateAttachmentMode(f.t.Context(), other.ID, core.AttachmentEmbedded); err != nil {
		t.Fatalf("switch linked to embedded: %v", err)
	}
	if _, err := os.Stat(otherBlob); err != nil {
		t.Errorf("embedded blob missing after switch: %v", err)
	}
	if err := os.Remove(otherSrc); err != nil {
		t.Fatalf("remove other source: %v", err)
	}
	path, err = f.svc.AttachmentPath(f.t.Context(), other.ID)
	if err != nil || path != otherBlob {
		t.Errorf("other attachment path = %q, err %v; want blob %q", path, err, otherBlob)
	}

	if _, err := f.svc.UpdateAttachmentMode(f.t.Context(), other.ID, core.AttachmentMode("bogus")); !errors.Is(err, core.ErrInvalidAttachmentMode) {
		t.Errorf("invalid mode err = %v, want ErrInvalidAttachmentMode", err)
	}
}

func TestLargeAttachmentNeedsConfirmation(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("大文件")
	path := filepath.Join(t.TempDir(), "big.bin")
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create big file: %v", err)
	}
	if err := file.Truncate(core.AttachmentSizeWarningThreshold + 1); err != nil {
		_ = file.Close()
		t.Fatalf("truncate big file: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close big file: %v", err)
	}

	if _, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{Path: path}); !errors.Is(err, core.ErrAttachmentTooLarge) {
		t.Fatalf("add >50MB without confirmation err = %v, want ErrAttachmentTooLarge", err)
	}
	if list := f.attachments(task.ID); len(list) != 0 {
		t.Errorf("refused large file left attachments: %+v", list)
	}
	raw, err := f.store.TaskAttachments(f.t.Context(), task.ID, true)
	if err != nil {
		t.Fatalf("raw task attachments: %v", err)
	}
	if len(raw) != 0 {
		t.Errorf("refused large file left attachment rows: %+v", raw)
	}

	attachment, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{
		Path:         path,
		Mode:         core.AttachmentLinked,
		ConfirmLarge: true,
	})
	if err != nil {
		t.Fatalf("add >50MB with confirmation: %v", err)
	}
	if attachment.SizeBytes != core.AttachmentSizeWarningThreshold+1 {
		t.Errorf("size = %d, want %d", attachment.SizeBytes, core.AttachmentSizeWarningThreshold+1)
	}
	if attachment.Mode != core.AttachmentLinked {
		t.Errorf("mode = %q, want linked", attachment.Mode)
	}
}

func TestAttachmentFromPastedDataIsEmbeddedAndThumbnailed(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("粘贴图片")
	pngData := makePNGBytes(t, 200, 100, color.RGBA{R: 220, G: 30, B: 30, A: 255})
	wantSHA := sha256Hex(pngData)

	attachment, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{
		Data:         pngData,
		OriginalName: "粘贴图片.png",
	})
	if err != nil {
		t.Fatalf("add pasted image: %v", err)
	}
	if attachment.Mode != core.AttachmentEmbedded {
		t.Errorf("mode = %q, want embedded", attachment.Mode)
	}
	if attachment.SourcePath != "" {
		t.Errorf("source_path = %q, want empty for pasted data", attachment.SourcePath)
	}
	if attachment.SHA256 != wantSHA {
		t.Errorf("sha256 = %q, want %q", attachment.SHA256, wantSHA)
	}
	if attachment.MIMEType != "image/png" {
		t.Errorf("mime_type = %q, want image/png", attachment.MIMEType)
	}
	blob := f.blobPath(wantSHA)
	data, err := os.ReadFile(blob)
	if err != nil || !bytes.Equal(data, pngData) {
		t.Errorf("blob content mismatch, err %v", err)
	}
	path, err := f.svc.AttachmentPath(f.t.Context(), attachment.ID)
	if err != nil || path != blob {
		t.Errorf("attachment path = %q, err %v; want %q", path, err, blob)
	}

	thumbnail, err := f.svc.AttachmentThumbnail(f.t.Context(), attachment.ID, 64)
	if err != nil {
		t.Fatalf("attachment thumbnail: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(thumbnail))
	if err != nil {
		t.Fatalf("decode thumbnail: %v", err)
	}
	if got := img.Bounds().Size(); got.X != 64 || got.Y != 32 {
		t.Errorf("thumbnail size = %v, want 64x32", got)
	}
	r, g, b, a := img.At(32, 16).RGBA()
	if r>>8 < 180 || g>>8 > 80 || b>>8 > 80 || a>>8 < 200 {
		t.Errorf("thumbnail center = rgba(%d,%d,%d,%d), want red", r>>8, g>>8, b>>8, a>>8)
	}

	// The generated thumbnail is cached: it still comes back after the blob
	// is gone.
	if err := os.Remove(blob); err != nil {
		t.Fatalf("remove blob: %v", err)
	}
	cached, err := f.svc.AttachmentThumbnail(f.t.Context(), attachment.ID, 64)
	if err != nil || !bytes.Equal(cached, thumbnail) {
		t.Errorf("cached thumbnail = %d bytes, err %v; want cached bytes", len(cached), err)
	}
}

func TestAttachmentThumbnailRejectsNonImageAndMissingSource(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("非图片")
	dir := t.TempDir()
	txt := writeSourceFile(t, dir, "a.txt", "plain text")
	textAttachment := f.addEmbedded(task.ID, txt)
	if _, err := f.svc.AttachmentThumbnail(f.t.Context(), textAttachment.ID, 64); !errors.Is(err, core.ErrAttachmentNotImage) {
		t.Errorf("thumbnail of text err = %v, want ErrAttachmentNotImage", err)
	}

	pngPath := writeSourceFile(t, dir, "pic.png", string(makePNGBytes(t, 8, 8, color.RGBA{G: 200, A: 255})))
	linked, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{
		Path: pngPath,
		Mode: core.AttachmentLinked,
	})
	if err != nil {
		t.Fatalf("add linked image: %v", err)
	}
	if _, err := f.svc.AttachmentThumbnail(f.t.Context(), linked.ID, 16); err != nil {
		t.Fatalf("linked image thumbnail: %v", err)
	}
	if err := os.Remove(pngPath); err != nil {
		t.Fatalf("remove linked image: %v", err)
	}
	// Use a different size so the earlier thumbnail's cache entry does not
	// stand in for reading the now-missing source.
	if _, err := f.svc.AttachmentThumbnail(f.t.Context(), linked.ID, 32); !errors.Is(err, core.ErrAttachmentMissing) {
		t.Errorf("thumbnail of missing linked source err = %v, want ErrAttachmentMissing", err)
	}
}

func TestDeleteAndRestoreTaskCascadeAttachmentsVisibility(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("删除带附件")
	dir := t.TempDir()
	src := writeSourceFile(t, dir, "a.txt", "cascade content")
	attachment := f.addEmbedded(task.ID, src)
	blob := f.blobPath(attachment.SHA256)

	if _, err := f.svc.DeleteTask(f.t.Context(), task.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	if list := f.attachments(task.ID); len(list) != 0 {
		t.Errorf("deleted task attachments visible: %+v", list)
	}
	stored, err := f.store.GetAttachment(f.t.Context(), attachment.ID)
	if err != nil {
		t.Fatalf("get attachment after delete: %v", err)
	}
	if !stored.Deleted || stored.DeletedAt == nil || !stored.DeletedAt.Equal(f.now) {
		t.Errorf("attachment after task delete = deleted %v at %v, want deleted at %v", stored.Deleted, stored.DeletedAt, f.now)
	}
	if _, err := os.Stat(blob); err != nil {
		t.Errorf("blob removed on soft delete: %v", err)
	}

	f.advance(time.Hour)
	if _, err := f.svc.RestoreTask(f.t.Context(), task.ID); err != nil {
		t.Fatalf("restore task: %v", err)
	}
	list := f.attachments(task.ID)
	if len(list) != 1 || list[0].ID != attachment.ID {
		t.Fatalf("attachments after restore = %+v, want the attachment back", list)
	}
	stored, err = f.store.GetAttachment(f.t.Context(), attachment.ID)
	if err != nil {
		t.Fatalf("get attachment after restore: %v", err)
	}
	if stored.Deleted || stored.DeletedAt != nil {
		t.Errorf("attachment after restore = deleted %v at %v, want live", stored.Deleted, stored.DeletedAt)
	}
	if _, err := f.svc.AttachmentPath(f.t.Context(), attachment.ID); err != nil {
		t.Errorf("attachment path after restore: %v", err)
	}
}

func TestPurgeTaskDeletesBlobOnlyWhenNoAttachmentReferencesRemain(t *testing.T) {
	f := newFixture(t)
	firstTask := f.createTask("任务一")
	secondTask := f.createTask("任务二")
	dir := t.TempDir()
	fileA := writeSourceFile(t, dir, "a.txt", "shared blob")
	fileB := writeSourceFile(t, dir, "b.txt", "shared blob")
	first := f.addEmbedded(firstTask.ID, fileA)
	second := f.addEmbedded(secondTask.ID, fileB)
	blob := f.blobPath(first.SHA256)
	if first.SHA256 != second.SHA256 {
		t.Fatalf("duplicate content hashes differ: %s vs %s", first.SHA256, second.SHA256)
	}

	if _, err := f.svc.DeleteTask(f.t.Context(), firstTask.ID); err != nil {
		t.Fatalf("delete first task: %v", err)
	}
	f.advance(30 * 24 * time.Hour)
	if err := f.svc.PurgeTask(f.t.Context(), firstTask.ID); err != nil {
		t.Fatalf("purge first task: %v", err)
	}
	if _, err := os.Stat(blob); err != nil {
		t.Errorf("blob removed while another attachment still references it: %v", err)
	}
	if _, err := f.svc.AttachmentPath(f.t.Context(), second.ID); err != nil {
		t.Errorf("second attachment path after first purge: %v", err)
	}

	if _, err := f.svc.DeleteTask(f.t.Context(), secondTask.ID); err != nil {
		t.Fatalf("delete second task: %v", err)
	}
	f.advance(30 * 24 * time.Hour)
	if err := f.svc.PurgeTask(f.t.Context(), secondTask.ID); err != nil {
		t.Fatalf("purge second task: %v", err)
	}
	if _, err := os.Stat(blob); !os.IsNotExist(err) {
		t.Errorf("blob still exists after last reference purged: err = %v", err)
	}
	if _, err := f.store.GetAttachment(f.t.Context(), second.ID); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("purged attachment row err = %v, want ErrNotFound", err)
	}
}

func TestPurgeKeepsBlobReferencedByTrashedAttachment(t *testing.T) {
	f := newFixture(t)
	firstTask := f.createTask("任务一")
	secondTask := f.createTask("任务二")
	dir := t.TempDir()
	first := f.addEmbedded(firstTask.ID, writeSourceFile(t, dir, "a.txt", "trash shared"))
	second := f.addEmbedded(secondTask.ID, writeSourceFile(t, dir, "b.txt", "trash shared"))
	blob := f.blobPath(first.SHA256)

	if _, err := f.svc.DeleteTask(f.t.Context(), firstTask.ID); err != nil {
		t.Fatalf("delete first task: %v", err)
	}
	if _, err := f.svc.DeleteTask(f.t.Context(), secondTask.ID); err != nil {
		t.Fatalf("delete second task: %v", err)
	}
	f.advance(30 * 24 * time.Hour)
	if err := f.svc.PurgeTask(f.t.Context(), firstTask.ID); err != nil {
		t.Fatalf("purge first task: %v", err)
	}
	if _, err := os.Stat(blob); err != nil {
		t.Errorf("blob removed while a trashed attachment can still be restored: %v", err)
	}

	if _, err := f.svc.RestoreTask(f.t.Context(), secondTask.ID); err != nil {
		t.Fatalf("restore second task: %v", err)
	}
	if _, err := f.svc.AttachmentPath(f.t.Context(), second.ID); err != nil {
		t.Errorf("restored attachment path: %v", err)
	}
}

func TestDeleteAndRestoreProjectCascadesAttachmentVisibilityAndPurgeGC(t *testing.T) {
	f := newFixture(t)
	project := f.createProject("项目")
	task := f.createTaskIn(core.TaskParent{Type: core.ParentProject, ID: project.ID}, "项目任务")
	dir := t.TempDir()
	attachment := f.addEmbedded(task.ID, writeSourceFile(t, dir, "a.txt", "project attachment"))
	blob := f.blobPath(attachment.SHA256)

	if _, err := f.svc.DeleteProject(f.t.Context(), project.ID); err != nil {
		t.Fatalf("delete project: %v", err)
	}
	if list := f.attachments(task.ID); len(list) != 0 {
		t.Errorf("attachments of project task visible after project delete: %+v", list)
	}
	if _, err := os.Stat(blob); err != nil {
		t.Errorf("blob removed on project soft delete: %v", err)
	}

	if _, err := f.svc.RestoreProject(f.t.Context(), project.ID); err != nil {
		t.Fatalf("restore project: %v", err)
	}
	list := f.attachments(task.ID)
	if len(list) != 1 || list[0].ID != attachment.ID {
		t.Fatalf("attachments after project restore = %+v, want the attachment back", list)
	}
	if _, err := f.svc.AttachmentPath(f.t.Context(), attachment.ID); err != nil {
		t.Errorf("attachment path after project restore: %v", err)
	}

	if _, err := f.svc.DeleteProject(f.t.Context(), project.ID); err != nil {
		t.Fatalf("delete project again: %v", err)
	}
	f.advance(30 * 24 * time.Hour)
	if err := f.svc.PurgeTask(f.t.Context(), task.ID); err != nil {
		t.Fatalf("purge cascaded task: %v", err)
	}
	if _, err := os.Stat(blob); !os.IsNotExist(err) {
		t.Errorf("blob still exists after project task purged: err = %v", err)
	}
}

func TestAttachmentsPersistAcrossReopen(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("持久任务")
	dir := t.TempDir()
	embeddedSrc := writeSourceFile(t, dir, "embedded.txt", "embedded content")
	linkedSrc := writeSourceFile(t, dir, "linked.txt", "linked content")
	embedded := f.addEmbedded(task.ID, embeddedSrc)
	linked, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{
		Path: linkedSrc,
		Mode: core.AttachmentLinked,
	})
	if err != nil {
		t.Fatalf("add linked attachment: %v", err)
	}

	if err := f.store.Close(); err != nil {
		t.Fatalf("close store: %v", err)
	}
	reopened, err := store.Open(f.dbPath)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	t.Cleanup(func() { _ = reopened.Close() })
	svc, err := core.New(core.Deps{
		Store:          reopened,
		Now:            func() time.Time { return f.now },
		AttachmentsDir: f.attachmentsDir,
	})
	if err != nil {
		t.Fatalf("new core service after reopen: %v", err)
	}
	list, err := svc.Attachments(f.t.Context(), task.ID)
	if err != nil {
		t.Fatalf("attachments after reopen: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("attachments after reopen = %d, want 2", len(list))
	}
	byID := map[string]core.Attachment{}
	for _, attachment := range list {
		byID[attachment.ID] = attachment
	}
	if got, ok := byID[embedded.ID]; !ok || !got.Equal(embedded) {
		t.Errorf("embedded attachment after reopen = %+v, want %+v", got, embedded)
	}
	if got, ok := byID[linked.ID]; !ok || !got.Equal(linked) {
		t.Errorf("linked attachment after reopen = %+v, want %+v", got, linked)
	}
	path, err := svc.AttachmentPath(f.t.Context(), embedded.ID)
	if err != nil || path != f.blobPath(embedded.SHA256) {
		t.Errorf("embedded path after reopen = %q, err %v", path, err)
	}
	path, err = svc.AttachmentPath(f.t.Context(), linked.ID)
	if err != nil || path != linkedSrc {
		t.Errorf("linked path after reopen = %q, err %v", path, err)
	}
}

func TestAddAttachmentValidatesInputs(t *testing.T) {
	f := newFixture(t)
	task := f.createTask("校验")
	dir := t.TempDir()
	file := writeSourceFile(t, dir, "a.txt", "valid")

	if _, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{}); !errors.Is(err, core.ErrAttachmentPathRequired) {
		t.Errorf("empty path err = %v, want ErrAttachmentPathRequired", err)
	}
	if _, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{Path: filepath.Join(dir, "missing.txt")}); !errors.Is(err, core.ErrAttachmentMissing) {
		t.Errorf("missing file err = %v, want ErrAttachmentMissing", err)
	}
	if _, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{Path: dir}); !errors.Is(err, core.ErrAttachmentNotFile) {
		t.Errorf("directory err = %v, want ErrAttachmentNotFile", err)
	}
	if _, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{Path: file, Mode: core.AttachmentMode("bogus")}); !errors.Is(err, core.ErrInvalidAttachmentMode) {
		t.Errorf("invalid mode err = %v, want ErrInvalidAttachmentMode", err)
	}
	if _, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{Data: []byte("x"), Mode: core.AttachmentLinked}); !errors.Is(err, core.ErrInvalidAttachmentMode) {
		t.Errorf("linked data err = %v, want ErrInvalidAttachmentMode", err)
	}

	deleted := f.createTask("已删除")
	if _, err := f.svc.DeleteTask(f.t.Context(), deleted.ID); err != nil {
		t.Fatalf("delete task: %v", err)
	}
	if _, err := f.svc.AddAttachment(f.t.Context(), deleted.ID, core.NewAttachment{Path: file}); !errors.Is(err, core.ErrNotFound) {
		t.Errorf("add to deleted task err = %v, want ErrNotFound", err)
	}

	attachment := f.addEmbedded(task.ID, file)
	if _, err := f.svc.UpdateAttachmentMode(f.t.Context(), attachment.ID, core.AttachmentLinked); err != nil {
		t.Fatalf("switch to linked: %v", err)
	}
	if err := os.Remove(file); err != nil {
		t.Fatalf("remove file: %v", err)
	}
	// The blob from the earlier embedded record still exists, so switching
	// back succeeds without the original file.
	if _, err := f.svc.UpdateAttachmentMode(f.t.Context(), attachment.ID, core.AttachmentEmbedded); err != nil {
		t.Fatalf("switch back to embedded with blob present: %v", err)
	}
	if _, err := os.Stat(f.blobPath(attachment.SHA256)); err != nil {
		t.Errorf("blob missing after switch back to embedded: %v", err)
	}

	// A linked Attachment with no blob cannot become embedded once its
	// original file is gone.
	goneSrc := writeSourceFile(t, dir, "gone.txt", "gone content")
	linked, err := f.svc.AddAttachment(f.t.Context(), task.ID, core.NewAttachment{
		Path: goneSrc,
		Mode: core.AttachmentLinked,
	})
	if err != nil {
		t.Fatalf("add linked attachment: %v", err)
	}
	if err := os.Remove(goneSrc); err != nil {
		t.Fatalf("remove linked source: %v", err)
	}
	if _, err := f.svc.UpdateAttachmentMode(f.t.Context(), linked.ID, core.AttachmentEmbedded); !errors.Is(err, core.ErrAttachmentMissing) {
		t.Errorf("linked to embedded with missing source err = %v, want ErrAttachmentMissing", err)
	}
}
