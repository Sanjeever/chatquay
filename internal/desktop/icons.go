package desktop

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	brandIcon    = lineIcon(`<path d="M5 13.5V11a7 7 0 1 1 14 0v2.5M3 15.5c2.1 0 2.1-1.7 4.2-1.7s2.2 1.7 4.3 1.7 2.2-1.7 4.3-1.7 2.1 1.7 4.2 1.7M6 19c2.1 0 2.1-1.5 4.2-1.5s2.1 1.5 4.2 1.5 2.1-1.5 4.2-1.5"/>`)
	sidebarIcon  = lineIcon(`<rect x="3.5" y="4.5" width="17" height="15" rx="2.5"/><path d="M9 5v14"/>`)
	editIcon     = lineIcon(`<path d="M12 5H6a2 2 0 0 0-2 2v11a2 2 0 0 0 2 2h11a2 2 0 0 0 2-2v-6M10 14l.6-3.3 7.6-7.6 2.7 2.7-7.6 7.6z"/>`)
	searchIcon   = lineIcon(`<circle cx="10.7" cy="10.7" r="5.7"/><path d="m15 15 4 4"/>`)
	chatIcon     = lineIcon(`<path d="M7 17.5 4 20v-5a3 3 0 0 1-1-2.3V7.5A3 3 0 0 1 6 4.5h12a3 3 0 0 1 3 3v7a3 3 0 0 1-3 3z"/>`)
	pinIcon      = lineIcon(`<path d="M15.5 3.7 20.3 8.5 17 10l-2.4 2.4.2 3.9-1 1L6.7 10l1-1 3.9.2L14 7zM9.8 14.2 4 20"/>`)
	settingsIcon = lineIcon(`<path d="m10 3-.7 2.3-1.8 1-2.3-.5L3.5 9l1.6 1.8v2.4L3.5 15l1.7 3.2 2.3-.5 1.8 1L10 21h4l.7-2.3 1.8-1 2.3.5 1.7-3.2-1.6-1.8v-2.4L20.5 9l-1.7-3.2-2.3.5-1.8-1L14 3z"/><circle cx="12" cy="12" r="2.7"/>`)
	sunIcon      = lineIcon(`<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2m0 15v2m9.5-9.5h-2m-15 0h-2M5.3 5.3l1.4 1.4m10.6 10.6 1.4 1.4m0-13.4-1.4 1.4M6.7 17.3l-1.4 1.4"/>`)
	moonIcon     = lineIcon(`<path d="M20.4 15.1A8.7 8.7 0 0 1 8.9 3.6a8.8 8.8 0 1 0 11.5 11.5Z"/>`)
	systemIcon   = lineIcon(`<rect x="3.5" y="4.5" width="17" height="12" rx="2"/><path d="M12 17v3m-4 0h8"/>`)
	quickIcon    = lineIcon(`<rect x="3.5" y="5.5" width="17" height="13" rx="2.5"/><path d="M4 9.5h16m-11 4h6"/>`)
	moreIcon     = lineIcon(`<g fill="#000" stroke="none"><circle cx="5" cy="12" r="1.25"/><circle cx="12" cy="12" r="1.25"/><circle cx="19" cy="12" r="1.25"/></g>`)
	backIcon     = lineIcon(`<path d="m14 6-6 6 6 6"/>`)
)

func lineIcon(shape string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#000" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round">` + shape + `</svg>`))
}

func iconButton(label string, image *ui.SVG) ui.Element {
	return ui.ButtonBase().Label(label).Tooltip(label).Style(quiet, s.Width(34), s.Height(34), s.TextColor(muted)).
		Children(func() { ui.Icon(image).Style(s.Width(18), s.Height(18)) })
}

func brandMark(size float32, background, color s.Color) {
	ui.Row().Style(s.Width(size), s.Height(size), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
		s.Background(background), s.TextColor(color), s.Radius(8)).Children(func() {
		ui.Icon(brandIcon).Style(s.Width(size*0.72), s.Height(size*0.72))
	})
}
