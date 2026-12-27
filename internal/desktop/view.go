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
	ui.Dialog(a.images.open, a.imageDialog)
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
			navButton(a.words("Search", "搜索"), searchIcon, ui.ShortcutText(ui.Cmd, ui.KeyK)).
				KeyShortcuts(ui.Cmd, ui.KeyK).OnClick(run(search))
			navButton(a.words("Images", "图片"), imageIcon, "").OnClick(run(func() { a.images.open.Set(true) }))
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
		s.Padding(0, 8), s.Gap(8), s.TextColor(muted)).Children(func() {
		ui.Icon(image).Style(s.Width(16), s.Height(16), s.NoShrink(true))
		ui.Text(label).Style(s.Grow(1), s.SingleLine(true), s.TextColor(ink))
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
			active := func() bool {
				current := a.active.Get()
				return current != nil && current.id == chat.ID
			}
			navButton(a.chatTitle(chat.Title), image, "").
				AccessSelected(active).Style(s.When(active, s.Background(selected), s.TextColor(focus), s.Hover(s.Background(selected)))).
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
	c := ui.Current()
	details := ui.NewSignal(false)
	reply := ui.NewSignal[*messageRow](nil)
	var detailsTrigger ui.Element
	ui.Watch(a.active.Get, func(_, _ *conversation) { reply.Set(nil) })
	closeDetails := func() {
		details.Set(false)
		reply.Set(nil)
		detailsTrigger.Focus()
	}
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
			}).Style(s.Grow(1), s.SingleLine(true), s.FontWeight(s.Semibold)).TooltipTruncated()
			if compact {
				iconButton(a.words("Open in main window", "在主窗口打开"), quickIcon).OnClick(func() {
					a.companion.Hide()
					a.settings.Set(false)
					a.openMain()
					if a.mainInput != nil {
						a.mainInput.Focus()
					}
				})
			} else {
				ui.Show(func() bool { return !railVisible() }, func() {
					iconButton(a.words("New chat", "新对话"), editIcon).OnClick(func() { a.newChat("", workspace.Assistant{}) })
				})
				iconButton(a.words("Quick Chat", "快捷聊天"), quickIcon).OnClick(a.toggleCompanion)
			}
			detailsTrigger = iconButton(a.words("Conversation details", "对话详情"), inspectorIcon).Checked(details).
				Style(s.When(details, s.Background(selected), s.TextColor(focus))).OnClick(func() {
				if details.Peek() && reply.Peek() == nil {
					closeDetails()
				} else {
					reply.Set(nil)
					details.Set(true)
				}
			})
			ui.Box().Style(s.Width(1), s.Height(16), s.NoShrink(true), s.Background(line), s.Margin(0, 2))
			iconButton(a.words("Conversation actions", "对话操作"), moreIcon).PopoverMenuButton(func(menu *ui.Menu) {
				if current := a.active.Peek(); current != nil {
					a.chatMenu(menu, current, compact)
				}
				menu.Item(a.words("Search…", "搜索…")).OnClick(search)
				menu.Item(a.words("Quit ChatQuay", "退出 ChatQuay")).OnClick(func() { mygo.App.Quit() })
			}, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}, Panel: popupPanel})
		})
		ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Position(s.Relative)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0)).Children(func() {
				ui.Dynamic(func() {
					if current := a.active.Get(); current != nil {
						a.transcript(current, compact, func(row *messageRow) {
							if details.Peek() && reply.Peek() == row {
								details.Set(false)
								reply.Set(nil)
							} else {
								reply.Set(row)
								details.Set(true)
							}
						})
						a.composer(current, compact)
					}
				})
			})
			ui.Show(details, func() {
				ui.Dynamic(func() {
					if current := a.active.Get(); current != nil {
						a.conversationDetails(current, reply, closeDetails, func() bool {
							return compact || c.Size().Get().Width < 1088
						})
					}
				})
			})
		})
	})
}

func (a *app) composer(current *conversation, compact bool) {
	c := ui.Current()
	var cancelDraft func()
	watchEdits(current.draft, func(_ string) {
		if current.preparing.Peek() {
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
	gutter, bottom := float32(32), float32(24)
	if compact {
		gutter, bottom = 16, 12
	}
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(8, gutter, bottom), s.Gap(6)).Children(func() {
		ui.Show(func() bool { return current.notice.Get() != "" }, func() {
			ui.Text(current.notice).Style(contentWidth, s.TextColor(danger))
		})
		a.queueBar(current)
		a.agentBar(current)
		ui.Column().OnFileDrop(func(paths []string) { a.dropAttachments(current, paths) }).
			Style(contentWidth, s.Gap(4), s.Padding(4, 8), s.Background(canvas),
				s.BorderWidth(1), s.BorderColor(controlLine), s.Radius(10)).Children(func() {
			a.draftAttachments(current)
			send := func() {
				if current.busy.Peek() {
					a.enqueue(current)
				} else {
					a.send(current)
				}
			}
			input := ui.TextArea(current.draft).Lines(1, 8).Placeholder(a.words("Message ChatQuay", "给 ChatQuay 发消息")).
				OnSubmit(send).ReadOnly(current.preparing)
			input.Label(a.words("Message", "消息")).Style(s.Width(s.Fill), s.MinHeight(38), s.Padding(8, 8, 4),
				s.FontSize(16), s.BorderWidth(0), s.Background(s.Transparent), s.Radius(8))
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
				a.panelInput = input
			} else {
				a.mainInput = input
			}
			input.Focus()
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
				iconButton(a.words("Attach files", "添加附件"), clipIcon).Disabled(current.preparing).
					OnClick(func() { a.attach(current, compact) })
				a.composerTools(current, compact)
				a.promptLibrary(current, input)
				ui.Box().Style(s.Grow(1))
				a.composerModel(current)
				ui.Show(current.busy, func() {
					iconButton(a.words("Queue message", "加入队列"), sendIcon).Disabled(func() bool {
						return current.preparing.Get() || current.queueWrite.Get() || (strings.TrimSpace(current.draft.Get()) == "" && len(current.attachments.Get()) == 0)
					}).OnClick(func() { a.enqueue(current) })
				})
				label := func() string {
					if current.busy.Get() {
						return a.words("Stop generating", "停止生成")
					}
					return a.words("Send message", "发送消息")
				}
				ui.ButtonBase().Label(label).Tooltip(label).
					Style(filledButton, s.Width(34), s.Height(34),
						s.Disabled(s.Background(surface), s.TextColor(muted))).
					Disabled(func() bool {
						if current.busy.Get() {
							return current.preparing.Get()
						}
						return current.savingModel.Get() > 0 || (strings.TrimSpace(current.draft.Get()) == "" && len(current.attachments.Get()) == 0)
					}).OnClick(func() { a.send(current) }).Children(func() {
					ui.Icon(func() *ui.SVG {
						if current.busy.Get() {
							return stopIcon
						}
						return sendIcon
					}).Style(s.Width(18), s.Height(18))
				})
			})
		})
	})
}

func (a *app) composerTools(current *conversation, compact bool) {
	open := ui.NewSignal(false)
	enabled := func() bool { return current.chat.Get().Tools }
	label := a.words("Conversation tools", "对话工具")
	trigger := iconButton(label, slidersIcon).Style(s.When(enabled, s.Background(selected), s.TextColor(focus))).
		OnClick(func() { open.Set(!open.Peek()) })
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		panel.Label(label).Style(popupPanel, popupMotion(), s.Width(242))
		navButton(a.words("Agent working folder…", "Agent 工作目录…"), folderIcon, "").Disabled(current.busy).OnClick(func() {
			open.Set(false)
			a.chooseWorkingFolder(current, compact)
		})
		navButton(a.words("Enable tools", "启用工具"), slidersIcon, "").Role(ui.RoleCheckBox).Checked(enabled).
			Style(s.When(enabled, s.Background(selected))).
			OnClick(func() {
				chat := current.chat.Peek()
				chat.Tools = !chat.Tools
				a.updateChat(current, chat)
			})
		navButton(a.words("Manage tools…", "管理工具…"), settingsIcon, "").OnClick(func() {
			open.Set(false)
			if compact {
				a.companion.Hide()
			}
			a.openSettings("tools")
		})
		ui.Show(func() bool {
			capability, known := a.capabilityFor(current.chat.Get().Model)
			return known && capability.Tools != nil && !*capability.Tools
		}, func() {
			ui.Text(a.words("This model does not advertise tool support", "此模型未声明支持工具")).
				Style(s.FontSize(12), s.TextColor(muted), s.Padding(4, 8))
		})
	}, ui.Placement{Side: ui.SideTop, Offset: 7})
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
