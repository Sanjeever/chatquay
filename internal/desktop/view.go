package desktop

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
)

func (a *app) view(compact bool) {
	c := ui.Current()
	setupThemes(c)
	c.Root().Style(s.Background(canvas))
	ui.Dynamic(func() {
		a.language.Get()
		a.layout(c, compact)
	})
}

func (a *app) layout(c *ui.Context, compact bool) {
	drawer := ui.NewSignal(false)
	search := a.searchDialog(compact)
	ui.Show(func() bool { return c.WindowActive().Get() }, a.actionDialogs)
	ui.Shortcut(ui.Cmd, ui.KeyK, search)
	ui.Shortcut(ui.Cmd, ui.KeyN, func() { a.newChat("", workspace.Assistant{}) })
	if compact {
		ui.Shortcut(ui.Cmd, ui.KeyW, func() { a.companion.Hide() })
		a.chatView(true, drawer, search)
		return
	}
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() { a.settings.Set(!a.settings.Peek()) })
	ui.Show(a.settings, func() { a.settingsView() }, func() {
		wide := ui.NewMemo(func() bool { return c.Size().Get().Width >= 900 })
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(wide, func() { a.navigationView(search, nil) })
			a.chatView(false, drawer, search)
		})
		ui.Dialog(drawer, func(panel ui.Element) {
			panel.Label(a.words("Conversations", "对话")).Style(s.Width(280), s.Height(s.Percent(88)), s.Padding(0))
			a.navigationView(search, drawer)
		})
	})
}

func (a *app) navigationView(search func(), close *ui.Signal[bool]) {
	ui.Column().Style(s.Width(232), s.Height(s.Fill), s.Background(sidebar),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(line), s.Padding(12), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			ui.Button(a.words("+ New chat", "+ 新对话")).Style(quiet, s.Grow(1)).OnClick(func() {
				if close != nil {
					close.Set(false)
				}
				a.newChat("", workspace.Assistant{})
			})
			ui.Button(a.words("Search", "搜索")).Style(quiet).OnClick(func() {
				if close != nil {
					close.Set(false)
				}
				search()
			})
		})
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
				ui.Show(func() bool { return len(a.projects.Get()) > 0 }, func() {
					a.navLabel("Projects", "项目")
					ui.For(a.projects, func(project workspace.Project) string { return project.ID }, func(project workspace.Project) {
						ui.MenuButton(project.Name, func(menu *ui.Menu) {
							menu.Item(a.words("New chat", "新对话")).OnClick(func() {
								if close != nil {
									close.Set(false)
								}
								a.newChat(project.ID, workspace.Assistant{})
							})
							menu.Item(a.words("Project settings", "项目设置")).OnClick(func() {
								if close != nil {
									close.Set(false)
								}
								a.openSettings("projects")
							})
						}).Style(quiet, s.Width(s.Fill), s.Justify(s.Start))
					})
				})
				a.chatGroup(true, "Pinned", "置顶", close)
				a.chatGroup(false, "Recent", "最近", close)
			})
		})
		ui.Button(a.words("Settings", "设置")).Style(quiet, s.Width(s.Fill), s.Justify(s.Start)).OnClick(func() {
			if close != nil {
				close.Set(false)
			}
			a.openSettings("providers")
		})
	})
}

func (a *app) navLabel(en, zh string) {
	ui.Text(a.words(en, zh)).Style(s.TextColor(muted), s.FontWeight(s.Semibold), s.FontSize(12), s.Padding(12, 8, 3))
}

func (a *app) chatGroup(pinned bool, en, zh string, close *ui.Signal[bool]) {
	items := ui.NewMemoFunc(func() []workspace.Chat {
		var result []workspace.Chat
		for _, chat := range a.chats.Get() {
			if chat.Pinned == pinned {
				result = append(result, chat)
			}
		}
		return result
	}, nil)
	ui.Show(func() bool { return len(items.Get()) > 0 }, func() {
		a.navLabel(en, zh)
		ui.For(items, func(chat workspace.Chat) string { return chat.ID }, func(chat workspace.Chat) {
			ui.Button(a.chatTitle(chat.Title)).Style(quiet, s.Width(s.Fill), s.Justify(s.Start), s.NoWrap(true),
				s.When(func() bool { return a.active.Get().id == chat.ID }, s.Background(selected))).
				OnClick(func() {
					if close != nil {
						close.Set(false)
					}
					a.selectChat(chat, workspace.Anchor{})
				})
		})
	})
}

func (a *app) chatTitle(title string) string {
	if title != "" {
		return title
	}
	return a.words("New chat", "新对话")
}

func (a *app) chatView(compact bool, drawer *ui.Signal[bool], search func()) {
	c := ui.Current()
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
		ui.Row().DragWindow().Style(s.Height(48), s.Width(s.Fill), s.Padding(0, 12), s.Align(s.Center),
			s.Gap(8), s.BorderWidth(0, 0, 1, 0), s.BorderColor(line)).Children(func() {
			if !compact {
				ui.Show(func() bool { return c.Size().Get().Width < 900 }, func() {
					ui.Button(a.words("Chats", "对话")).Style(quiet).OnClick(func() { drawer.Set(true) })
				})
			}
			ui.Text(func() string {
				chat := a.active.Get().chat.Get()
				return a.chatTitle(chat.Title)
			}).Style(s.Grow(1), s.MinWidth(0), s.NoWrap(true), s.FontWeight(s.Semibold))
			if compact {
				ui.Button(a.words("Open in main window", "在主窗口打开")).Style(quiet).OnClick(func() {
					a.companion.Hide()
					a.settings.Set(false)
					a.openMain()
					a.mainInput.Focus()
				})
			} else {
				ui.Button(a.words("Quick Chat", "快捷聊天")).Style(quiet).OnClick(a.toggleCompanion)
			}
			ui.MenuButton("⋯", func(menu *ui.Menu) {
				a.chatMenu(menu, a.active.Peek(), compact)
				menu.Item(a.words("Search…", "搜索…")).OnClick(search)
				menu.Item(a.words("Quit ChatQuay", "退出 ChatQuay")).OnClick(func() { mygo.App.Quit() })
			}).Label(a.words("Conversation actions", "对话操作")).Style(quiet)
		})
		ui.Dynamic(func() {
			current := a.active.Get()
			if current == nil {
				return
			}
			a.transcript(current, compact)
			a.composer(current, compact)
		})
	})
}

func (a *app) composer(current *conversation, compact bool) {
	c := ui.Current()
	dialog := ui.NewSignal(false)
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyM, func() { dialog.Set(true) })
	var cancelDraft func()
	ui.Watch(current.draft.Get, func(after, before string) {
		if after == before || current.preparing.Peek() {
			return
		}
		current.draftDirty = true
		if cancelDraft != nil {
			cancelDraft()
		}
		cancelDraft = c.After(240*time.Millisecond, func() {
			if current.draftDirty && !current.preparing.Peek() {
				a.persistDraft(current, false)
			}
		})
	})
	ui.OnCleanup(func() {
		if cancelDraft != nil {
			cancelDraft()
		}
		if current.draftDirty && !current.preparing.Peek() && !a.quitting {
			a.persistDraft(current, false)
		}
	})
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 20, 16), s.Gap(6)).Children(func() {
		ui.Show(func() bool { return current.notice.Get() != "" }, func() {
			ui.Text(current.notice).Style(contentWidth, s.TextColor(danger))
		})
		ui.Column().OnFileDrop(func(paths []string) { a.dropAttachments(current, paths) }).
			Style(contentWidth, s.Gap(4), s.Padding(7), s.Background(surface),
				s.BorderWidth(1), s.BorderColor(controlLine), s.Radius(14)).Children(func() {
			a.draftAttachments(current)
			send := func() {
				if !current.busy.Peek() {
					a.send(current)
				}
			}
			input := ui.TextArea(current.draft).Lines(1, 8).Placeholder(a.words("Message ChatQuay", "发送消息给 ChatQuay")).
				OnSubmit(send).ReadOnly(current.preparing)
			input.Label(a.words("Message", "消息")).Style(s.Width(s.Fill), s.MinHeight(36), s.Padding(8, 10),
				s.FontSize(15), s.BorderWidth(0), s.Background(s.Transparent))
			input.OnKey(func(key ui.KeyEvent) bool {
				if key.Mods == ui.Cmd && key.Key == ui.KeyV && !input.Composing() {
					formats := c.Clipboard().Formats()
					if slices.Contains(formats, transfer.PNG) && !slices.Contains(formats, transfer.Text) {
						a.pasteImage(current)
						return true
					}
				}
				if a.sendWithEnter.Peek() && key.Mods == 0 && key.Key == ui.KeyEnter && !input.Composing() {
					send()
					return true
				}
				return false
			})
			if compact {
				a.panelInput = input.Element
			} else {
				a.mainInput = input.Element
			}
			input.Focus()
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Button(func() string {
					model := current.chat.Get().Model
					if model.ID != "" {
						return model.ID
					}
					return a.words("Choose model", "选择模型")
				}).Style(quiet, s.MaxWidth(220), s.NoWrap(true)).OnClick(func() { dialog.Set(true) })
				ui.Button(a.words("Attach", "附件")).Style(quiet).Disabled(current.preparing).OnClick(func() { a.attach(current, compact) })
				ui.Button(func() string {
					if current.chat.Get().Tools {
						return a.words("Tools on", "工具已启用")
					}
					return a.words("Tools", "工具")
				}).Style(quiet).OnClick(func() {
					chat := current.chat.Peek()
					chat.Tools = !chat.Tools
					a.updateChat(current, chat)
				})
				ui.Box().Style(s.Grow(1))
				ui.PrimaryButton(func() string {
					if current.busy.Get() {
						return a.words("Stop", "停止")
					}
					return a.words("Send", "发送")
				}).Style(action).Disabled(func() bool {
					return current.preparing.Get() || (!current.busy.Get() && strings.TrimSpace(current.draft.Get()) == "" && len(current.attachments.Get()) == 0)
				}).OnClick(func() { a.send(current) })
			})
		})
	})
	a.modelDialog(dialog, func() workspace.Model { return current.chat.Peek().Model }, func(model workspace.Model) {
		chat := current.chat.Peek()
		chat.Model = model
		a.updateChat(current, chat)
	})
}

func (a *app) openSettings(page string) {
	a.openMain()
	a.configPage.Set(page)
	a.settings.Set(true)
}

func (a *app) savePreference(key, value string) {
	a.write(a.notice, a.words("Could not save preferences", "无法保存偏好"),
		func(ctx context.Context) error { return a.store.SetSetting(ctx, key, value) }, nil)
}
