package ui_test

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"

	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// fakeAttachmentHost stands in for the OS side of Attachments so tests can
// choose files, paste an image and observe what the app asks to open without
// a window or a real dialog.
type fakeAttachmentHost struct {
	pickPaths      []string
	pickErr        error
	picks          int
	clipboardImage []byte
	clipboardErr   error
	opened         []string
	openErr        error
}

func (f *fakeAttachmentHost) PickFiles() ([]string, error) {
	f.picks++
	return f.pickPaths, f.pickErr
}

func (f *fakeAttachmentHost) ReadClipboardImage() ([]byte, error) {
	return f.clipboardImage, f.clipboardErr
}

func (f *fakeAttachmentHost) OpenFile(path string) error {
	f.opened = append(f.opened, path)
	return f.openErr
}

func (h *harness) attachments(taskID string) []core.Attachment {
	h.t.Helper()
	list, err := h.svc.Attachments(context.Background(), taskID)
	if err != nil {
		h.t.Fatalf("attachments of %s: %v", taskID, err)
	}
	return list
}

func writeTestFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func writeTestPNG(t *testing.T, dir, name string, width, height int, c color.RGBA) (string, []byte) {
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
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path, buf.Bytes()
}

func expectedSizeLabel(size int64) string {
	switch {
	case size < 1024:
		return fmt.Sprintf("%d B", size)
	case size < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(size)/1024)
	default:
		return fmt.Sprintf("%.1f MB", float64(size)/(1024*1024))
	}
}

func TestDropFilesOnTaskRowAndDetailsAreaAddsAttachments(t *testing.T) {
	h := newHarness(t)
	task := h.addTask("带附件任务")
	dir := t.TempDir()
	fileA := writeTestFile(t, dir, "a.txt", "hello attach")
	fileB := writeTestFile(t, dir, "b.txt", "bravo")

	row, ok := h.tt.Find("带附件任务")
	if !ok {
		t.Fatalf("task row missing; texts %q", h.tt.Texts())
	}
	if !h.tt.DropFiles(row.Center(), fileA) {
		t.Fatal("task row did not take the dropped file")
	}
	list := h.attachments(task.ID)
	if len(list) != 1 || list[0].OriginalName != "a.txt" {
		t.Fatalf("attachments after row drop = %+v, want a.txt", list)
	}
	if !h.tt.HasExactText("a.txt") {
		t.Fatalf("dropped attachment not shown in details; texts %q", h.tt.Texts())
	}
	if !h.tt.HasExactText("12 B") || !h.tt.HasExactText("复制入库") {
		t.Fatalf("attachment size or mode tag missing; texts %q", h.tt.Texts())
	}

	details, ok := h.tt.Find("详情")
	if !ok {
		t.Fatalf("details panel missing; texts %q", h.tt.Texts())
	}
	if !h.tt.DropFiles(details.Center(), fileB) {
		t.Fatal("details area did not take the dropped file")
	}
	list = h.attachments(task.ID)
	if len(list) != 2 {
		t.Fatalf("attachments after details drop = %d, want 2", len(list))
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		if !h.tt.HasExactText(name) {
			t.Errorf("details is missing attachment %q; texts %q", name, h.tt.Texts())
		}
	}
	h.noUntracked()
}

func TestChooseFileButtonAndPasteImageAddAttachments(t *testing.T) {
	h := newHarness(t)
	task := h.addTask("附件任务")
	if err := h.tt.Click("附件任务"); err != nil {
		t.Fatalf("select task: %v", err)
	}

	dir := t.TempDir()
	txtPath := writeTestFile(t, dir, "report.txt", "hello attach")
	h.host.pickPaths = []string{txtPath}
	if err := h.tt.Click("添加附件"); err != nil {
		t.Fatalf("click add attachment: %v", err)
	}
	list := h.attachments(task.ID)
	if len(list) != 1 || list[0].OriginalName != "report.txt" {
		t.Fatalf("attachments after choosing file = %+v, want report.txt", list)
	}
	if h.host.picks != 1 {
		t.Errorf("PickFiles calls = %d, want 1", h.host.picks)
	}
	if !h.tt.HasExactText("report.txt") {
		t.Errorf("chosen attachment not shown; texts %q", h.tt.Texts())
	}

	_, pngData := writeTestPNG(t, dir, "source.png", 4, 4, color.RGBA{R: 255, A: 255})
	h.host.clipboardImage = pngData
	if err := h.tt.Click("粘贴图片"); err != nil {
		t.Fatalf("click paste image: %v", err)
	}
	list = h.attachments(task.ID)
	if len(list) != 2 {
		t.Fatalf("attachments after paste = %d, want 2", len(list))
	}
	var pasted core.Attachment
	for _, attachment := range list {
		if attachment.OriginalName == "粘贴图片.png" {
			pasted = attachment
		}
	}
	if pasted.ID == "" || pasted.MIMEType != "image/png" || pasted.Mode != core.AttachmentEmbedded {
		t.Errorf("pasted attachment = %+v, want embedded image/png 粘贴图片.png", pasted)
	}
	if !h.tt.HasExactText("粘贴图片.png") {
		t.Errorf("pasted attachment not shown; texts %q", h.tt.Texts())
	}

	// Ctrl+V (Cmd+V in mygo) pastes the clipboard image too when a task is
	// selected and no text field has the focus.
	_, otherPNG := writeTestPNG(t, dir, "other.png", 3, 3, color.RGBA{B: 220, A: 255})
	h.host.clipboardImage = otherPNG
	h.tt.Key(mui.Cmd, mui.KeyV)
	if got := len(h.attachments(task.ID)); got != 3 {
		t.Errorf("attachments after Ctrl+V = %d, want 3", got)
	}

	h.host.clipboardImage = nil
	if err := h.tt.Click("粘贴图片"); err != nil {
		t.Fatalf("click paste with empty clipboard: %v", err)
	}
	if !h.tt.HasText("剪贴板里没有图片") {
		t.Errorf("empty clipboard notice missing; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("知道了"); err != nil {
		t.Fatalf("dismiss notice: %v", err)
	}
	h.noUntracked()
}

func TestAttachmentShowsNameSizeModeThumbnailAndOpensWithDefaultApp(t *testing.T) {
	h := newHarness(t)
	task := h.addTask("图片任务")
	dir := t.TempDir()
	pngPath, pngData := writeTestPNG(t, dir, "pic.png", 200, 100, color.RGBA{R: 220, G: 30, B: 30, A: 255})
	if err := h.tt.Click("图片任务"); err != nil {
		t.Fatalf("select task: %v", err)
	}
	h.host.pickPaths = []string{pngPath}
	if err := h.tt.Click("添加附件"); err != nil {
		t.Fatalf("click add attachment: %v", err)
	}

	if !h.tt.HasExactText("pic.png") {
		t.Errorf("attachment name missing; texts %q", h.tt.Texts())
	}
	if size := expectedSizeLabel(int64(len(pngData))); !h.tt.HasExactText(size) {
		t.Errorf("attachment size %q missing; texts %q", size, h.tt.Texts())
	}
	if !h.tt.HasExactText("复制入库") {
		t.Errorf("attachment mode tag missing; texts %q", h.tt.Texts())
	}

	thumb, ok := h.tt.Find("缩略图：pic.png")
	if !ok {
		t.Fatalf("image thumbnail missing; texts %q", h.tt.Texts())
	}
	pixel := h.tt.Image().RGBAAt(int(thumb.Center().X), int(thumb.Center().Y))
	if pixel.R < 180 || pixel.G > 80 || pixel.B > 80 {
		t.Errorf("thumbnail center pixel = %+v, want the image's red", pixel)
	}

	if err := h.tt.Click("打开附件：pic.png"); err != nil {
		t.Fatalf("click attachment: %v", err)
	}
	list := h.attachments(task.ID)
	if len(list) != 1 {
		t.Fatalf("attachments = %d, want 1", len(list))
	}
	wantPath, err := h.svc.AttachmentPath(context.Background(), list[0].ID)
	if err != nil {
		t.Fatalf("attachment path: %v", err)
	}
	if !slices.Equal(h.host.opened, []string{wantPath}) {
		t.Errorf("opened = %v, want [%s]", h.host.opened, wantPath)
	}
	if wantPath == pngPath {
		t.Errorf("embedded attachment opened the original path %s instead of its blob", pngPath)
	}
	if _, err := os.Stat(wantPath); err != nil {
		t.Errorf("opened blob missing: %v", err)
	}
	h.noUntracked()
}

func TestLargeAttachmentPromptsAndAddsAfterConfirmation(t *testing.T) {
	h := newHarness(t)
	task := h.addTask("大文件任务")
	path := filepath.Join(t.TempDir(), "big.bin")
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create big file: %v", err)
	}
	if err := f.Truncate(core.AttachmentSizeWarningThreshold + 1); err != nil {
		_ = f.Close()
		t.Fatalf("truncate big file: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close big file: %v", err)
	}

	row, ok := h.tt.Find("大文件任务")
	if !ok {
		t.Fatalf("task row missing; texts %q", h.tt.Texts())
	}
	if !h.tt.DropFiles(row.Center(), path) {
		t.Fatal("task row did not take the dropped large file")
	}
	if got := h.attachments(task.ID); len(got) != 0 {
		t.Fatalf("large file was added before confirmation: %+v", got)
	}
	if !h.tt.HasText("超过 50 MB") || !h.tt.HasText("big.bin") {
		t.Fatalf("large-file prompt missing; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("仍然添加"); err != nil {
		t.Fatalf("confirm large attachment: %v", err)
	}
	list := h.attachments(task.ID)
	if len(list) != 1 || list[0].OriginalName != "big.bin" || list[0].SizeBytes != core.AttachmentSizeWarningThreshold+1 {
		t.Fatalf("attachments after confirmation = %+v, want big.bin over 50 MB", list)
	}
	if !h.tt.HasExactText("big.bin") {
		t.Errorf("confirmed large attachment not shown; texts %q", h.tt.Texts())
	}
	h.noUntracked()
}

func TestLinkedAttachmentMissingSourcePromptsAndModeCanSwitch(t *testing.T) {
	h := newHarness(t)
	task := h.addTask("链接任务")
	dir := t.TempDir()
	source := writeTestFile(t, dir, "linked.txt", "linked content")
	if err := h.tt.Click("链接任务"); err != nil {
		t.Fatalf("select task: %v", err)
	}
	if err := h.tt.Click("仅链接（不复制文件）"); err != nil {
		t.Fatalf("choose linked mode: %v", err)
	}
	if !h.tt.Checked("仅链接（不复制文件）") {
		t.Fatal("linked-mode checkbox is not checked")
	}
	h.host.pickPaths = []string{source}
	if err := h.tt.Click("添加附件"); err != nil {
		t.Fatalf("add linked attachment: %v", err)
	}
	list := h.attachments(task.ID)
	if len(list) != 1 {
		t.Fatalf("attachments = %d, want 1", len(list))
	}
	att := list[0]
	if att.Mode != core.AttachmentLinked || att.SourcePath != source {
		t.Fatalf("linked attachment = %+v, want linked to %s", att, source)
	}
	if !h.tt.HasExactText("仅链接") {
		t.Errorf("linked mode tag missing; texts %q", h.tt.Texts())
	}
	blobPath := filepath.Join(h.attachmentsDir, att.SHA256[:2], att.SHA256)
	if _, err := os.Stat(blobPath); !os.IsNotExist(err) {
		t.Errorf("linked attachment copied a blob at %s: err = %v", blobPath, err)
	}
	if err := h.tt.Click("打开附件：linked.txt"); err != nil {
		t.Fatalf("open linked attachment: %v", err)
	}
	if !slices.Equal(h.host.opened, []string{source}) {
		t.Errorf("opened = %v, want linked original %s", h.host.opened, source)
	}

	if err := os.Remove(source); err != nil {
		t.Fatalf("remove linked source: %v", err)
	}
	if err := h.tt.Click("打开附件：linked.txt"); err != nil {
		t.Fatalf("click linked attachment with missing source: %v", err)
	}
	if !slices.Equal(h.host.opened, []string{source}) {
		t.Errorf("missing linked source was opened: %v", h.host.opened)
	}
	if !h.tt.HasText("原文件不存在") {
		t.Errorf("missing-source notice missing; texts %q", h.tt.Texts())
	}
	if err := h.tt.Click("知道了"); err != nil {
		t.Fatalf("dismiss missing-source notice: %v", err)
	}

	if err := os.WriteFile(source, []byte("linked content"), 0o644); err != nil {
		t.Fatalf("recreate linked source: %v", err)
	}
	if err := h.tt.Click("改为复制入库：linked.txt"); err != nil {
		t.Fatalf("switch attachment to embedded: %v", err)
	}
	list = h.attachments(task.ID)
	if list[0].Mode != core.AttachmentEmbedded {
		t.Fatalf("mode after switch = %q, want embedded", list[0].Mode)
	}
	if !h.tt.HasExactText("复制入库") {
		t.Errorf("embedded mode tag missing after switch; texts %q", h.tt.Texts())
	}
	if err := os.Remove(source); err != nil {
		t.Fatalf("remove original after embedding: %v", err)
	}
	if err := h.tt.Click("打开附件：linked.txt"); err != nil {
		t.Fatalf("open embedded attachment: %v", err)
	}
	wantPath, err := h.svc.AttachmentPath(context.Background(), list[0].ID)
	if err != nil {
		t.Fatalf("attachment path after switch: %v", err)
	}
	if len(h.host.opened) != 2 || h.host.opened[1] != wantPath {
		t.Errorf("opened = %v, want second open %s", h.host.opened, wantPath)
	}
	if wantPath == source {
		t.Errorf("embedded attachment opened the removed original %s", source)
	}
	h.noUntracked()
}

func TestSoftDeletingTaskHidesAttachmentsAndRestoreShowsThem(t *testing.T) {
	h := newHarness(t)
	task := h.addTask("待删任务")
	file := writeTestFile(t, t.TempDir(), "note.txt", "hello attach")
	if err := h.tt.Click("待删任务"); err != nil {
		t.Fatalf("select task: %v", err)
	}
	h.host.pickPaths = []string{file}
	if err := h.tt.Click("添加附件"); err != nil {
		t.Fatalf("add attachment: %v", err)
	}
	if !h.tt.HasExactText("note.txt") {
		t.Fatalf("attachment not shown before delete; texts %q", h.tt.Texts())
	}

	h.tt.Key(0, mui.KeyDelete)
	if h.tt.HasText("note.txt") {
		t.Errorf("attachment still shown after deleting the task; texts %q", h.tt.Texts())
	}
	if got := h.attachments(task.ID); len(got) != 0 {
		t.Errorf("attachments after delete = %+v, want none visible", got)
	}

	if _, err := h.svc.RestoreTask(context.Background(), task.ID); err != nil {
		t.Fatalf("restore task: %v", err)
	}
	h.app.Reload()
	h.tt.Frame()
	if err := h.tt.Click("待删任务"); err != nil {
		t.Fatalf("select restored task: %v", err)
	}
	if !h.tt.HasExactText("note.txt") {
		t.Errorf("attachment missing after restore; texts %q", h.tt.Texts())
	}
	list := h.attachments(task.ID)
	if len(list) != 1 {
		t.Fatalf("attachments after restore = %d, want 1", len(list))
	}
	path, err := h.svc.AttachmentPath(context.Background(), list[0].ID)
	if err != nil {
		t.Fatalf("restored attachment path: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("restored attachment blob missing: %v", err)
	}
	h.noUntracked()
}
