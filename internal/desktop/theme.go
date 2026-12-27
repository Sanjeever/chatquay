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
	canvas       = colors("#FFFFFF", "#101010")
	sidebar      = colors("#FAFAFA", "#171717")
	surface      = colors("#F5F5F5", "#212121")
	hover        = colors("#F0F0F0", "#292929")
	selected     = colors("#E9E9E9", "#333333")
	line         = colors("#E7E7E7", "#303030")
	controlLine  = colors("#CECECE", "#494949")
	ink          = colors("#171717", "#EDEDED")
	muted        = colors("#606060", "#ABABAB")
	focus        = colors("#005FCC", "#83B7FF")
	danger       = colors("#A53535", "#F89796")
	filled       = ink
	onFilled     = canvas
	scrim        = colors("#222B3752", "#090C1299")
	contentWidth = s.Of(s.Width(s.Fill), s.MaxWidth(688))
	action       = s.Of(s.MinHeight(34), s.Radius(6))
	quiet        = s.Of(action, s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(hover)), s.Pressed(s.Background(selected)))
	popupPanel = s.Of(s.Background(canvas), s.BorderColor(line), s.BorderWidth(1),
		s.Radius(8), s.Padding(6), s.Gap(4), s.Shadow(s.BoxShadow{}))
	filledButton = s.Of(action, s.Background(filled), s.TextColor(onFilled),
		s.Hover(s.Background(colors("#343434", "#D2D2D2"))), s.Pressed(s.Background(muted)))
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
	light := ui.LightTheme().WithAccent(s.Hex("#171717"))
	dark := ui.DarkTheme().WithAccent(s.Hex("#EDEDED"))
	light.Focus, dark.Focus = s.Hex("#005FCC"), s.Hex("#83B7FF")
	light.AccentText, dark.AccentText = s.Hex("#FFFFFF"), s.Hex("#101010")
	for _, t := range []*ui.Theme{light, dark} {
		t.Background, t.Surface, t.SurfaceHover, t.SurfacePressed = canvas, surface, hover, selected
		t.Text, t.TextMuted, t.Border, t.Danger = ink, muted, controlLine, danger
		t.Selection = selected
		t.Font, t.FontSize, t.Radius = "Geist", 14, 6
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
	a.updateNativeMenus()
}

func (a *app) setTheme(value string) {
	a.theme.Set(value)
	a.applyAppearance()
	a.savePreference("theme", value)
}
