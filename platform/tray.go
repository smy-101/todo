// Package platform is the thin OS wrapper around mygo's desktop APIs: the
// persistent tray icon, the global Quick Capture shortcut, and later
// notifications, file dialogs, opening files and autostart. Business rules
// live in core; this package only wires the OS to callbacks.
package platform

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"runtime"

	"github.com/egoist/mygo"
)

// TrayActions are the three things the persistent tray icon's menu does.
type TrayActions struct {
	OpenMain     func()
	QuickCapture func()
	Quit         func()
}

// Tray is the persistent tray icon with the 打开主窗口 / 快速捕获 / 退出 menu.
type Tray struct {
	tray *mygo.Tray
}

// NewTray shows the tray icon. It must be called once the mygo app is ready.
func NewTray(actions TrayActions) (*Tray, error) {
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "todo",
		Icon:           trayIconPNG(),
		IconIsTemplate: runtime.GOOS == "darwin",
		ToolTip:        "Todo",
		Menu:           mygo.NewMenu(trayMenuItems(actions)),
	})
	if err != nil {
		return nil, err
	}
	return &Tray{tray: tray}, nil
}

// Destroy removes the tray icon.
func (t *Tray) Destroy() {
	if t != nil && t.tray != nil {
		t.tray.Destroy()
	}
}

// trayMenuItems is the tray menu template: exactly three items, in order,
// routed to the app's callbacks.
func trayMenuItems(actions TrayActions) []*mygo.MenuItem {
	call := func(fn func()) {
		if fn != nil {
			fn()
		}
	}
	return []*mygo.MenuItem{
		{ID: "open-main", Label: "打开主窗口", Click: func(*mygo.MenuItem, *mygo.Window) {
			call(actions.OpenMain)
		}},
		{ID: "quick-capture", Label: "快速捕获", Click: func(*mygo.MenuItem, *mygo.Window) {
			call(actions.QuickCapture)
		}},
		{ID: "quit", Label: "退出", Click: func(*mygo.MenuItem, *mygo.Window) {
			call(actions.Quit)
		}},
	}
}

// trayIconPNG draws a ticked box: black on transparent where the system
// tints template icons (macOS), blue elsewhere so it reads on light and dark
// taskbars.
func trayIconPNG() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	ink := color.NRGBA{R: 79, G: 124, B: 255, A: 255}
	if runtime.GOOS == "darwin" {
		ink = color.NRGBA{A: 255}
	}
	for _, r := range []image.Rectangle{
		image.Rect(5, 5, 27, 8), image.Rect(5, 24, 27, 27), // the box
		image.Rect(5, 8, 8, 24), image.Rect(24, 8, 27, 24),
		image.Rect(11, 16, 14, 19), image.Rect(14, 19, 17, 22), // the tick
		image.Rect(17, 12, 20, 19), image.Rect(20, 9, 23, 12),
	} {
		draw.Draw(img, r, image.NewUniform(ink), image.Point{}, draw.Src)
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}
