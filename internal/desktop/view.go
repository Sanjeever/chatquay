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

const (
	titleBarHeight = 56
	sidebarWidth   = 248
	wideWindow     = 900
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
	railHidden := ui.NewSignal(false)
	search := a.searchDialog(compact)
	ui.Show(func() bool { return c.WindowActive().Get() }, a.actionDialogs)
	ui.Shortcut(ui.Cmd, ui.KeyK, search)
	ui.Shortcut(ui.Cmd, ui.KeyN, func() { a.newChat("", workspace.Assistant{}) })
	if compact {
		ui.Shortcut(ui.Cmd, ui.KeyW, func() { a.companion.Hide() })
		a.chatView(true, nil, nil, search)
		return
	}
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() { a.settings.Set(!a.settings.Peek()) })
	ui.Show(a.settings, func() { a.settingsView() }, func() {
		wide := ui.NewMemo(func() bool { return c.Size().Get().Width >= wideWindow })
		railVisible := ui.NewMemo(func() bool { return wide.Get() && !railHidden.Get() })
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(railVisible, func() {
				a.navigationView(search, func() { railHidden.Set(true) }, nil)
			})
			a.chatView(false, railVisible.Get, func() {
				if wide.Peek() {
					railHidden.Set(false)
				} else {
					drawer.Set(true)
				}
			}, search)
		})
		ui.Watch(wide.Get, func(wide, _ bool) {
			if wide {
				drawer.Set(false)
			}
		})
		ui.DialogBase(drawer, func(backdrop, panel ui.Element) {
			backdrop.Style(s.Align(s.Start), s.Background(scrim))
			panel.Label(a.words("Conversations", "对话")).Style(s.Width(sidebarWidth), s.Height(s.Fill))
			close := func() { drawer.Set(false) }
			a.navigationView(search, close, close)
		})
	})
}

func windowBar(left func() bool, right bool, padding float32) s.Attr {
	titleBar := ui.Current().TitleBar()
	return s.Dynamic(func() s.Attr {
		bar := titleBar.Get()
		l, r := padding, padding
		if left != nil && left() {
			l += bar.Left
		}
		if right {
			r += bar.Right
		}
		return s.Of(s.Width(s.Fill), s.Height(max(titleBarHeight, bar.Height, bar.Bottom)),
			s.NoShrink(true), s.Padding(0, r, 0, l), s.Align(s.Center), s.Gap(8))
	})
}

func (a *app) navigationView(search, collapse, afterSelect func()) {
	run := func(action func()) func() {
		return func() {
			if afterSelect != nil {
				afterSelect()
			}
			action()
		}
	}
	ui.Column().Style(s.Width(sidebarWidth), s.Height(s.Fill), s.NoShrink(true), s.Background(sidebar),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(line)).Children(func() {
		ui.Row().DragWindow().Style(windowBar(func() bool { return true }, false, 14)).Children(func() {
			brandMark(28, filled, onFilled)
			ui.Text("ChatQuay").Style(s.Grow(1), s.MinWidth(0), s.FontSize(15), s.FontWeight(s.Semibold), s.NoWrap(true))
			iconButton(a.words("Hide sidebar", "收起侧栏"), sidebarIcon).OnClick(collapse)
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(8, 12, 16), s.Gap(2)).Children(func() {
			navButton(a.words("New chat", "新对话"), editIcon, "").OnClick(run(func() { a.newChat("", workspace.Assistant{}) }))
			navButton(a.words("Search", "搜索"), searchIcon, ui.ShortcutText(ui.Cmd, ui.KeyK)).OnClick(run(search))
		})
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, 12), s.Gap(2)).Children(func() {
				ui.Show(func() bool { return len(a.projects.Get()) > 0 }, func() {
					a.navLabel("Projects", "项目")
					ui.For(a.projects, func(project workspace.Project) string { return project.ID }, func(project workspace.Project) {
						ui.MenuButton(project.Name, func(menu *ui.Menu) {
							menu.Item(a.words("New chat", "新对话")).OnClick(run(func() { a.newChat(project.ID, workspace.Assistant{}) }))
							menu.Item(a.words("Project settings", "项目设置")).OnClick(run(func() { a.openSettings("projects") }))
						}).Style(quiet, s.Width(s.Fill), s.Justify(s.Start))
					})
				})
				a.chatGroup(true, "Pinned", "置顶", run)
				a.chatGroup(false, "Recent", "最近", run)
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Padding(8, 12), s.Gap(4), s.Align(s.Center),
			s.BorderWidth(1, 0, 0, 0), s.BorderColor(line)).Children(func() {
			navButton(a.words("Settings", "设置"), settingsIcon, "").Style(s.Width(s.Auto), s.Grow(1)).
				OnClick(run(func() { a.openSettings("preferences") }))
			a.appearanceMenu()
		})
	})
}

func navButton(label string, image *ui.SVG, shortcut string) ui.Element {
	return ui.ButtonBase().Label(label).TooltipTruncated().Style(quiet, s.Width(s.Fill), s.Justify(s.Start),
		s.Padding(0, 8), s.Gap(8)).Children(func() {
		ui.Icon(image).Style(s.Width(16), s.Height(16), s.TextColor(muted), s.NoShrink(true))
		ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.NoWrap(true))
		if shortcut != "" {
			ui.Text(shortcut).Style(s.NoShrink(true), s.TextColor(muted), s.FontSize(11), s.Padding(1, 4),
				s.BorderWidth(1), s.BorderColor(line), s.Radius(4))
		}
	})
}

func (a *app) appearanceMenu() {
	label := a.words("Appearance", "外观")
	ui.ButtonBase().Label(label).Tooltip(label).Style(quiet, s.Width(34), s.Height(34), s.TextColor(muted)).
		Children(func() {
			ui.Icon(func() *ui.SVG {
				switch a.theme.Get() {
				case "light":
					return sunIcon
				case "dark":
					return moonIcon
				default:
					return systemIcon
				}
			}).Style(s.Width(18), s.Height(18))
		}).PopoverMenuButton(func(menu *ui.Menu) {
		for _, choice := range []struct{ key, label string }{
			{"light", a.words("Light", "浅色")}, {"dark", a.words("Dark", "深色")}, {"system", a.words("System", "跟随系统")},
		} {
			current := a.theme.Peek()
			menu.Item(choice.label).Checked(choice.key == current || choice.key == "system" && current == "").
				OnClick(func() { a.setTheme(choice.key) })
		}
	}, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Side: ui.SideTop, Align: s.End}, Panel: popupPanel})
}

func (a *app) navLabel(en, zh string) {
	ui.Text(a.words(en, zh)).Style(s.TextColor(muted), s.FontSize(12), s.Padding(12, 8, 3))
}

func (a *app) chatGroup(pinned bool, en, zh string, run func(func()) func()) {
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
			image := chatIcon
			if pinned {
				image = pinIcon
			}
			active := func() bool { return a.active.Get() != nil && a.active.Get().id == chat.ID }
			navButton(a.chatTitle(chat.Title), image, "").
				Selected(active).Style(s.When(active, s.Background(selected), s.Hover(s.Background(selected)))).
				OnClick(run(func() { a.selectChat(chat, workspace.Anchor{}) }))
		})
	})
}

func (a *app) chatTitle(title string) string {
	if title != "" {
		return title
	}
	return a.words("New chat", "新对话")
}

func (a *app) chatView(compact bool, railVisible func() bool, openRail, search func()) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill)).Children(func() {
		bar := s.Of(s.Height(44), s.Width(s.Fill), s.Padding(0, 12), s.Align(s.Center), s.Gap(4))
		if !compact {
			bar = windowBar(func() bool { return !railVisible() }, true, 16)
		}
		ui.Row().DragWindow().Style(bar, s.BorderWidth(0, 0, 1, 0), s.BorderColor(line)).Children(func() {
			if !compact {
				ui.Show(func() bool { return !railVisible() }, func() {
					iconButton(a.words("Chats", "对话"), sidebarIcon).OnClick(openRail)
				})
			}
			ui.Text(func() string {
				if current := a.active.Get(); current != nil {
					return a.chatTitle(current.chat.Get().Title)
				}
				return a.chatTitle("")
			}).Style(s.Grow(1), s.MinWidth(0), s.NoWrap(true), s.FontWeight(s.Semibold)).TooltipTruncated()
			if compact {
				iconButton(a.words("Open in main window", "在主窗口打开"), quickIcon).OnClick(func() {
					a.companion.Hide()
					a.settings.Set(false)
					a.openMain()
					a.mainInput.Focus()
				})
			} else {
				ui.Show(func() bool { return !railVisible() }, func() {
					iconButton(a.words("New chat", "新对话"), editIcon).OnClick(func() { a.newChat("", workspace.Assistant{}) })
				})
				iconButton(a.words("Quick Chat", "快捷聊天"), quickIcon).OnClick(a.toggleCompanion)
			}
			iconButton(a.words("Conversation actions", "对话操作"), moreIcon).PopoverMenuButton(func(menu *ui.Menu) {
				if current := a.active.Peek(); current != nil {
					a.chatMenu(menu, current, compact)
				}
				menu.Item(a.words("Search…", "搜索…")).OnClick(search)
				menu.Item(a.words("Quit ChatQuay", "退出 ChatQuay")).OnClick(func() { mygo.App.Quit() })
			}, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}, Panel: popupPanel})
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
