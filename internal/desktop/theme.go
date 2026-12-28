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
	canvas       = colors("#FFFFFF", "#0A0A0A")
	sidebar      = colors("#FAFAFA", "#111111")
	surface      = colors("#F5F5F5", "#1A1A1A")
	hover        = colors("#F0F0F0", "#222222")
	selected     = colors("#EAEAEA", "#2B2B2B")
	line         = colors("#EAEAEA", "#292929")
	controlLine  = colors("#D4D4D4", "#404040")
	ink          = colors("#171717", "#EDEDED")
	muted        = colors("#666666", "#A1A1A1")
	focus        = colors("#005FCC", "#83B7FF")
	danger       = colors("#C01C28", "#FF8088")
	filled       = ink
	onFilled     = canvas
	scrim        = colors("#00000045", "#00000099")
	contentWidth = s.Of(s.Width(s.Fill), s.MaxWidth(720))
	feedback     = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 110 * time.Millisecond, Ease: ui.EaseOut},
		Colors: true, Opacity: true, Pose: true, Shadow: true})
	action = s.Of(s.MinHeight(34), s.Radius(7), feedback)
	quiet  = s.Of(action, s.Background(s.Transparent), s.BorderWidth(0),
		s.Hover(s.Background(hover)), s.Pressed(s.Background(selected)))
	popupPanel = s.Of(s.Background(canvas), s.BorderColor(line), s.BorderWidth(1),
		s.Radius(12), s.Padding(6), s.Gap(3),
		s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: colors("#00000014", "#00000070")},
			s.BoxShadow{Y: 1, Blur: 4, Color: colors("#0000000A", "#00000040")}))
	filledButton = s.Of(action, s.Background(filled), s.TextColor(onFilled),
		s.Hover(s.Background(colors("#333333", "#D4D4D4"))), s.Pressed(s.Background(colors("#444444", "#BFBFBF"))))
	overlayMotion = &ui.Transition{Animation: ui.Animation{Duration: 145 * time.Millisecond, Ease: ui.EaseOut},
		Opacity: true, Pose: true, Flip: true, ExitDuration: 90 * time.Millisecond}
)

func popupMotion() s.Attr {
	c := ui.Current()
	return s.Dynamic(func() s.Attr {
		if c.Preferences().ReduceMotion {
			return s.Of()
		}
		return s.Of(ui.Animate(overlayMotion), s.Enter(s.Opacity(0), s.Y(-5)), s.Exit(s.Opacity(0)))
	})
}

func setupThemes(c *ui.Context) {
	light := ui.LightTheme().WithAccent(s.Hex("#171717"))
	dark := ui.DarkTheme().WithAccent(s.Hex("#EDEDED"))
	light.Focus, dark.Focus = s.Hex("#005FCC"), s.Hex("#83B7FF")
	light.AccentText, dark.AccentText = s.Hex("#FFFFFF"), s.Hex("#0A0A0A")
	for _, t := range []*ui.Theme{light, dark} {
		t.Background, t.Surface, t.SurfaceHover, t.SurfacePressed = canvas, surface, hover, selected
		t.Text, t.TextMuted, t.Border, t.Danger = ink, muted, controlLine, danger
		t.Selection = selected
		t.Font, t.FontSize, t.Radius = "Geist", 14, 6
		t.TooltipDelay = 450 * time.Millisecond
	}
	c.SetThemes(light, dark)
}

func (a *app) words(en, zh string) string {
	if a.language.Peek() == "zh-Hans" {
		return zh
	}
	return en
}

func applyTheme(value string) {
	source := mygo.ThemeSource(value)
	if source == "" {
		source = mygo.ThemeSystem
	}
	mygo.Theme.SetSource(source)
}

func (a *app) applyLanguage() {
	language := a.language.Peek()
	if language == "" {
		language = "en"
	}
	mygo.App.SetLocale(language)
	a.updateNativeMenus()
}

func (a *app) setTheme(value string) {
	a.theme.Set(value)
	a.savePreference("theme", value)
}
