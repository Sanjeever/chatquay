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
)

type paletteItem struct {
	id, group, title, detail string
	firstInGroup             bool
	icon                     *ui.SVG
	run                      func()
}

func (a *app) searchDialog(compact bool) func() {
	c := ui.Current()
	open := ui.NewSignal(false)
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		label := a.words("Search chats, messages, and commands", "搜索对话、消息和命令")
		backdrop.Style(s.Background(scrim), s.Justify(s.Start), s.Dynamic(func() s.Attr {
			return s.Padding(min(110, c.Size().Get().Height*0.14), 12, 12)
		}))
		panel.Label(label).Style(popupPanel, popupMotion(), s.Width(510), s.MaxWidth(s.Fill), s.Padding(0), s.Gap(0))
		query := ui.NewSignal("")
		selected := ui.NewSignal("")
		searching := ui.NewSignal(false)
		searchFailed := ui.NewSignal(false)
		results := ui.NewSignalFunc[[]paletteItem](nil, nil)
		var list *ui.ListElement[paletteItem, string]
		commands := []paletteItem{
			{id: "new", title: a.words("New chat", "新对话"), icon: editIcon, run: func() { a.newChat("", workspace.Assistant{}) }},
			{id: "settings", title: a.words("Settings", "设置"), icon: settingsIcon, run: func() { a.openSettings("preferences") }},
			{id: "project", title: a.words("Manage projects", "管理项目"), icon: settingsIcon, run: func() { a.openSettings("projects") }},
		}
		if !compact {
			commands = append(commands, paletteItem{id: "quick", title: a.words("Quick Chat", "快捷聊天"), icon: quickIcon, run: a.toggleCompanion})
		}
		for _, assistant := range a.assistants.Peek() {
			commands = append(commands, paletteItem{id: "assistant/" + assistant.ID,
				title: a.words("New chat with ", "使用助手 ") + assistant.Name,
				icon:  editIcon, run: func() { a.newChat("", assistant) }})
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
			group := ""
			for i := range items {
				items[i].firstInGroup = group != items[i].group
				group = items[i].group
			}
			results.Set(items)
			if len(items) > 0 {
				selected.Set(items[0].id)
				if list != nil {
					list.ScrollTo(0, s.Start)
				}
			} else {
				selected.Set("")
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
			image := chatIcon
			if chat.Pinned {
				image = pinIcon
			}
			recents = append(recents, paletteItem{id: chat.ID, group: a.words("Conversations", "对话"), title: a.chatTitle(chat.Title),
				icon: image, run: selectChat(chat.ID, workspace.Anchor{})})
		}
		show(append(slices.Clone(recents), commands...))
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
			searchFailed.Set(false)
			if term == "" {
				searching.Set(false)
				show(append(slices.Clone(recents), commands...))
				return
			}
			var matchingCommands []paletteItem
			for _, item := range commands {
				if strings.Contains(strings.ToLower(item.title), strings.ToLower(term)) {
					matchingCommands = append(matchingCommands, item)
				}
			}
			searching.Set(true)
			show(slices.Clone(matchingCommands))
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
						searching.Set(false)
						if err != nil {
							searchFailed.Set(true)
							return
						}
						items := make([]paletteItem, 0, len(hits)+len(matchingCommands))
						for _, hit := range hits {
							group := a.words("Conversations", "对话")
							if hit.MessageID != 0 {
								group = a.words("Messages", "消息")
							}
							items = append(items, paletteItem{id: fmt.Sprintf("%s/%d", hit.ChatID, hit.MessageID), group: group,
								title: a.chatTitle(hit.Title), detail: hit.Excerpt, icon: chatIcon,
								run: selectChat(hit.ChatID, workspace.Anchor{MessageID: hit.MessageID, Position: hit.Position})})
						}
						show(append(items, matchingCommands...))
					})
				})
			})
		})
		var f *ui.TextInputElement
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Padding(8, 12, 8, 16),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(line)).Children(func() {
			ui.Icon(searchIcon).Style(s.Width(18), s.Height(18), s.TextColor(muted))
			f = ui.TextInput(query).Placeholder(label).OnSubmit(pick)
			f.Label(label).Style(s.Grow(1), s.MinWidth(0), s.BorderWidth(0), s.Background(s.Transparent),
				s.Padding(6), s.FontSize(16)).FocusRingOffset(-1).Focus()
			iconButton(a.words("Close search", "关闭搜索"), closeIcon).OnClick(func() { open.Set(false) })
		})
		f.OnKey(func(key ui.KeyEvent) bool {
			if f.Composing() {
				return false
			}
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
				list.Reveal(next, 0, paletteRowHeight(items[next]))
			}
			return true
		})
		list = ui.List(results, func(item paletteItem) string { return item.id }, func(item paletteItem, row ui.ListRow) {
			ui.Column().Style(s.Width(s.Fill), s.Padding(3, 10)).Children(func() {
				if item.firstInGroup {
					ui.Text(item.group).Style(s.FontSize(12), s.TextColor(muted), s.Padding(3, 8))
				}
				ui.Row().Style(s.Width(s.Fill), s.MinHeight(30), s.Align(s.Center), s.Gap(8), s.Padding(0, 8)).Children(func() {
					ui.Icon(item.icon).Style(s.Width(16), s.Height(16), s.TextColor(muted))
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(item.title).Style(s.NoWrap(true))
						if item.detail != "" {
							ui.Text(item.detail).Style(s.NoWrap(true), s.FontSize(12), s.TextColor(muted))
						}
					})
				})
			})
			row.Element().OnClick(func() { selected.Set(item.id); pick() })
		}).Select(selected).EstimatedRowHeight(42).OnActivate(func(item paletteItem) { selected.Set(item.id); pick() })
		list.Hidden(func() bool { return len(results.Get()) == 0 }).Style(s.Width(s.Fill), s.Height(func() float32 {
			var height float32
			for _, result := range results.Get() {
				height += paletteRowHeight(result)
			}
			return min(height, min(300, max(88, c.Size().Get().Height*0.55)))
		}))
		ui.Show(func() bool { return searchFailed.Get() || len(results.Get()) == 0 }, func() {
			ui.Text(func() string {
				if searchFailed.Get() {
					return a.words("Could not search the workspace", "无法搜索工作区")
				}
				if searching.Get() {
					return a.words("Searching…", "搜索中…")
				}
				return a.words("No matching results", "没有匹配的结果")
			}).Style(s.TextColor(muted), s.Padding(12, 20))
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(7, 16), s.BorderWidth(1, 0, 0, 0), s.BorderColor(line)).Children(func() {
			ui.Text(a.words("↑ ↓ Navigate     ↵ Open", "↑ ↓ 切换     ↵ 打开")).Style(s.Grow(1), s.FontSize(12), s.TextColor(muted))
			ui.Text(a.words("Esc Close", "Esc 关闭")).Style(s.FontSize(12), s.TextColor(muted))
		})
	})
	return func() { open.Set(true) }
}

func paletteRowHeight(item paletteItem) float32 {
	height := float32(36)
	if item.firstInGroup {
		height += 22
	}
	if item.detail != "" {
		height += 7
	}
	return height
}
