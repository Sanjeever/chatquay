package desktop

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func colors(light, dark string) s.Color {
	return s.LightDark(s.Hex(light), s.Hex(dark))
}

var (
	canvas       = colors("#FCFCFA", "#171C1A")
	sidebar      = colors("#F2F3EF", "#1C2320")
	surface      = colors("#FFFFFF", "#222A26")
	selected     = colors("#E9ECE7", "#2A342E")
	line         = colors("#D9DDD7", "#36423B")
	controlLine  = colors("#858F88", "#687E71")
	ink          = colors("#1B231F", "#E8EEE9")
	muted        = colors("#58635D", "#ADBAB1")
	danger       = colors("#A83932", "#FFA59E")
	contentWidth = s.Of(s.Width(s.Fill), s.MaxWidth(740))
	action       = s.Of(s.MinHeight(32), s.Radius(7))
	quiet        = s.Of(action, s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(selected)), s.Pressed(s.Background(line)))
)

func setupThemes(c *ui.Context) {
	light := ui.LightTheme().WithAccent(s.Hex("#225F56"))
	dark := ui.DarkTheme().WithAccent(s.Hex("#A0DFCA"))
	light.Focus, dark.Focus = s.Hex("#28796A"), s.Hex("#82D4BA")
	dark.AccentText = s.Hex("#132821")
	for _, t := range []*ui.Theme{light, dark} {
		t.Background, t.Surface, t.SurfaceHover, t.SurfacePressed = canvas, surface, selected, selected
		t.Text, t.TextMuted, t.Border, t.Danger = ink, muted, controlLine, danger
		t.Font, t.FontSize, t.Radius = "Geist", 13, 7
	}
	c.SetThemes(light, dark)
}

func (a *app) words(en, zh string) string {
	if a.language.Peek() == "zh-Hans" {
		return zh
	}
	return en
}

func (a *app) applyAppearance() {
	source := mygo.ThemeSource(a.theme.Peek())
	if source == "" {
		source = mygo.ThemeSystem
	}
	mygo.Theme.SetSource(source)
	language := a.language.Peek()
	if language == "" {
		language = "en"
	}
	mygo.App.SetLocale(language)
}
