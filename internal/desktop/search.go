package desktop

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/Sanjeever/chatquay/internal/workspace"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

type paletteItem struct {
	id, group, title, detail string
	run                      func()
}

func (a *app) searchDialog(compact bool) func() {
	c := ui.Current()
	open := ui.NewSignal(false)
	ui.Dialog(open, func(panel ui.Element) {
		label := a.words("Search chats and commands", "搜索对话和命令")
		panel.Label(label).Style(s.Width(560), s.MaxWidth(s.Percent(96)), s.Padding(10), s.Gap(8))
		query := ui.NewSignal("")
		selected := ui.NewSignal("")
		results := ui.NewSignalFunc[[]paletteItem](nil, nil)
		var list *ui.ListElement[paletteItem, string]
		commands := []paletteItem{
			{id: "new", title: a.words("New chat", "新对话"), run: func() { a.newChat("", workspace.Assistant{}) }},
			{id: "settings", title: a.words("Settings", "设置"), run: func() { a.openSettings("providers") }},
			{id: "project", title: a.words("Manage projects", "管理项目"), run: func() { a.openSettings("projects") }},
		}
		for _, assistant := range a.assistants.Peek() {
			commands = append(commands, paletteItem{id: "assistant/" + assistant.ID,
				title: a.words("New chat with ", "使用助手 ") + assistant.Name,
				run:   func() { a.newChat("", assistant) }})
		}
		for i := range commands {
			commands[i].group = a.words("Commands", "命令")
		}
		pick := func() {
			key := selected.Peek()
			for _, item := range results.Peek() {
				if item.id == key {
					open.Set(false)
					item.run()
					break
				}
			}
		}
		show := func(items []paletteItem) {
			results.Set(items)
			if len(items) > 0 {
				selected.Set(items[0].id)
			}
		}
		selectChat := func(id string, anchor workspace.Anchor) func() {
			return func() {
				for _, chat := range a.chats.Peek() {
					if chat.ID == id {
						a.selectChat(chat, anchor)
						break
					}
				}
			}
		}
		recents := []paletteItem{}
		for _, chat := range a.chats.Peek()[:min(8, len(a.chats.Peek()))] {
			recents = append(recents, paletteItem{id: chat.ID, group: a.words("Conversations", "对话"), title: a.chatTitle(chat.Title),
				run: selectChat(chat.ID, workspace.Anchor{})})
		}
		show(append(recents, commands...))
		var debounce func()
		var cancel context.CancelFunc
		ui.OnCleanup(func() {
			if debounce != nil {
				debounce()
			}
			if cancel != nil {
				cancel()
			}
		})
		ui.Watch(query.Get, func(value, _ string) {
			if debounce != nil {
				debounce()
			}
			if cancel != nil {
				cancel()
			}
			term := strings.TrimSpace(value)
			if term == "" {
				show(append(slices.Clone(recents), commands...))
				return
			}
			debounce = c.After(130*time.Millisecond, func() {
				ct, stop := context.WithCancel(a.ctx)
				cancel = stop
				post := c.Post
				a.workers.Go(func() {
					hits, err := a.store.Search(ct, term)
					post(func() {
						if ct.Err() != nil {
							return
						}
						if err != nil {
							show(nil)
							return
						}
						items := make([]paletteItem, 0, len(hits)+len(commands))
						for _, hit := range hits {
							group := a.words("Conversations", "对话")
							if hit.MessageID != 0 {
								group = a.words("Messages", "消息")
							}
							items = append(items, paletteItem{id: fmt.Sprintf("%s/%d", hit.ChatID, hit.MessageID), group: group,
								title: a.chatTitle(hit.Title), detail: hit.Excerpt,
								run: selectChat(hit.ChatID, workspace.Anchor{MessageID: hit.MessageID, Position: hit.Position})})
						}
						for _, item := range commands {
							if strings.Contains(strings.ToLower(item.title), strings.ToLower(term)) {
								items = append(items, item)
							}
						}
						show(items)
					})
				})
			})
		})
		f := ui.TextInput(query).Placeholder(label).OnSubmit(pick)
		f.Label(label).Focus()
		f.OnKey(func(key ui.KeyEvent) bool {
			direction := 0
			switch key.Key {
			case ui.KeyUp:
				direction = -1
			case ui.KeyDown:
				direction = 1
			default:
				return false
			}
			items := results.Peek()
			if len(items) > 0 {
				index := slices.IndexFunc(items, func(item paletteItem) bool { return item.id == selected.Peek() })
				next := min(max(index+direction, 0), len(items)-1)
				selected.Set(items[next].id)
				list.ScrollTo(next, 0)
			}
			return true
		})
		list = ui.List(results, func(item paletteItem) string { return item.id }, func(item paletteItem, row ui.ListRow) {
			ui.Column().Style(s.Padding(6, 10), s.Gap(2)).Children(func() {
				ui.Text(item.group).Style(s.FontSize(11), s.TextColor(muted))
				ui.Text(item.title).Style(s.NoWrap(true), s.FontWeight(s.Semibold))
				if item.detail != "" {
					ui.Text(item.detail).Style(s.NoWrap(true), s.TextColor(muted))
				}
			})
			row.Element().OnClick(func() { selected.Set(item.id); pick() })
		}).Select(selected).EstimatedRowHeight(54).OnActivate(func(item paletteItem) { selected.Set(item.id); pick() })
		height := 300
		if compact {
			height = 250
		}
		list.Style(s.Height(height))
	})
	return func() { open.Set(true) }
}

func (a *app) modelDialog(open *ui.Signal[bool], value workspace.Model, choose func(workspace.Model)) {
	palette := command.NewState()
	palette.Label = a.words("Find a model", "查找模型")
	from := ui.NewSignal(value.ProviderID)
	model := ui.NewSignal(value.ID)
	models := func() []command.Item {
		var items []command.Item
		for _, cfg := range a.providers.Get() {
			for i, name := range cfg.Models {
				items = append(items, command.Item{ID: fmt.Sprintf("%s/%d", cfg.ID, i), Title: name, Detail: cfg.Name, Keywords: cfg.Name})
			}
		}
		return items
	}
	command.Palette(palette, models, func(id string) {
		for _, cfg := range a.providers.Peek() {
			for i, name := range cfg.Models {
				if id == fmt.Sprintf("%s/%d", cfg.ID, i) {
					choose(workspace.Model{ProviderID: cfg.ID, ID: name})
					return
				}
			}
		}
	})
	ui.Dialog(open, func(panel ui.Element) {
		panel.Label(a.words("Model", "模型")).Style(s.Width(430))
		config := a.providers.Peek()
		if len(config) == 0 {
			ui.PrimaryButton(a.words("Add provider", "添加服务商")).OnClick(func() {
				open.Set(false)
				if a.companion != nil {
					a.companion.Hide()
				}
				a.openSettings("providers")
			})
			return
		}
		defaultProvider := config[0].Name
		names := make([]string, len(config))
		for i, p := range config {
			names[i] = p.Name
			if p.ID == from.Peek() {
				defaultProvider = p.Name
			}
		}
		selected := ui.NewSignal(defaultProvider)
		ui.Select(selected, names).Label(a.words("Provider", "服务商"))
		finish := func() {
			if id := strings.TrimSpace(model.Peek()); id != "" {
				for _, p := range config {
					if p.Name == selected.Peek() {
						from.Set(p.ID)
						choose(workspace.Model{ProviderID: p.ID, ID: id})
						open.Set(false)
						return
					}
				}
			}
		}
		ui.TextInput(model).Placeholder(a.words("Model ID", "模型 ID")).OnSubmit(finish).Label(a.words("Model ID", "模型 ID")).Focus()
		ui.Row().Style(s.Justify(s.End), s.Gap(6)).Children(func() {
			ui.Button(a.words("Browse models", "浏览模型")).OnClick(func() { open.Set(false); palette.Open.Set(true) })
			ui.PrimaryButton(a.words("Use model", "使用模型")).OnClick(finish)
		})
	})
}
