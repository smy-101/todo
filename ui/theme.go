package ui

import (
	s "github.com/egoist/mygo/style"
	mui "github.com/egoist/mygo/ui"
)

// This file is the look of the window, "quiet Swiss": neutral black, white
// and gray, one accent (a warm terracotta), 8 DIP corners, 1 DIP hairlines,
// a fixed type scale and quiet rows and headers. Every color the shell
// paints comes from here, either a color of the theme (style.Palette, which
// follows the window's light or dark theme) or a LightDark pair of the few
// colors the theme has no room for (ExtraColors). Sizes come from the
// constants below, so that nothing else in the package hard-codes a radius,
// a font size or a spacing.
//
// LightAppTheme and DarkAppTheme derive from mygo's LightTheme and
// DarkTheme: the widgets keep the metrics those were made for (Spacing 4,
// focus ring 2 DIPs wide, 1 DIP outside the control) and only the colors,
// the 8 DIP radius and the menu highlight change. The text pairs the
// window paints with meet WCAG AA (4.5:1) in both themes; theme_test.go
// computes the ratios.

// Design tokens: radii in DIPs.
const (
	// radiusControl rounds buttons, inputs, popovers, dialogs and cards,
	// through the theme's Radius, which the built-in controls follow.
	radiusControl float32 = 8
	// radiusRow rounds list rows and other quiet hoverable rows.
	radiusRow float32 = 6
	// radiusChip rounds date chips and status badges.
	radiusChip float32 = 4
)

// Design tokens: the type scale, in DIPs.
const (
	// fontTitle is a View's heading in the page header.
	fontTitle float32 = 18
	// fontSubtitle is a dialog title, the details panel's title and a
	// Weekly Review block's title.
	fontSubtitle float32 = 15
	// fontBody is the theme's FontSize: task titles and controls.
	fontBody float32 = 14
	// fontSmall is secondary text: descriptions, review rows.
	fontSmall float32 = 13
	// fontCaption is muted text, chips, badges and group titles.
	fontCaption float32 = 12
	// fontMicro is the smallest text: project dates in the sidebar, log
	// timestamps.
	fontMicro float32 = 11
)

// Design tokens: spacing, all multiples of 4 (the theme's Spacing).
const (
	space1 float32 = 4
	space2 float32 = 8
	space3 float32 = 12
	space4 float32 = 16
)

// ExtraColors are the colors of the look that a Theme has no field for.
// Each is given for the light and the dark theme; the colorLayer and
// other variables below show the right one as the window's theme does.
type ExtraColors struct {
	// Layer fills the sidebar and the details panel: one step from the
	// Background, so that they read as a layer under the list.
	Layer s.Color
	// Chip fills a date chip on a row or a header.
	Chip s.Color
	// DangerSoft fills an Overdue badge under the Danger text.
	DangerSoft s.Color
	// AccentSoft fills the chosen row of the task list and the chosen item
	// of the sidebar, in place of the accent, which would be loud there.
	AccentSoft s.Color
	// AccentOnSoft is the accent as text or an icon on AccentSoft, where
	// the accent itself would not stand out enough: darker in the light
	// theme, lighter in the dark one, 4.5:1 on it in both.
	AccentOnSoft s.Color
}

var (
	lightExtra = ExtraColors{
		Layer:        s.Hex("#F3F2EE"),
		Chip:         s.Hex("#EFEDE8"),
		DangerSoft:   s.Hex("#FBEAE6"),
		AccentSoft:   s.Hex("#F6E7DF"),
		AccentOnSoft: s.Hex("#9F4925"),
	}
	darkExtra = ExtraColors{
		Layer:        s.Hex("#1A1A1F"),
		Chip:         s.Hex("#2A2A31"),
		DangerSoft:   s.Hex("#3A2420"),
		AccentSoft:   s.Hex("#33241E"),
		AccentOnSoft: s.Hex("#D97A4E"),
	}
)

// LightExtras and DarkExtras expose the extra colors of each theme, for
// tests that compute their contrast.
var (
	LightExtras = lightExtra
	DarkExtras  = darkExtra
)

// The extra colors as the window's theme shows them; made once, as
// style.LightDark asks.
var (
	colorLayer        = s.LightDark(lightExtra.Layer, darkExtra.Layer)
	colorChip         = s.LightDark(lightExtra.Chip, darkExtra.Chip)
	colorDangerSoft   = s.LightDark(lightExtra.DangerSoft, darkExtra.DangerSoft)
	colorAccentSoft   = s.LightDark(lightExtra.AccentSoft, darkExtra.AccentSoft)
	colorAccentOnSoft = s.LightDark(lightExtra.AccentOnSoft, darkExtra.AccentOnSoft)
)

// sidebarChosenLook is the chosen item of the sidebar: the soft accent as
// its fill, the accent as its text, the same while the sidebar has the
// focus and while it has not, and under the pointer too. It is given to
// an item after ui.SidebarItem's own style, which it overrides: that
// fills a chosen item the sidebar has the focus on with the accent.
var sidebarChosenLook = s.Of(
	s.Background(colorAccentSoft),
	s.TextColor(colorAccentOnSoft),
	s.Hover(s.Background(colorAccentSoft), s.TextColor(colorAccentOnSoft)),
)

// LightAppTheme is the light theme of the window: a warm white Background
// with white control faces, ink text and the terracotta accent.
func LightAppTheme() *mui.Theme {
	t := mui.LightTheme()
	t.Background = s.Hex("#FAFAF8")
	t.Surface = s.Hex("#FFFFFF")
	t.SurfaceHover = s.Hex("#F0EFEB")
	t.SurfacePressed = s.Hex("#E6E4DF")
	t.Border = s.Hex("#E2E0DA")
	t.Text = s.Hex("#1C1B19")
	t.TextMuted = s.Hex("#66655F")
	t.Accent = s.Hex("#B4532A")
	t.AccentHover = s.Hex("#9F4925")
	t.AccentPressed = s.Hex("#873F1F")
	t.AccentText = s.Hex("#FFFFFF")
	t.InactiveAccent = s.Hex("#9A948A")
	t.Danger = s.Hex("#B3261E")
	t.Warning = s.Hex("#9A6212")
	t.Success = s.Hex("#2F7D4F")
	t.Selection = s.Hex("#B4532A").Alpha(0.22)
	t.Focus = s.Hex("#B4532A").Alpha(0.6)
	t.Scrollbar = s.RGBA(0, 0, 0, 0.28)
	t.Inverse = s.Hex("#1C1B19")
	t.InverseText = s.Hex("#FAFAF8")
	t.MenuHighlight = s.Hex("#F0EFEB")
	t.MenuHighlightText = s.Hex("#1C1B19")
	t.Radius = radiusControl
	t.FontSize = fontBody
	t.Spacing = space1
	return t
}

// DarkAppTheme is the dark theme of the window: a near-black neutral
// Background, dark gray control faces, off-white text and the same
// terracotta accent, kept dark enough for white text on it.
func DarkAppTheme() *mui.Theme {
	t := mui.DarkTheme()
	t.Background = s.Hex("#16161A")
	t.Surface = s.Hex("#1F1F24")
	t.SurfaceHover = s.Hex("#2A2A31")
	t.SurfacePressed = s.Hex("#32323A")
	t.Border = s.Hex("#2E2E36")
	t.Text = s.Hex("#EDEDF0")
	t.TextMuted = s.Hex("#A3A3AD")
	t.Accent = s.Hex("#AE4F26")
	t.AccentHover = s.Hex("#B9562C")
	t.AccentPressed = s.Hex("#96421C")
	t.AccentText = s.Hex("#FFFFFF")
	t.InactiveAccent = s.Hex("#6E6E78")
	t.Danger = s.Hex("#F0705E")
	t.Warning = s.Hex("#E2B038")
	t.Success = s.Hex("#6CC08B")
	t.Selection = s.Hex("#AE4F26").Alpha(0.4)
	t.Focus = s.Hex("#B9562C").Alpha(0.6)
	t.Scrollbar = s.RGBA(255, 255, 255, 0.3)
	t.Inverse = s.Hex("#EDEDF0")
	t.InverseText = s.Hex("#16161A")
	t.MenuHighlight = s.Hex("#2A2A31")
	t.MenuHighlightText = s.Hex("#EDEDF0")
	t.Radius = radiusControl
	t.FontSize = fontBody
	t.Spacing = space1
	return t
}

// useAppTheme has the window follow the desktop's light or dark appearance
// with the app's two themes in place of mygo's defaults, as a window of its
// own look does; the main window, the Quick Capture window and every
// dialog, popover and menu in them take them. The accent stays the app's
// rather than the desktop's.
func useAppTheme(c *mui.Context) {
	c.SetThemes(LightAppTheme(), DarkAppTheme())
}

// quietButtonStyle is a button without a face: text only, a soft fill as
// the pointer rests on it. It is for the actions of a row and of the page
// header, which stay quiet next to the content.
var quietButtonStyle = s.Of(
	s.Background(s.Transparent),
	s.BorderWidth(0),
	s.TextColor(s.Palette.TextMuted),
	s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
	s.Pressed(s.Background(s.Palette.SurfacePressed)),
)

// chipStyle is a date chip on a task row: a small quiet fill, no border.
var chipStyle = s.Of(
	s.BorderWidth(0),
	s.Padding(space1, space2),
	s.FontSize(fontCaption),
	s.Radius(radiusChip),
	s.Background(colorChip),
	s.NoShrink(true),
)

// dangerChipStyle is the Overdue badge: Danger text on a soft Danger fill.
var dangerChipStyle = s.Of(
	s.Padding(space1, space2),
	s.FontSize(fontCaption),
	s.FontWeight(s.Medium),
	s.Radius(radiusChip),
	s.Background(colorDangerSoft),
	s.TextColor(s.Palette.Danger),
	s.NoShrink(true),
	s.NoWrap(true),
)

// groupTitleStyle is the title of a group of the details panel, of a
// Weekly Review day or of a card: small and muted.
var groupTitleStyle = s.Of(s.FontSize(fontCaption), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))

// cardStyle is a card on a surface: 8 DIP corners, a hairline and room.
var cardStyle = s.Of(
	s.Gap(space2),
	s.Padding(space3),
	s.BorderWidth(1),
	s.BorderColor(s.Palette.Border),
	s.Radius(radiusControl),
	s.Background(s.Palette.Surface),
)

// hoverRowStyle is a row outside the task list that highlights as the
// pointer rests on it: the Weekly Review's and a Goal's log entries.
var hoverRowStyle = s.Of(
	s.Direction(s.Horizontal),
	s.Align(s.Center),
	s.Gap(space2),
	s.Padding(space1, space2),
	s.Radius(radiusRow),
	s.Hover(s.Background(s.Palette.SurfaceHover)),
)

// compactButtonStyle is a quiet button with little room around its label,
// for an action inside a row: 删除记录 beside a Goal Log, 改为仅链接 under
// an Attachment, the dates and 顺延 of a task row.
var compactButtonStyle = s.Of(quietButtonStyle, s.Padding(space1-2, space1+2))
