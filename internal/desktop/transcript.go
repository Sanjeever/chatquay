package desktop

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/Sanjeever/chatquay/internal/workspace"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) transcript(current *conversation, compact bool, showDetails func(*messageRow)) {
	c := ui.Current()
	scroll := ui.NewScrollState()
	visibleRows := make(map[int64]ui.Element)
	var list *ui.ListElement[*messageRow, int64]
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Align(s.Center)).Children(func() {
		empty := func() bool { return len(current.rows.Get()) == 0 }
		ui.Show(empty, func() {
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center),
				s.Gap(12)).Children(func() {
				brandMark(36, filled, onFilled)
				if !compact {
					ui.Show(func() bool { return len(a.providers.Get()) == 0 }, func() {
						editor := ui.NewSignal[*workspace.Provider](nil)
						ui.Button(a.words("Add your first provider", "添加首个服务商")).OnClick(func() {
							editor.Set(&workspace.Provider{API: workspace.ChatCompletions})
						})
						ui.DialogFor(editor, func(p *workspace.Provider, panel ui.Element) {
							a.providerForm(panel, *p, func() { editor.Set(nil) })
						})
					})
				}
			})
		})
		list = ui.List(current.rows, func(row *messageRow) int64 { return row.id }, func(row *messageRow, r ui.ListRow) {
			visibleRows[row.id] = r.Element()
			ui.OnCleanup(func() { delete(visibleRows, row.id) })
			a.messageView(current, row, compact, showDetails)
		}).FollowEnd().EstimatedRowHeight(112).Overscan(2)
		list.Label(a.words("Messages", "消息记录")).Hidden(empty).TrackScroll(scroll).
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		ui.Row().Style(contentWidth, s.Justify(s.Center), s.Gap(4), s.Wrap(true)).Children(func() {
			ui.Show(func() bool { return len(current.rows.Get()) > 4 || current.more.Get() || current.newer.Get() }, func() {
				navigate := func(next bool) {
					rows := current.rows.Peek()
					first, _ := list.Visible()
					if first >= 0 && first < len(rows) {
						a.adjacentPrompt(current, rows[first].message.Peek().Position, next)
					}
				}
				iconButton(a.words("Previous question", "上一问"), backIcon).Disabled(current.paging).OnClick(func() { navigate(false) })
				iconButton(a.words("Next question", "下一问"), nextIcon).Disabled(current.paging).OnClick(func() { navigate(true) })
			})
			ui.Show(current.more, func() {
				ui.Button(a.words("Earlier messages", "更早消息")).Style(quiet).Disabled(current.paging).
					OnClick(func() { a.loadEarlier(current) })
			})
			ui.Show(current.newer, func() {
				ui.Button(a.words("Later messages", "后续消息")).Style(quiet).Disabled(current.paging).OnClick(func() {
					rows := current.rows.Peek()
					if len(rows) > 0 {
						a.showPosition(current, workspace.Anchor{Position: rows[len(rows)-1].message.Peek().Position + 1})
					}
				})
			})
			ui.Show(func() bool { return current.newer.Get() || (len(current.rows.Get()) > 0 && !list.AtEnd()) }, func() {
				ui.Button(func() string {
					if current.busy.Get() {
						return a.words("Generating · Jump to latest", "生成中 · 跳到最新")
					}
					return a.words("Jump to latest", "跳到最新")
				}).Style(quiet).OnClick(func() { a.newest(current) })
			})
		})
	})
	jump := func(anchor workspace.Anchor) {
		if anchor.MessageID == 0 {
			return
		}
		c.After(time.Millisecond, func() {
			if !list.Valid() {
				return
			}
			if anchor.MessageID < 0 {
				list.ScrollToEnd()
				return
			}
			if i := slices.IndexFunc(current.rows.Peek(), func(row *messageRow) bool { return row.id == anchor.MessageID }); i >= 0 {
				if anchor.Offset == 0 {
					list.ScrollTo(i, s.Start)
				} else {
					list.Reveal(i, anchor.Offset, list.LayoutBounds().H)
				}
			}
		})
	}
	initial := current.anchor
	if compact {
		initial = current.panelAnchor
	}
	if initial.MessageID != 0 {
		ui.Watch(list.Size().Get, func(size, _ ui.Size) {
			if size.Height > 0 && initial.MessageID != 0 {
				jump(initial)
				initial = workspace.Anchor{}
			}
		})
	}
	ui.Watch(current.jump.Get, func(anchor, _ workspace.Anchor) { jump(anchor) })
	saveAnchor := func() {
		if !list.Valid() {
			return
		}
		rows := current.rows.Peek()
		first, _ := list.Visible()
		if first >= len(rows) {
			return
		}
		var anchor workspace.Anchor
		if current.newer.Peek() || !list.AtEnd() {
			row := rows[first]
			el := visibleRows[row.id]
			if !el.Valid() {
				return
			}
			anchor = workspace.Anchor{MessageID: row.id, Position: row.message.Peek().Position, Offset: list.Bounds().Y - el.Bounds().Y}
		}
		if compact {
			current.panelAnchor = anchor
			return
		}
		if anchor != current.anchor {
			current.anchor = anchor
			branch := current.chat.Peek().BranchID
			a.write(current.notice, a.words("Could not save reading position", "无法保存阅读位置"),
				func(ctx context.Context) error { return a.store.SaveAnchor(ctx, branch, anchor) }, nil)
		}
	}
	var cancel func()
	ui.Watch(scroll.Y, func(y, previous float32) {
		if y == previous {
			return
		}
		if cancel != nil {
			cancel()
		}
		cancel = c.After(220*time.Millisecond, func() { cancel = nil; saveAnchor() })
	})
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
			if !a.quitting {
				saveAnchor()
			}
		}
	})
}

func (a *app) messageView(current *conversation, row *messageRow, compact bool, showDetails func(*messageRow)) {
	c := ui.Current()
	message := row.message.Peek()
	user := message.Role == workspace.User
	gutter, top := float32(32), float32(12)
	if compact {
		gutter = 16
	} else if message.Position == 1 {
		top = 42
	}
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(top, gutter, 12)).Children(func() {
		panel := ui.Column().Group().Style(contentWidth, s.Gap(4))
		panel.Children(func() {
			if user {
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center), s.Gap(6)).Children(func() {
					a.messageActions(c, current, row, true)
					ui.Column().Style(s.MaxWidth(s.Percent(80)), s.Background(surface),
						s.Radius(8), s.Padding(12, 16), s.Gap(8)).Children(func() {
						ui.Show(func() bool { return row.message.Get().Text != "" }, func() {
							ui.Column().Selectable().Children(func() {
								ui.Text(func() string { return row.message.Get().Text }).Style(s.FontSize(a.chatSize), s.LineHeight(1.6))
							})
						})
						a.messageAttachments(row)
						ui.Show(func() bool { return a.reading.Get().Timestamps && row.message.Get().Created != 0 }, func() {
							ui.Text(func() string { return time.UnixMilli(row.message.Get().Created).Format("15:04") }).Style(s.FontSize(12), s.TextColor(muted), s.AlignSelf(s.End))
						})
					})
				})
			} else {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(0, 0, 6)).Children(func() {
					brandMark(28, surface, ink)
					ui.Text(func() string {
						if model := row.message.Get().Model; model != "" {
							return model
						}
						return "ChatQuay"
					}).Style(s.FontWeight(s.Semibold), s.MaxWidth(s.Percent(72)), s.NoWrap(true)).TooltipTruncated()
					iconButton(a.words("Reply details", "回复详情"), infoIcon).
						Style(s.Width(30), s.Height(30), s.MinHeight(30)).OnClick(func() { showDetails(row) })
				})
				a.response(c, row)
				a.toolCards(c, row)
				ui.Show(func() bool { return len(row.message.Get().Sources) > 0 }, func() {
					for i, source := range row.message.Peek().Sources {
						label := fmt.Sprintf("[%d] %s · %s §%d", i+1, source.Library, source.File, source.Section)
						ui.Button(label).Style(quiet, s.AlignSelf(s.Start), s.MaxWidth(s.Percent(100)), s.SingleLine(true), s.TextColor(muted)).TooltipTruncated().OnClick(func() {
							a.preview.Set(&workspace.Attachment{Name: label, MIME: "text/plain", Data: []byte(source.Text)})
						})
					}
				})
				a.messageActions(c, current, row, false)
			}
		})
	})
}

func (a *app) response(c *ui.Context, row *messageRow) {
	ui.Show(func() bool { return row.message.Get().Reasoning != "" }, func() {
		ui.Collapsible(a.words("Reasoning", "推理"), ui.NewSignal(false), func() {
			ui.Column().Selectable().Children(func() {
				ui.Text(func() string { return row.message.Get().Reasoning }).Style(s.TextColor(muted), s.LineHeight(1.6))
			})
		})
	})
	ui.Show(func() bool {
		m := row.message.Get()
		return m.Text == "" && m.Status == workspace.Generating
	}, func() {
		ui.Text(a.replyStatus(workspace.Generating)).Style(s.TextColor(muted))
	})
	ui.Dynamic(func() {
		options := a.reading.Get()
		text := func() string { return row.message.Get().Text }
		if options.Plain {
			ui.Column().Selectable().Style(s.Width(s.Fill)).Children(func() {
				ui.Text(text).Style(s.Width(s.Fill), s.FontSize(options.fontSize()), s.LineHeight(1.6))
			})
			return
		}
		a.richMarkdown(c, text, func() bool {
			return row.message.Get().Status != workspace.Generating
		}, options)
	})
	ui.Show(func() bool {
		status := row.message.Get().Status
		return status == workspace.Failed || status == workspace.Stopped || status == workspace.Interrupted
	}, func() {
		ui.Text(func() string { return a.replyStatus(row.message.Get().Status) }).
			Style(s.TextColor(muted), s.FontSize(12))
	})
}

func (a *app) messageActions(c *ui.Context, current *conversation, row *messageRow, user bool) {
	copied := ui.NewSignal(false)
	live := true
	var resetCopy func()
	ui.OnCleanup(func() {
		live = false
		if resetCopy != nil {
			resetCopy()
		}
	})
	ui.Row().Style(s.Width(s.Fill), s.Gap(2), s.Justify(s.Start), s.Align(s.Center),
		s.When(user, s.Width(s.Auto), s.NoShrink(true), s.Opacity(0), s.GroupHover(s.Opacity(1)), s.GroupFocusWithin(s.Opacity(1)))).Children(func() {
		if !user {
			ui.Show(func() bool { return a.reading.Get().Timestamps && row.message.Get().Created != 0 }, func() {
				ui.Text(func() string { return time.UnixMilli(row.message.Get().Created).Format("15:04") }).Style(s.FontSize(12), s.TextColor(muted), s.Padding(0, 6))
			})
			ui.Show(func() bool { return a.reading.Get().Tokens && row.message.Get().Usage.Total > 0 }, func() {
				ui.Text(func() string { return fmt.Sprintf(a.words("%d tokens", "%d 个令牌"), row.message.Get().Usage.Total) }).Style(s.FontSize(12), s.TextColor(muted), s.Padding(0, 6))
			})
		}
		buttonSize := s.Of(s.Width(32), s.Height(32), s.MinHeight(32))
		label := func() string {
			if copied.Get() {
				return a.words("Copied", "已复制")
			}
			return a.words("Copy message", "复制消息")
		}
		ui.ButtonBase().Style(quiet, buttonSize, s.TextColor(muted)).Label(label).Tooltip(label).
			Disabled(func() bool { return row.message.Get().Text == "" }).OnClick(func() {
			c.WriteClipboardThen(row.message.Peek().Text, func(err error) {
				if !live {
					return
				}
				if err != nil {
					current.notice.Set(a.words("Could not copy message", "无法复制消息"))
					return
				}
				if resetCopy != nil {
					resetCopy()
				}
				copied.Set(true)
				resetCopy = c.After(1400*time.Millisecond, func() { copied.Set(false); resetCopy = nil })
			})
		}).Children(func() {
			ui.Icon(func() *ui.SVG {
				if copied.Get() {
					return checkIcon
				}
				return copyIcon
			}).Style(s.Width(16), s.Height(16))
		})
		if !user {
			iconButton(a.words("Regenerate reply", "重新生成"), retryIcon).Style(buttonSize).
				Disabled(func() bool { return current.busy.Get() || current.savingModel.Get() > 0 }).
				OnClick(func() { a.retryReply(current, row.message.Peek(), current.chat.Peek().Model) })
		}
		options := ui.PopoverMenuButtonOptions{Panel: popupPanel}
		if user {
			options.Placement.Align = s.End
		}
		iconButton(a.words("Message actions", "消息操作"), moreIcon).Style(buttonSize).
			PopoverMenuButton(func(menu *ui.Menu) { a.messageMenu(menu, current, row, user) }, options)
	})
}

func (a *app) messageAttachments(row *messageRow) {
	data := row.message.Peek().Attachments
	if len(data) > 0 {
		for _, attachment := range data {
			a.attachmentPreview(attachment)
		}
		return
	}
	message := row.message.Peek()
	if !message.HasAttachments {
		return
	}
	loaded := ui.NewSignalFunc[[]workspace.Attachment](nil, nil)
	live := true
	ui.OnCleanup(func() { live = false })
	runJob(a, a.notice, func(ctx context.Context) ([]workspace.Attachment, error) {
		return a.store.Attachments(ctx, message.ID)
	}, func(files []workspace.Attachment, err error) {
		if live {
			if err != nil {
				a.notice.Set(a.words("Could not load attachments", "无法加载附件"))
				return
			}
			loaded.Set(files)
		}
	})
	ui.Dynamic(func() {
		for _, file := range loaded.Get() {
			a.attachmentPreview(file)
		}
	})
}
