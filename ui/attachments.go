package ui

import (
	"context"
	"errors"
	"fmt"
	"log"
	"path/filepath"

	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"

	"todo/core"
)

// AttachmentHost is the OS side of Attachments: choosing files, reading a
// pasted image and opening a file with the system's default application.
// platform.AttachmentHost is the production implementation; tests supply a
// fake.
type AttachmentHost interface {
	PickFiles() ([]string, error)
	ReadClipboardImage() ([]byte, error)
	OpenFile(path string) error
}

const (
	attachmentThumbnailSide = 64
	pastedImageName         = "粘贴图片.png"
)

// pendingAttachment is a file waiting for the user to confirm adding it
// despite being over 50 MB.
type pendingAttachment struct {
	taskID string
	in     core.NewAttachment
}

func attachmentsEqual(a, b []core.Attachment) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}

// loadAttachments reads the selected Task's Attachments and builds image
// thumbnails before the details panel renders them. Thumbnail bytes come from
// core, which caches them by content hash and size.
func (a *App) loadAttachments(taskID string) {
	if taskID == "" {
		a.thumbnails = map[string]*mui.Bitmap{}
		a.attachments.Set(nil)
		return
	}
	ctx := context.Background()
	list, err := a.svc.Attachments(ctx, taskID)
	if err != nil {
		log.Printf("ui: load attachments: %v", err)
		a.thumbnails = map[string]*mui.Bitmap{}
		a.attachments.Set(nil)
		return
	}
	thumbnails := make(map[string]*mui.Bitmap, len(list))
	for _, attachment := range list {
		if !attachment.IsImage() {
			continue
		}
		data, err := a.svc.AttachmentThumbnail(ctx, attachment.ID, attachmentThumbnailSide)
		if err != nil {
			log.Printf("ui: attachment thumbnail %s: %v", attachment.ID, err)
			continue
		}
		bitmap, err := mui.DecodeBitmapScaled(data, attachmentThumbnailSide)
		if err != nil {
			log.Printf("ui: decode attachment thumbnail %s: %v", attachment.ID, err)
			continue
		}
		thumbnails[attachment.ID] = bitmap
	}
	a.thumbnails = thumbnails
	a.attachments.Set(list)
}

// attachmentsSection is the details panel's Attachment area: the add and
// paste buttons, the linked-mode choice for new files, and each Attachment
// with its name, size, mode tag, thumbnail and mode switch.
func (a *App) attachmentsSection() {
	mui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		mui.Row().
			Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Wrap(true)).
			Children(func() {
				mui.Text("附件").Style(mutedStyle)
				mui.Button("添加附件").OnClick(a.pickAttachments)
				mui.Button("粘贴图片").OnClick(a.pasteImage)
			})
		mui.Checkbox(a.linkNewAttachments, "仅链接（不复制文件）")
		list := mui.NewMemoFunc(func() []core.Attachment {
			return a.attachments.Get()
		}, attachmentsEqual)
		mui.For(list, func(attachment core.Attachment) string { return attachment.ID }, a.attachmentRow)
		mui.Show(func() bool { return len(list.Get()) == 0 }, func() {
			mui.Text("暂无附件").Style(mutedStyle)
		})
	})
}

func (a *App) attachmentRow(attachment core.Attachment) {
	row := mui.Row().
		Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Gap(8),
			s.Padding(4, 6),
			s.Radius(6),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		).
		Label("打开附件：" + attachment.OriginalName).
		OnClick(func() { a.openAttachment(attachment) })
	row.Children(func() {
		if bitmap := a.thumbnails[attachment.ID]; bitmap != nil {
			mui.Image(bitmap).
				Fit(mui.Contain).
				Label("缩略图："+attachment.OriginalName).
				Style(s.Width(attachmentThumbnailSide), s.Height(attachmentThumbnailSide), s.NoShrink(true), s.Radius(4))
		}
		mui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			mui.Text(attachment.OriginalName).Style(s.FontSize(13), s.NoWrap(true))
			mui.Row().
				Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Wrap(true)).
				Children(func() {
					mui.Text(formatAttachmentSize(attachment.SizeBytes)).Style(mutedStyle)
					mui.Text(attachmentModeLabel(attachment.Mode)).Style(mutedStyle)
					if attachment.Mode == core.AttachmentLinked || attachment.SourcePath != "" {
						label := "改为仅链接"
						if attachment.Mode == core.AttachmentLinked {
							label = "改为复制入库"
						}
						mui.Button(label).
							Label(label+"："+attachment.OriginalName).
							OnClick(func() { a.switchAttachmentMode(attachment) }).
							Style(s.Padding(2, 6), s.FontSize(11), s.NoShrink(true))
					}
				})
		})
	})
}

func formatAttachmentSize(size int64) string {
	switch {
	case size < 1024:
		return fmt.Sprintf("%d B", size)
	case size < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(size)/1024)
	default:
		return fmt.Sprintf("%.1f MB", float64(size)/(1024*1024))
	}
}

func attachmentModeLabel(mode core.AttachmentMode) string {
	switch mode {
	case core.AttachmentLinked:
		return "仅链接"
	default:
		return "复制入库"
	}
}

func (a *App) pickAttachments() {
	taskID := a.selected.Peek()
	if taskID == "" {
		return
	}
	if a.host == nil {
		a.showAttachmentNotice("无法选择文件", "未配置文件选择器")
		return
	}
	paths, err := a.host.PickFiles()
	if err != nil {
		log.Printf("ui: pick attachment files: %v", err)
		a.showAttachmentNotice("无法选择文件", err.Error())
		return
	}
	if len(paths) == 0 {
		return
	}
	a.addFilesToTask(taskID, paths)
}

func (a *App) pasteImage() {
	taskID := a.selected.Peek()
	if taskID == "" {
		return
	}
	if a.host == nil {
		a.showAttachmentNotice("无法粘贴图片", "剪贴板不可用")
		return
	}
	data, err := a.host.ReadClipboardImage()
	if err != nil || len(data) == 0 {
		if err != nil {
			log.Printf("ui: read clipboard image: %v", err)
		}
		a.showAttachmentNotice("无法粘贴图片", "剪贴板里没有图片")
		return
	}
	in := core.NewAttachment{
		Data:         data,
		OriginalName: pastedImageName,
		Mode:         core.AttachmentEmbedded,
	}
	if _, err := a.svc.AddAttachment(context.Background(), taskID, in); err != nil {
		a.handleAddAttachmentError(taskID, in, err)
		return
	}
	a.loadAttachments(taskID)
}

func (a *App) addFilesToTask(taskID string, paths []string) {
	if taskID == "" || len(paths) == 0 {
		return
	}
	if a.selected.Peek() != taskID {
		a.selected.Set(taskID)
	}
	mode := core.AttachmentEmbedded
	if a.linkNewAttachments.Peek() {
		mode = core.AttachmentLinked
	}
	added := false
	for _, path := range paths {
		in := core.NewAttachment{Path: path, Mode: mode}
		if _, err := a.svc.AddAttachment(context.Background(), taskID, in); err != nil {
			a.handleAddAttachmentError(taskID, in, err)
			continue
		}
		added = true
	}
	if added || a.selected.Peek() == taskID {
		a.loadAttachments(taskID)
	}
}

func (a *App) handleAddAttachmentError(taskID string, in core.NewAttachment, err error) {
	if errors.Is(err, core.ErrAttachmentTooLarge) {
		a.pendingLarge = append(a.pendingLarge, pendingAttachment{taskID: taskID, in: in})
		a.showNextLargePrompt()
		return
	}
	log.Printf("ui: add attachment: %v", err)
	if errors.Is(err, core.ErrAttachmentMissing) {
		a.showAttachmentNotice("无法添加附件", "原文件不存在："+in.Path)
		return
	}
	a.showAttachmentNotice("无法添加附件", err.Error())
}

func (a *App) showNextLargePrompt() {
	if a.largePrompt.Peek() || len(a.pendingLarge) == 0 {
		return
	}
	pending := a.pendingLarge[0]
	name := pending.in.OriginalName
	if name == "" {
		name = filepath.Base(pending.in.Path)
	}
	a.largePromptName.Set(name)
	a.largePrompt.Set(true)
}

func (a *App) confirmLargeAttachment() {
	if len(a.pendingLarge) == 0 {
		a.largePrompt.Set(false)
		return
	}
	pending := a.pendingLarge[0]
	a.pendingLarge = a.pendingLarge[1:]
	a.largePrompt.Set(false)
	pending.in.ConfirmLarge = true
	if _, err := a.svc.AddAttachment(context.Background(), pending.taskID, pending.in); err != nil {
		a.handleAddAttachmentError(pending.taskID, pending.in, err)
	} else {
		a.loadAttachments(pending.taskID)
	}
	a.showNextLargePrompt()
}

func (a *App) cancelLargeAttachment() {
	if len(a.pendingLarge) > 0 {
		a.pendingLarge = a.pendingLarge[1:]
	}
	a.largePrompt.Set(false)
	a.showNextLargePrompt()
}

func (a *App) openAttachment(attachment core.Attachment) {
	path, err := a.svc.AttachmentPath(context.Background(), attachment.ID)
	if err != nil {
		log.Printf("ui: open attachment %s: %v", attachment.ID, err)
		if errors.Is(err, core.ErrAttachmentMissing) {
			detail := attachment.SourcePath
			if detail == "" {
				detail = attachment.OriginalName
			}
			a.showAttachmentNotice("无法打开附件", "原文件不存在："+detail)
			return
		}
		a.showAttachmentNotice("无法打开附件", err.Error())
		return
	}
	if a.host == nil {
		a.showAttachmentNotice("无法打开附件", "未配置默认程序打开")
		return
	}
	if err := a.host.OpenFile(path); err != nil {
		log.Printf("ui: open attachment %s: %v", attachment.ID, err)
		a.showAttachmentNotice("无法打开附件", err.Error())
	}
}

func (a *App) switchAttachmentMode(attachment core.Attachment) {
	target := core.AttachmentEmbedded
	if attachment.Mode == core.AttachmentEmbedded {
		target = core.AttachmentLinked
	}
	if _, err := a.svc.UpdateAttachmentMode(context.Background(), attachment.ID, target); err != nil {
		log.Printf("ui: switch attachment mode: %v", err)
		if errors.Is(err, core.ErrAttachmentMissing) {
			a.showAttachmentNotice("无法切换模式", "原文件不存在："+attachment.SourcePath)
			return
		}
		a.showAttachmentNotice("无法切换模式", err.Error())
		return
	}
	if taskID := a.selected.Peek(); taskID != "" {
		a.loadAttachments(taskID)
	}
}

func (a *App) showAttachmentNotice(title, message string) {
	a.attachmentNoticeTop.Set(title)
	a.attachmentNoticeMsg.Set(message)
	a.attachmentNotice.Set(true)
}

// attachmentDialogs are the two prompts the Attachment area raises: the
// confirmation for a file over 50 MB, and a notice such as a linked
// Attachment whose original file is missing.
func (a *App) attachmentDialogs() {
	mui.AlertDialog(
		a.largePrompt,
		"文件过大",
		func() string {
			return fmt.Sprintf("文件「%s」超过 %d MB，仍要添加吗？",
				a.largePromptName.Get(), core.AttachmentSizeWarningThreshold/(1024*1024))
		},
		mui.AlertButton{Label: "仍然添加", OnClick: a.confirmLargeAttachment},
		mui.AlertButton{Label: "取消", OnClick: a.cancelLargeAttachment},
	)
	mui.AlertDialog(
		a.attachmentNotice,
		a.attachmentNoticeTop,
		a.attachmentNoticeMsg,
		mui.AlertButton{Label: "知道了"},
	)
}
