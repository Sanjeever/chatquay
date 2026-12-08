package desktop

import (
	"os"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type app struct {
	draft     *ui.Signal[string]
	main      *mygo.Window
	companion *mygo.Window
	input     ui.Element
	quitting  bool
	hotkey    *ui.Signal[bool]
}

const defaultHotkey = "CmdOrCtrl+Shift+Space"

func Run() error {
	a := &app{draft: ui.NewSignal(""), hotkey: ui.NewSignal(false)}
	mygo.App.SetName("ChatQuay")
	if path := os.Getenv("CHATQUAY_DATA_DIR"); path != "" {
		mygo.App.SetPath(mygo.PathUserData, path)
	}
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quitting = true })
	mygo.App.OnQuitCanceled(func() { a.quitting = false })
	mygo.App.OnActivate(func(visible bool) {
		if !visible && !a.quitting {
			a.openMain()
		}
	})
	mygo.App.WhenReady(func() {
		a.openMain()
		a.hotkey.Set(mygo.GlobalShortcut.Register(defaultHotkey, a.toggleCompanion) == nil)
	})
	return mygo.App.Run()
}

func (a *app) openMain() {
	if a.main != nil {
		a.main.Show()
		a.main.Focus()
		return
	}
	a.main = mygo.NewWindow(mygo.WindowOptions{
		Title: "ChatQuay", Width: 1160, Height: 790, MinWidth: 620, MinHeight: 480,
		Content: ui.View(func() { a.view(false) }),
	})
	a.main.OnClosed(func() {
		a.main = nil
		if !a.quitting && !a.hotkey.Peek() {
			mygo.App.Quit()
		}
	})
}

func (a *app) toggleCompanion() {
	if a.companion == nil {
		a.companion = mygo.NewWindow(mygo.WindowOptions{
			Title: "Quick Chat", Width: 580, Height: 420, MinWidth: 420, MinHeight: 320,
			Panel: true, Hidden: true, Frameless: true, Content: ui.View(func() { a.view(true) }),
		})
		a.companion.OnClose(func(e *mygo.CloseEvent) {
			if !a.quitting {
				e.PreventDefault()
				a.companion.Hide()
			}
		})
	}
	if a.companion.IsVisible() {
		a.companion.Hide()
		return
	}
	display := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	w, h := a.companion.Size()
	area := display.WorkArea
	a.companion.SetPosition(area.X+(area.Width-w)/2, area.Y+(area.Height-h)/3)
	a.companion.Show()
	if a.input.Valid() {
		a.input.Focus()
	}
}

func (a *app) view(compact bool) {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Padding(24), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MaxWidth(740), s.Align(s.Center), s.Gap(8)).Children(func() {
			if compact {
				ui.Text("Quick Chat").Style(s.Grow(1), s.FontWeight(s.Bold))
				ui.Button("Open in main window").OnClick(func() {
					a.companion.Hide()
					a.openMain()
				})
			} else {
				ui.Text("ChatQuay").Style(s.Grow(1), s.FontWeight(s.Bold))
				ui.Button("Quick Chat").OnClick(a.toggleCompanion)
			}
		})
		ui.Column().Style(s.Grow(1))
		input := ui.TextArea(a.draft).Lines(2, 8).Placeholder("Message ChatQuay")
		input.Label("Message")
		input.Style(s.Width(s.Fill), s.MaxWidth(740))
		if compact {
			a.input = input.Element
		}
		input.Focus()
	})
}
