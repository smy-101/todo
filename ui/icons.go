package ui

import mui "github.com/egoist/mygo/ui"

// The icons of the sidebar and of the page header: 16 by 16 line icons,
// drawn in the color of the text (currentColor), 1.5 DIPs wide, with round
// caps and joins. They are parsed once, outside the view.

// icon parses one of the line icons below.
func icon(shapes string) *mui.SVG {
	return iconIn("0 0 16 16", shapes)
}

// iconIn parses a line icon drawn in the given viewBox.
func iconIn(viewBox, shapes string) *mui.SVG {
	return mui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="` + viewBox + `" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

var (
	inboxIcon = icon(`<path d="M2.5 9.5V12a1.5 1.5 0 0 0 1.5 1.5h8a1.5 1.5 0 0 0 1.5-1.5V9.5"/>` +
		`<path d="M5.5 2.5h5l3.5 7h-3l-1.2 1.8H6.2L5 9.5H2z"/>`)
	todayIcon     = icon(`<circle cx="8" cy="8" r="5.5"/><circle cx="8" cy="8" r="1.75" fill="currentColor" stroke="none"/>`)
	weekIcon      = icon(`<rect x="2.5" y="3.5" width="11" height="10" rx="1.5"/><path d="M2.5 6.5h11M5.5 2v2.5M10.5 2v2.5"/>`)
	monthIcon     = icon(`<rect x="2.5" y="3.5" width="11" height="10" rx="1.5"/><path d="M2.5 6.5h11M6 6.5v7M10 6.5v7M2.5 10h11"/>`)
	anytimeIcon   = icon(`<circle cx="8" cy="8" r="5.5"/><path d="M8 5v3.2l2 1.3"/>`)
	upcomingIcon  = icon(`<path d="M2.5 4.5h11M2.5 8h11M2.5 11.5h7"/><path d="m11.5 10.5 2 2-2 2"/>`)
	reviewIcon    = icon(`<path d="M13.2 8a5.2 5.2 0 1 1-1.6-3.75"/><path d="M13.5 2.6v2.6h-2.6"/>`)
	completedIcon = icon(`<circle cx="8" cy="8" r="5.5"/><path d="M5.5 8.2l1.8 1.8 3.4-3.6"/>`)
	// customViewIcon marks a user-defined dated View in the sidebar and the
	// dialog: a calendar with a range bar across its days.
	customViewIcon = icon(`<rect x="2.5" y="3.5" width="11" height="10" rx="1.5"/><path d="M2.5 6.5h11M5 9h6M5 11h3"/>`)
	trashIcon      = icon(`<path d="M3 4.5h10"/><path d="M6.5 4.5V3a.5.5 0 0 1 .5-.5h2a.5.5 0 0 1 .5.5v1.5"/><path d="M4.5 4.5l.6 8a1 1 0 0 0 1 .9h3.8a1 1 0 0 0 1-.9l.6-8"/>`)
	searchIcon     = icon(`<circle cx="7" cy="7" r="4.5"/><path d="m13.5 13.5-3.2-3.2"/>`)
	plusIcon       = icon(`<path d="M8 3v10M3 8h10"/>`)
	// settingsIcon is Lucide's settings gear, drawn in a 24 box (ISC).
	settingsIcon = iconIn("0 0 24 24", `<path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.39a2 2 0 0 0-.73-2.73l-.15-.08a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z"/><circle cx="12" cy="12" r="3"/>`)
	// checkIcon is the mark in a filled check box; it is a little heavier
	// than the line icons so that it reads at 12 DIPs.
	checkIcon = icon(`<path stroke-width="1.75" d="M3 8.5l3.2 3.2L13 5"/>`)
	// gripIcon is a row's drag handle: six dots in two columns and three
	// rows, filled in the color of the text.
	gripIcon = iconIn("0 0 12 12",
		`<circle cx="4" cy="2.5" r="1.05" fill="currentColor" stroke="none"/>`+
			`<circle cx="8" cy="2.5" r="1.05" fill="currentColor" stroke="none"/>`+
			`<circle cx="4" cy="6" r="1.05" fill="currentColor" stroke="none"/>`+
			`<circle cx="8" cy="6" r="1.05" fill="currentColor" stroke="none"/>`+
			`<circle cx="4" cy="9.5" r="1.05" fill="currentColor" stroke="none"/>`+
			`<circle cx="8" cy="9.5" r="1.05" fill="currentColor" stroke="none"/>`)
	// chevronRightIcon and chevronDownIcon fold and unfold a Task's
	// Subtasks.
	chevronRightIcon = iconIn("0 0 12 12", `<path d="M4.5 2.5L8 6l-3.5 3.5"/>`)
	chevronDownIcon  = iconIn("0 0 12 12", `<path d="M2.5 4.5L6 8l3.5-3.5"/>`)
	// closeIcon hides the details panel from its title row.
	closeIcon = icon(`<path d="M4 4l8 8M12 4l-8 8"/>`)
)
