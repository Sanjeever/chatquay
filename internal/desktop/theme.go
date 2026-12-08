package desktop

import (
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func colors(light, dark string) s.Color {
	return s.LightDark(s.Hex(light), s.Hex(dark))
}

var (
	canvas       = colors("#F9FAFB", "#121417")
	sidebar      = colors("#F2F4F7", "#181B20")
	surface      = colors("#EBEEF2", "#1E2228")
	hover        = colors("#E7EBF1", "#262A31")
	selected     = colors("#E0E5EE", "#2C333D")
	line         = colors("#DCE1E9", "#2B3038")
	controlLine  = colors("#818B9C", "#687484")
	ink          = colors("#191F28", "#E6EBF2")
	muted        = colors("#505B6C", "#A1ADBE")
	focus        = colors("#005FCC", "#83B7FF")
	danger       = colors("#A53535", "#F89796")
	filled       = colors("#1C2330", "#E0E7F1")
	onFilled     = colors("#F8FAFD", "#19212B")
	scrim        = colors("#222B3752", "#090C1299")
	contentWidth = s.Of(s.Width(s.Fill), s.MaxWidth(688))
	action       = s.Of(s.MinHeight(34), s.Radius(8))
	quiet        = s.Of(action, s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(hover)), s.Pressed(s.Background(selected)))
	popupPanel = s.Of(s.Background(canvas), s.BorderColor(line), s.BorderWidth(1),
		s.Radius(12), s.Padding(6), s.Gap(4), s.Shadow(s.BoxShadow{}))
	filledButton = s.Of(action, s.Background(filled), s.TextColor(onFilled),
		s.Hover(s.Background(ink)), s.Pressed(s.Background(muted)))
	overlayMotion = &ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true, Pose: true}
)

func popupMotion() s.Attr {
	c := ui.Current()
	return s.Dynamic(func() s.Attr {
		if c.Preferences().ReduceMotion {
			return s.Of()
		}
		return s.Of(ui.Animate(overlayMotion), s.Enter(s.Opacity(0), s.Y(-3)))
	})
}

func setupThemes(c *ui.Context) {
	light := ui.LightTheme().WithAccent(s.Hex("#1C2330"))
	dark := ui.DarkTheme().WithAccent(s.Hex("#E0E7F1"))
	light.Focus, dark.Focus = s.Hex("#005FCC"), s.Hex("#83B7FF")
	light.AccentText, dark.AccentText = s.Hex("#F8FAFD"), s.Hex("#19212B")
	for _, t := range []*ui.Theme{light, dark} {
		t.Background, t.Surface, t.SurfaceHover, t.SurfacePressed = canvas, surface, hover, selected
		t.Text, t.TextMuted, t.Border, t.Danger = ink, muted, controlLine, danger
		t.Selection = selected
		t.Font, t.FontSize, t.Radius = "Geist", 14, 8
		t.TooltipDelay = 800 * time.Millisecond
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

func (a *app) setTheme(value string) {
	a.theme.Set(value)
	a.applyAppearance()
	a.savePreference("theme", value)
}
