package desktop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	starIcon       = lineIcon(`<path d="m12 3 2.85 5.8 6.4.93-4.63 4.51 1.09 6.37L12 17.6l-5.71 3.01 1.09-6.37-4.63-4.51 6.4-.93z"/>`)
	starFilledIcon = lineIcon(`<path fill="#000" d="m12 3 2.85 5.8 6.4.93-4.63 4.51 1.09 6.37L12 17.6l-5.71 3.01 1.09-6.37-4.63-4.51 6.4-.93z"/>`)
	microphoneIcon = lineIcon(`<rect x="9" y="2" width="6" height="13" rx="3"/><path d="M5 11a7 7 0 0 0 14 0M12 18v4m-3 0h6"/>`)

	folderIcon    = lineIcon(`<path d="M3 7V5a1 1 0 0 1 1-1h5l3 3h8a1 1 0 0 1 1 1v10a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>`)
	imageIcon     = lineIcon(`<rect x="3" y="3" width="18" height="18" rx="3"/><circle cx="8" cy="8" r="1.5"/><path d="m4 18 5-5 3 3 5-6 4 5"/>`)
	nextIcon      = lineIcon(`<path d="m10 6 6 6-6 6"/>`)
	promptIcon    = lineIcon(`<path d="M5 5.5A2.5 2.5 0 0 1 7.5 3H19v18H7.5A2.5 2.5 0 0 1 5 18.5zM5 18.5A2.5 2.5 0 0 1 7.5 16H19M9 7h6m-6 4h4"/>`)
	brandIcon     = lineIcon(`<path stroke="none" fill="#000" d="M19.8 14.6A9.5 9.5 0 1 0 14.6 19.8L11.1 16.7A5.7 5.7 0 1 1 16.7 11.1ZM10 12.5h5.2l7.6 9.1h-5.2Z"/>`)
	sidebarIcon   = lineIcon(`<rect x="3.5" y="4.5" width="17" height="15" rx="2.5"/><path d="M9 5v14"/>`)
	editIcon      = lineIcon(`<path d="M12 5H6a2 2 0 0 0-2 2v11a2 2 0 0 0 2 2h11a2 2 0 0 0 2-2v-6M10 14l.6-3.3 7.6-7.6 2.7 2.7-7.6 7.6z"/>`)
	searchIcon    = lineIcon(`<circle cx="10.5" cy="10.5" r="7"/><path d="m16 16 5 5"/>`)
	chatIcon      = lineIcon(`<path d="M7 17.5 4 20v-5a3 3 0 0 1-1-2.3V7.5A3 3 0 0 1 6 4.5h12a3 3 0 0 1 3 3v7a3 3 0 0 1-3 3z"/>`)
	pinIcon       = lineIcon(`<path d="M15.5 3.7 20.3 8.5 17 10l-2.4 2.4.2 3.9-1 1L6.7 10l1-1 3.9.2L14 7zM9.8 14.2 4 20"/>`)
	settingsIcon  = lineIcon(`<path d="m10 3-.7 2.3-1.8 1-2.3-.5L3.5 9l1.6 1.8v2.4L3.5 15l1.7 3.2 2.3-.5 1.8 1L10 21h4l.7-2.3 1.8-1 2.3.5 1.7-3.2-1.6-1.8v-2.4L20.5 9l-1.7-3.2-2.3.5-1.8-1L14 3z"/><circle cx="12" cy="12" r="2.7"/>`)
	sunIcon       = lineIcon(`<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2m0 15v2m9.5-9.5h-2m-15 0h-2M5.3 5.3l1.4 1.4m10.6 10.6 1.4 1.4m0-13.4-1.4 1.4M6.7 17.3l-1.4 1.4"/>`)
	moonIcon      = lineIcon(`<path d="M20.4 15.1A8.7 8.7 0 0 1 8.9 3.6a8.8 8.8 0 1 0 11.5 11.5Z"/>`)
	systemIcon    = lineIcon(`<rect x="3.5" y="4.5" width="17" height="12" rx="2"/><path d="M12 17v3m-4 0h8"/>`)
	quickIcon     = lineIcon(`<rect x="3" y="4" width="18" height="16" rx="2.5"/><path d="M3 9h18m-10 4h6v4"/>`)
	moreIcon      = lineIcon(`<g fill="#000" stroke="none"><circle cx="5" cy="12" r="1.25"/><circle cx="12" cy="12" r="1.25"/><circle cx="19" cy="12" r="1.25"/></g>`)
	backIcon      = lineIcon(`<path d="m14 6-6 6 6 6"/>`)
	clipIcon      = lineIcon(`<path d="m20.5 11-8.7 8.7a5.8 5.8 0 0 1-8.2-8.2l8.2-8.2a4 4 0 0 1 5.7 5.7l-8.2 8.2a2.2 2.2 0 0 1-3.1-3.1l7.6-7.6"/>`)
	slidersIcon   = lineIcon(`<path d="M4 7h6m4 0h6M4 17h10m4 0h2"/><circle cx="12" cy="7" r="2"/><circle cx="16" cy="17" r="2"/>`)
	chevronIcon   = lineIcon(`<path d="m7 10 5 5 5-5"/>`)
	sendIcon      = lineIcon(`<path d="M12 19V5m-5.5 5.5L12 5l5.5 5.5"/>`)
	stopIcon      = lineIcon(`<rect x="7" y="7" width="10" height="10" rx="1.5" fill="#000" stroke="none"/>`)
	modelIcon     = lineIcon(`<path d="m12 2 9 5v10l-9 5-9-5V7zM3 7l9 5 9-5m-9 5v10"/>`)
	checkIcon     = lineIcon(`<path d="m5 12 4 4 10-10"/>`)
	enterIcon     = lineIcon(`<path d="M20 5v8a2 2 0 0 1-2 2H4m5-5-5 5 5 5"/>`)
	addIcon       = lineIcon(`<path d="M12 5v14M5 12h14"/>`)
	closeIcon     = lineIcon(`<path d="m6 6 12 12m0-12L6 18"/>`)
	inspectorIcon = lineIcon(`<rect x="3.5" y="4.5" width="17" height="15" rx="2.5"/><path d="M15 5v14"/>`)
	copyIcon      = lineIcon(`<rect x="8" y="8" width="12" height="12" rx="2.5"/><path d="M16 5a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2"/>`)
	retryIcon     = lineIcon(`<path d="M19 10a7.2 7.2 0 1 0-.9 6.3M19 5v5h-5"/>`)
	infoIcon      = lineIcon(`<circle cx="12" cy="12" r="8.4"/><path d="M12 11v5m0-8h.01"/>`)
	keyboardIcon  = lineIcon(`<rect x="2" y="5" width="20" height="14" rx="2"/><path d="M6 9h.1M10 9h.1M14 9h.1M18 9h.1M6 12h.1M10 12h.1M14 12h.1M18 12h.1M8 15h8"/>`)
	typeIcon      = lineIcon(`<path d="M4 8V4h16v4M12 4v16m-4 0h8"/>`)
	plugIcon      = lineIcon(`<path d="M8 3v5m8-5v5M5 8h14v2a7 7 0 0 1-14 0zM12 17v4"/>`)
	usageIcon     = lineIcon(`<path d="M4 20V10m8 10V4m8 16v-7"/>`)
	assistantIcon = lineIcon(`<circle cx="12" cy="8" r="4"/><path d="M4 20a8 6 0 0 1 16 0"/>`)
	memoryIcon    = lineIcon(`<path d="M5 6a2 2 0 0 1 2-2h10a2 2 0 0 1 2 2v15l-7-5-7 5z"/>`)
	skillIcon     = lineIcon(`<path d="M13 2 4 14h7l-1 8 10-13h-8z"/>`)
	toolsIcon     = lineIcon(`<path d="M8 6 2 12l6 6m8-12 6 6-6 6M14 3l-4 18"/>`)
	databaseIcon  = lineIcon(`<ellipse cx="12" cy="5.5" rx="8" ry="3"/><path d="M4 5.5v13a8 3 0 0 0 16 0v-13M4 12a8 3 0 0 0 16 0"/>`)
)

func lineIcon(shape string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#000" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + shape + `</svg>`))
}

func iconButton(label string, image *ui.SVG) ui.Element {
	return ui.ButtonBase().Label(label).Tooltip(label).Style(quiet, s.Width(34), s.Height(34), s.NoShrink(true), s.TextColor(muted),
		s.Hover(s.TextColor(ink)), s.Pressed(s.Scale(0.94))).
		Children(func() { ui.Icon(image).Style(s.Width(18), s.Height(18)) })
}

func brandMark(size float32, background, color s.Color) {
	ui.Row().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Background(background), s.TextColor(color), s.Radius(size*0.23)).Children(func() {
		ui.Icon(brandIcon).Style(s.Width(size*0.75), s.Height(size*0.75))
	})
}
