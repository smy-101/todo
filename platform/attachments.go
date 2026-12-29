package platform

import (
	"errors"

	"github.com/egoist/mygo"
)

// ErrNoClipboardImage reports that the system clipboard holds no image to
// paste.
var ErrNoClipboardImage = errors.New("platform: clipboard has no image")

// AttachmentHost is the thin OS wrapper the Attachment UI calls: choosing
// files with the system file dialog, reading an image from the clipboard,
// and opening a file with the system's default application. Business rules
// live in core; this only wires the OS to callbacks.
type AttachmentHost struct{}

// NewAttachmentHost returns the production AttachmentHost over mygo's native
// dialogs, clipboard and shell.
func NewAttachmentHost() *AttachmentHost {
	return &AttachmentHost{}
}

// PickFiles opens the system file dialog and returns the chosen paths, or
// nil when the user cancels. Several files may be chosen at once.
func (*AttachmentHost) PickFiles() ([]string, error) {
	return mygo.Dialog.Open(mygo.OpenDialogOptions{
		Title:    "选择附件",
		Multiple: true,
	})
}

// ReadClipboardImage returns the image on the clipboard as PNG bytes, or
// ErrNoClipboardImage when there is none. mygo reads and converts the
// platform's clipboard image formats (DIB/BITMAP on Windows, TIFF on macOS,
// image/png on Linux) to PNG itself.
func (*AttachmentHost) ReadClipboardImage() ([]byte, error) {
	data := mygo.Clipboard.ReadImage()
	if len(data) == 0 {
		return nil, ErrNoClipboardImage
	}
	return data, nil
}

// OpenFile opens path with the system's default application for it.
func (*AttachmentHost) OpenFile(path string) error {
	return mygo.Shell.OpenPath(path)
}
