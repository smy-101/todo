package ui

import mui "github.com/egoist/mygo/ui"

// The icons of the sidebar and of the page header: 16 by 16 line icons,
// drawn in the color of the text (currentColor), 1.5 DIPs wide, with round
// caps and joins. They are parsed once, outside the view.

// icon parses one of the line icons below.
func icon(shapes string) *mui.SVG {
	return mui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	inboxIcon = icon(`<path d="M2.5 9.5V12a1.5 1.5 0 0 0 1.5 1.5h8a1.5 1.5 0 0 0 1.5-1.5V9.5"/>` +
		`<path d="M5.5 2.5h5l3.5 7h-3l-1.2 1.8H6.2L5 9.5H2z"/>`)
	todayIcon     = icon(`<circle cx="8" cy="8" r="5.5"/><circle cx="8" cy="8" r="1.75" fill="currentColor" stroke="none"/>`)
	weekIcon      = icon(`<rect x="2.5" y="3.5" width="11" height="10" rx="1.5"/><path d="M2.5 6.5h11M5.5 2v2.5M10.5 2v2.5"/>`)
	monthIcon     = icon(`<rect x="2.5" y="3.5" width="11" height="10" rx="1.5"/><path d="M2.5 6.5h11M6 6.5v7M10 6.5v7M2.5 10h11"/>`)
	anytimeIcon   = icon(`<circle cx="8" cy="8" r="5.5"/><path d="M8 5v3.2l2 1.3"/>`)
	reviewIcon    = icon(`<path d="M13.2 8a5.2 5.2 0 1 1-1.6-3.75"/><path d="M13.5 2.6v2.6h-2.6"/>`)
	completedIcon = icon(`<circle cx="8" cy="8" r="5.5"/><path d="M5.5 8.2l1.8 1.8 3.4-3.6"/>`)
	trashIcon     = icon(`<path d="M3 4.5h10"/><path d="M6.5 4.5V3a.5.5 0 0 1 .5-.5h2a.5.5 0 0 1 .5.5v1.5"/><path d="M4.5 4.5l.6 8a1 1 0 0 0 1 .9h3.8a1 1 0 0 0 1-.9l.6-8"/>`)
	searchIcon    = icon(`<circle cx="7" cy="7" r="4.5"/><path d="m13.5 13.5-3.2-3.2"/>`)
)
