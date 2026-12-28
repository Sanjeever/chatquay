package desktop

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/Sanjeever/chatquay/internal/rich"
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
	a.bindShortcut(keySearch, search)
	a.bindShortcut(keyNewChat, func() { a.newChat("", workspace.Assistant{}) })
	if compact {
		ui.Shortcut(ui.Cmd, ui.KeyW, func() { a.companion.Hide() })
		a.chatView(true, nil, nil, search)
		return
	}
	a.bindShortcut(keySettings, func() { a.settings.Set(!a.settings.Peek()) })
	a.bindShortcut(keyImages, func() { a.images.open.Set(true) })
	a.bindShortcut(keyManage, func() { a.manageChats.Set(true) })
	ui.Dialog(a.images.open, a.imageDialog)
	ui.Dialog(a.manageChats, a.organizer)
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
		ui.Row().DragWindow().Style(windowBar(func() bool { return true }, false, 16)).Children(func() {
			brandMark(26, filled, onFilled)
			ui.Text("ChatQuay").Style(s.Grow(1), s.MinWidth(0), s.FontSize(16), s.LetterSpacing(-0.4), s.FontWeight(s.Semibold), s.SingleLine(true))
			iconButton(a.words("Hide sidebar", "收起侧栏"), sidebarIcon).OnClick(collapse)
		})
		ui.Column().Style(s.Width(s.Fill), s.Padding(10, 12, 12), s.Gap(2)).Children(func() {
			ui.Dynamic(func() {
				keys := a.shortcuts.Get()
				command := func(index int, image *ui.SVG, activate func()) ui.Element {
					cmd, key := commands[index], keys[index]
					button := navButton(a.words(cmd.en, cmd.zh), image, key.String()).OnClick(run(activate))
					if !key.IsZero() {
						button.KeyShortcuts(key.Mods, key.Key)
					}
					return button
				}
				command(keyNewChat, addIcon, func() { a.newChat("", workspace.Assistant{}) }).
					Style(filledButton, s.Height(36), s.Margin(0, 0, 6), s.Pressed(s.Scale(0.985)))
				command(keySearch, searchIcon, search)
				command(keyImages, imageIcon, func() { a.images.open.Set(true) })
			})
		})
		a.sidebarList(run)
		navButton(a.words("Manage chats", "管理对话"), folderIcon, "").Style(s.Margin(0, 12, 6), s.Width(s.Auto), s.AlignSelf(s.Stretch)).
			OnClick(run(func() { a.manageChats.Set(true) }))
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
		s.Padding(0, 10), s.Gap(10), s.TextColor(ink)).Children(func() {
		ui.Icon(image).Style(s.Width(17), s.Height(17), s.NoShrink(true))
		ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		if shortcut != "" {
			ui.Text(shortcut).Style(s.NoShrink(true), s.Opacity(0.72), s.FontSize(11), s.Font("Geist Mono"))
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
		untitled := func() bool {
			current := a.active.Get()
			return !compact && current != nil && current.chat.Get().Title == "" && len(current.rows.Get()) == 0
		}
		ui.Row().DragWindow().Style(bar, s.BorderWidth(0, 0, 1, 0), s.BorderColor(line),
			s.When(untitled, s.BorderWidth(0))).Children(func() {
			if !compact {
				ui.Show(func() bool { return !railVisible() }, func() {
					iconButton(a.words("Chats", "对话"), sidebarIcon).OnClick(openRail)
				})
			}
			ui.Text(func() string {
				if untitled() {
					if !railVisible() {
						return "ChatQuay"
					}
					return ""
				}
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
						if !compact {
							ui.Show(func() bool { return len(current.rows.Get()) == 0 }, func() {
								ui.Box().Style(s.Grow(1.25), s.MinHeight(0))
							})
						}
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
	var addProvider func()
	if !compact {
		editor := ui.NewSignal(false)
		addProvider = func() { editor.Set(true) }
		ui.Dialog(editor, func(panel ui.Element) {
			a.providerForm(panel, workspace.Provider{API: workspace.ChatCompletions}, func() { editor.Set(false) })
		})
	}
	gutter, bottom := float32(32), float32(28)
	if compact {
		gutter, bottom = 16, 12
	}
	inputHeight := func() float32 {
		height := c.Size().Get().Height
		room := height - 225
		if len(current.pending.Get()) > 0 {
			room -= 40
		}
		if current.directory.Get() != "" {
			room -= 40
		}
		if len(current.attachments.Get()) > 0 {
			room -= 84
		}
		if current.notice.Get() != "" {
			room -= 42
		}
		if current.summarizing.Get() || current.exporting.Get() || current.summaryDraft.Get() != nil {
			room -= 40
		}
		return max(54, min(height*0.3, room))
	}
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(8, gutter, bottom), s.Gap(6), s.NoShrink(true)).Children(func() {
		ui.Show(func() bool { return current.notice.Get() != "" }, func() {
			ui.Text(current.notice).Style(contentWidth, s.TextColor(danger), s.SingleLine(compact)).TooltipTruncated()
		})
		a.queueBar(current)
		ui.Show(current.exporting, func() {
			ui.Button(a.words("Exporting · Cancel", "正在导出 · 取消")).Style(quiet).OnClick(func() {
				if current.stopExport != nil {
					current.stopExport()
				}
			})
		})
		ui.Show(current.summarizing, func() {
			ui.Button(a.words("Summarizing · Cancel", "正在生成摘要 · 取消")).Style(quiet).OnClick(func() {
				if current.stopSummary != nil {
					current.stopSummary()
				}
			})
		})
		ui.Show(func() bool { return current.summaryDraft.Get() != nil }, func() {
			ui.Button(a.words("Review summary…", "查看待确认摘要…")).OnClick(func() { a.reviewSummary(current, *current.summaryDraft.Peek()) })
		})
		a.agentBar(current)
		ui.Column().OnFileDrop(func(paths []string) { a.dropAttachments(current, paths) }).
			Style(contentWidth, feedback, s.Gap(6), s.Padding(8, 10, 10), s.Background(canvas),
				s.BorderWidth(1), s.BorderColor(controlLine), s.Radius(16),
				s.Shadow(s.BoxShadow{Y: 2, Blur: 6, Color: colors("#0000000A", "#00000040")}),
				s.FocusWithin(s.BorderColor(colors("#A3A3A3", "#666666")),
					s.Shadow(s.BoxShadow{Y: 4, Blur: 16, Color: colors("#0000000D", "#00000060")},
						s.BoxShadow{Y: 1, Blur: 3, Color: colors("#0000000A", "#00000040")}))).Children(func() {
			a.draftAttachments(current)
			submit := func() {
				if !current.busy.Peek() && addProvider != nil && len(a.providers.Peek()) == 0 &&
					(strings.TrimSpace(current.draft.Peek()) != "" || len(current.attachments.Peek()) > 0) {
					addProvider()
					return
				}
				a.send(current)
			}
			send := func() {
				if current.busy.Peek() {
					a.enqueue(current)
				} else {
					submit()
				}
			}
			input := ui.TextArea(current.draft).Lines(1, 8).Placeholder(a.words("Message ChatQuay", "给 ChatQuay 发消息")).
				OnSubmit(send).ReadOnly(current.preparing)
			input.Label(a.words("Message", "消息")).Style(s.Width(s.Fill), s.MinHeight(42), s.MaxHeight(inputHeight), s.Padding(8, 8, 4),
				s.FontSize(a.chatSize), s.BorderWidth(0), s.Background(s.Transparent), s.Radius(8))
			input.OnPaste(func(text string) bool {
				if input.Composing() || current.preparing.Peek() {
					return false
				}
				if text == "" && slices.Contains(c.Clipboard().Formats(), transfer.PNG) {
					a.pasteImage(current)
					return true
				}
				if len(text) <= 16<<10 || !a.attachPastes.Peek() {
					return false
				}
				if len(text) > rich.MaxAttachment {
					current.notice.Set(a.words("Pasted text exceeds 16 MiB", "粘贴的文本超过 16 MiB"))
					return true
				}
				a.receiveAttachments(current, []workspace.Attachment{{Name: a.words("Pasted text.txt", "粘贴文本.txt"), MIME: "text/plain", Data: []byte(text)}}, nil)
				return true
			})
			input.OnKey(func(key ui.KeyEvent) bool {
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
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center), s.NoShrink(true)).Children(func() {
				iconButton(a.words("Attach files", "添加附件"), clipIcon).Disabled(current.preparing).
					OnClick(func() { a.attach(current, compact) })
				a.composerTools(current, compact)
				a.promptLibrary(current, input)
				a.voiceInput(current, input)
				ui.Box().Style(s.Grow(1))
				a.composerModel(current, addProvider)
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
					Style(filledButton, s.Width(34), s.Height(34), s.Radius(17), s.NoShrink(true),
						s.Pressed(s.Scale(0.92)), s.Disabled(s.Background(selected), s.TextColor(muted), s.Opacity(1))).
					Disabled(func() bool {
						if current.busy.Get() {
							return current.preparing.Get()
						}
						return current.summarizing.Get() || current.savingModel.Get() > 0 || (strings.TrimSpace(current.draft.Get()) == "" && len(current.attachments.Get()) == 0)
					}).OnClick(submit).Children(func() {
					ui.Icon(func() *ui.SVG {
						if current.busy.Get() {
							return stopIcon
						}
						return sendIcon
					}).Style(s.Width(20), s.Height(20))
				})
			})
		})
	})
}

func (a *app) composerTools(current *conversation, compact bool) {
	open := ui.NewSignal(false)
	page := ui.NewSignal(false)
	a.pageDialog(current, page)
	enabled := func() bool {
		chat := current.chat.Get()
		return chat.Tools && len(selectedToolSources(a.toolConfig.Get(), chat.Assistant.Tools)) != 0
	}
	label := a.words("Conversation tools", "对话工具")
	trigger := iconButton(label, slidersIcon).Style(s.When(enabled, s.Background(selected), s.TextColor(focus))).
		OnClick(func() { open.Set(!open.Peek()) })
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		panel.Label(label).Style(popupPanel, popupMotion(), s.Width(242))
		navButton(a.words("Attach web page…", "添加网页正文…"), clipIcon, "").Disabled(current.preparing).OnClick(func() { open.Set(false); page.Set(true) })
		navButton(a.words("Translate or proofread…", "翻译或校对…"), editIcon, "").Disabled(func() bool { return current.draft.Get() == "" || current.preparing.Get() }).OnClick(func() {
			open.Set(false)
			input := a.mainInput
			if compact {
				input = a.panelInput
			}
			a.textTask.Set(&textTask{current: current, input: input, source: current.draft.Peek(), replace: true})
		})
		navButton(a.words("Agent working folder…", "Agent 工作目录…"), folderIcon, "").Disabled(current.busy).OnClick(func() {
			open.Set(false)
			a.chooseWorkingFolder(current, compact)
		})
		ui.Dynamic(func() {
			cfg := a.toolConfig.Get()
			if len(cfg.Servers) == 0 && !cfg.SearchEnabled() {
				return
			}
			ui.Text(a.words("Allow for this chat", "在本对话中允许")).Style(s.FontSize(12), s.TextColor(muted), s.Padding(4, 8))
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(158)).Children(func() {
				source := func(id, name, detail string) {
					on := func() bool {
						chat := current.chat.Get()
						return chat.Tools && slices.Contains(chat.Assistant.Tools, id)
					}
					ui.ButtonBase().Label(name).Tooltip(detail).Role(ui.RoleCheckBox).Checked(on).
						Disabled(func() bool { return current.busy.Get() || current.savingModel.Get() > 0 }).
						Style(quiet, s.Width(s.Fill), s.Padding(0, 8), s.Gap(8), s.When(on, s.Background(selected))).
						OnClick(func() {
							chat := current.chat.Peek()
							ids := selectedToolSources(a.toolConfig.Peek(), chat.Assistant.Tools)
							if !chat.Tools {
								ids = nil
							}
							if i := slices.Index(ids, id); i >= 0 {
								ids = slices.Delete(ids, i, i+1)
							} else {
								ids = append(ids, id)
							}
							chat.Assistant.Tools = ids
							chat.Tools = len(ids) > 0
							a.updateChat(current, chat)
						}).Children(func() {
						ui.Text(name).Style(s.Grow(1), s.SingleLine(true))
						ui.Show(on, func() { ui.Icon(checkIcon).Style(s.Width(16), s.Height(16)) })
					})
				}
				if cfg.SearchEnabled() {
					source("search", a.words("Web search", "网页搜索"), cfg.Search)
				}
				for _, server := range cfg.Servers {
					detail := server.Endpoint
					if detail == "" {
						detail = server.Program + " " + strings.Join(server.Args, " ")
					}
					source(server.ID, server.Name, detail)
				}
			})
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
