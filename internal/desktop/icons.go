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
	brandIcon     = lineIcon(`<path d="M5 13.5V11a7 7 0 1 1 14 0v2.5M3 15.5c2.1 0 2.1-1.7 4.2-1.7s2.2 1.7 4.3 1.7 2.2-1.7 4.3-1.7 2.1 1.7 4.2 1.7M6 19c2.1 0 2.1-1.5 4.2-1.5s2.1 1.5 4.2 1.5 2.1-1.5 4.2-1.5"/>`)
	sidebarIcon   = lineIcon(`<rect x="3.5" y="4.5" width="17" height="15" rx="2.5"/><path d="M9 5v14"/>`)
	editIcon      = lineIcon(`<path d="M12 5H6a2 2 0 0 0-2 2v11a2 2 0 0 0 2 2h11a2 2 0 0 0 2-2v-6M10 14l.6-3.3 7.6-7.6 2.7 2.7-7.6 7.6z"/>`)
	searchIcon    = lineIcon(`<circle cx="10.7" cy="10.7" r="5.7"/><path d="m15 15 4 4"/>`)
	chatIcon      = lineIcon(`<path d="M7 17.5 4 20v-5a3 3 0 0 1-1-2.3V7.5A3 3 0 0 1 6 4.5h12a3 3 0 0 1 3 3v7a3 3 0 0 1-3 3z"/>`)
	pinIcon       = lineIcon(`<path d="M15.5 3.7 20.3 8.5 17 10l-2.4 2.4.2 3.9-1 1L6.7 10l1-1 3.9.2L14 7zM9.8 14.2 4 20"/>`)
	settingsIcon  = lineIcon(`<path d="m10 3-.7 2.3-1.8 1-2.3-.5L3.5 9l1.6 1.8v2.4L3.5 15l1.7 3.2 2.3-.5 1.8 1L10 21h4l.7-2.3 1.8-1 2.3.5 1.7-3.2-1.6-1.8v-2.4L20.5 9l-1.7-3.2-2.3.5-1.8-1L14 3z"/><circle cx="12" cy="12" r="2.7"/>`)
	sunIcon       = lineIcon(`<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2m0 15v2m9.5-9.5h-2m-15 0h-2M5.3 5.3l1.4 1.4m10.6 10.6 1.4 1.4m0-13.4-1.4 1.4M6.7 17.3l-1.4 1.4"/>`)
	moonIcon      = lineIcon(`<path d="M20.4 15.1A8.7 8.7 0 0 1 8.9 3.6a8.8 8.8 0 1 0 11.5 11.5Z"/>`)
	systemIcon    = lineIcon(`<rect x="3.5" y="4.5" width="17" height="12" rx="2"/><path d="M12 17v3m-4 0h8"/>`)
	quickIcon     = lineIcon(`<rect x="3.5" y="5.5" width="17" height="13" rx="2.5"/><path d="M4 9.5h16m-11 4h6"/>`)
	moreIcon      = lineIcon(`<g fill="#000" stroke="none"><circle cx="5" cy="12" r="1.25"/><circle cx="12" cy="12" r="1.25"/><circle cx="19" cy="12" r="1.25"/></g>`)
	backIcon      = lineIcon(`<path d="m14 6-6 6 6 6"/>`)
	clipIcon      = lineIcon(`<path d="m9 12.5 6.1-6.1a2.5 2.5 0 0 1 3.5 3.5l-8.1 8.2a4 4 0 0 1-5.7-5.7l8-8"/>`)
	slidersIcon   = lineIcon(`<path d="M4 7h6m4 0h6M4 17h10m4 0h2"/><circle cx="12" cy="7" r="2"/><circle cx="16" cy="17" r="2"/>`)
	chevronIcon   = lineIcon(`<path d="m7 10 5 5 5-5"/>`)
	sendIcon      = lineIcon(`<path d="M12 19V5m-5.5 5.5L12 5l5.5 5.5"/>`)
	stopIcon      = lineIcon(`<rect x="7" y="7" width="10" height="10" rx="1.5" fill="#000" stroke="none"/>`)
	modelIcon     = lineIcon(`<rect x="6" y="6" width="12" height="12" rx="2.5"/><path d="M9 3v3m6-3v3M9 18v3m6-3v3M3 9h3m-3 6h3m12-6h3m-3 6h3"/><rect x="10" y="10" width="4" height="4" rx=".6"/>`)
	checkIcon     = lineIcon(`<path d="m5 12 4 4 10-10"/>`)
	addIcon       = lineIcon(`<path d="M12 5v14M5 12h14"/>`)
	closeIcon     = lineIcon(`<path d="m6 6 12 12m0-12L6 18"/>`)
	inspectorIcon = lineIcon(`<rect x="3.5" y="4.5" width="17" height="15" rx="2.5"/><path d="M15 5v14"/>`)
	copyIcon      = lineIcon(`<rect x="8" y="8" width="12" height="12" rx="2.5"/><path d="M16 5a2 2 0 0 0-2-2H6a2 2 0 0 0-2 2v8a2 2 0 0 0 2 2"/>`)
	retryIcon     = lineIcon(`<path d="M19 10a7.2 7.2 0 1 0-.9 6.3M19 5v5h-5"/>`)
	infoIcon      = lineIcon(`<circle cx="12" cy="12" r="8.4"/><path d="M12 11v5m0-8h.01"/>`)
)

func lineIcon(shape string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#000" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round">` + shape + `</svg>`))
}

func iconButton(label string, image *ui.SVG) ui.Element {
	return ui.ButtonBase().Label(label).Tooltip(label).Style(quiet, s.Width(34), s.Height(34), s.NoShrink(true), s.TextColor(muted)).
		Children(func() { ui.Icon(image).Style(s.Width(18), s.Height(18)) })
}

func brandMark(size float32, background, color s.Color) {
	ui.Row().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Background(background), s.TextColor(color), s.Radius(8)).Children(func() {
		ui.Icon(brandIcon).Style(s.Width(size*0.72), s.Height(size*0.72))
	})
}
