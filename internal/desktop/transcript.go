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

func (a *app) transcript(current *conversation, compact bool) {
	c := ui.Current()
	visibleRows := make(map[int64]ui.Element)
	var list *ui.ListElement[*messageRow, int64]
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Align(s.Center)).Children(func() {
		empty := func() bool { return len(current.rows.Get()) == 0 }
		ui.Show(empty, func() {
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Align(s.Center), s.Justify(s.Center),
				s.Gap(16)).Children(func() {
				brandMark(40, filled, onFilled)
				ui.Text(a.words("What’s on your mind?", "想聊点什么？")).Style(s.FontSize(26), s.FontWeight(s.Semibold))
			})
		})
		list = ui.List(current.rows, func(row *messageRow) int64 { return row.id }, func(row *messageRow, r ui.ListRow) {
			visibleRows[row.id] = r.Element()
			ui.OnCleanup(func() { delete(visibleRows, row.id) })
			a.messageView(current, row, compact)
		}).FollowEnd().EstimatedRowHeight(112).Overscan(2)
		list.Label(a.words("Messages", "消息记录")).Hidden(empty).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))
		ui.Row().Style(contentWidth, s.Justify(s.Center), s.Gap(8)).Children(func() {
			ui.Show(current.more, func() {
				ui.Button(a.words("Earlier messages", "更早消息")).Style(quiet).Disabled(current.paging).
					OnClick(func() { a.loadEarlier(current) })
			})
			ui.Show(func() bool { return current.newer.Get() || (len(current.rows.Get()) > 0 && !list.AtEnd()) }, func() {
				ui.Button(a.words("Jump to latest", "跳到最新")).Style(quiet).OnClick(func() { a.newest(current) })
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
				list.ScrollTo(i, s.Start)
				if anchor.Offset != 0 {
					list.ScrollBy(anchor.Offset)
				}
			}
		})
	}
	initial := current.anchor
	if compact {
		initial = current.panelAnchor
	}
	jump(initial)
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
	list.OnScroll(func(ui.ScrollEvent) bool {
		if cancel != nil {
			cancel()
		}
		cancel = c.After(220*time.Millisecond, func() { cancel = nil; saveAnchor() })
		return false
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

func (a *app) messageView(current *conversation, row *messageRow, compact bool) {
	c := ui.Current()
	message := row.message.Peek()
	user := message.Role == workspace.User
	pad := float32(20)
	if compact {
		pad = 14
	}
	ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(10, pad)).Children(func() {
		panel := ui.Column().Group().Style(contentWidth, s.Gap(6))
		panel.Children(func() {
			if user {
				ui.Column().Style(s.AlignSelf(s.End), s.MaxWidth(s.Percent(84)), s.Background(selected),
					s.Radius(13), s.Padding(10, 14), s.Gap(6)).Children(func() {
					ui.Show(func() bool { return row.message.Get().Text != "" }, func() {
						ui.Column().Selectable().Children(func() {
							ui.Text(func() string { return row.message.Get().Text }).Style(s.FontSize(16), s.LineHeight(1.6))
						})
					})
					a.messageAttachments(row)
				})
			} else {
				a.response(c, row)
			}
			a.messageActions(c, current, row, user)
		})
	})
}

func (a *app) response(c *ui.Context, row *messageRow) {
	ui.Show(func() bool { return row.message.Get().Reasoning != "" }, func() {
		expanded := ui.NewSignal(false)
		ui.Button(func() string {
			if expanded.Get() {
				return a.words("Hide reasoning", "收起推理")
			}
			return a.words("Show reasoning", "显示推理")
		}).Style(quiet, s.AlignSelf(s.Start)).OnClick(func() { expanded.Set(!expanded.Peek()) })
		ui.Show(expanded, func() {
			ui.Column().Selectable().Children(func() {
				ui.Text(func() string { return row.message.Get().Reasoning }).Style(s.TextColor(muted), s.Padding(4, 10))
			})
		})
	})
	ui.Show(func() bool {
		m := row.message.Get()
		return m.Text == "" && m.Status == workspace.Generating
	}, func() {
		ui.Text(a.words("Generating…", "正在生成…")).Style(s.TextColor(muted))
	})
	richMarkdown(c, func() string { return row.message.Get().Text }, func() bool {
		return row.message.Get().Status != workspace.Generating
	})
	ui.Show(func() bool {
		status := row.message.Get().Status
		return status == workspace.Failed || status == workspace.Stopped || status == workspace.Interrupted
	}, func() {
		ui.Text(func() string {
			switch row.message.Get().Status {
			case workspace.Stopped:
				return a.words("Stopped", "已停止")
			case workspace.Interrupted:
				return a.words("Interrupted", "生成中断")
			default:
				return a.words("Generation failed", "生成失败")
			}
		}).Style(s.TextColor(muted), s.FontSize(12))
	})
}

func (a *app) messageActions(c *ui.Context, current *conversation, row *messageRow, user bool) {
	detail := ui.NewSignal(false)
	ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Justify(s.Start),
		s.When(user, s.Justify(s.End)), s.Opacity(0), s.GroupHover(s.Opacity(1)),
		s.GroupFocusWithin(s.Opacity(1)), s.When(detail, s.Opacity(1))).Children(func() {
		ui.Button(a.words("Copy", "复制")).Style(quiet).OnClick(func() { c.WriteClipboard(row.message.Peek().Text) })
		if !user {
			ui.Button(a.words("Details", "详情")).Style(quiet).OnClick(func() { detail.Set(true) })
		}
		ui.MenuButton("⋯", func(menu *ui.Menu) { a.messageMenu(menu, current, row, user) }).
			Label(a.words("Message actions", "消息操作")).Style(quiet)
	})
	ui.Dialog(detail, func(panel ui.Element) {
		panel.Label(a.words("Reply details", "回复详情")).Style(s.Width(440))
		message := row.message.Peek()
		ui.Text(a.words("Reply details", "回复详情")).Style(s.FontWeight(s.Semibold), s.FontSize(17))
		ui.Text(strings.Trim(strings.Join([]string{message.Provider, message.Model}, " · "), " ·"))
		ui.Text(fmt.Sprintf(a.words("%d input · %d output · %d total tokens", "输入 %d · 输出 %d · 共 %d 个令牌"),
			message.Usage.Input, message.Usage.Output, message.Usage.Total)).Style(s.TextColor(muted))
		for _, call := range message.ToolCalls {
			ui.Text(call.Name).Style(s.FontWeight(s.Semibold))
			ui.Text(call.Output).Style(s.MaxHeight(90))
		}
		ui.Button(a.words("Close", "关闭")).OnClick(func() { detail.Set(false) })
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
	loaded := ui.NewSignalFunc[[]workspace.Attachment](nil, nil)
	live := true
	ui.OnCleanup(func() { live = false })
	runJob(a, a.notice, func(ctx context.Context) ([]workspace.Attachment, error) {
		return a.store.Attachments(ctx, message.ID)
	}, func(files []workspace.Attachment, err error) {
		if live && err == nil {
			loaded.Set(files)
		}
	})
	ui.Dynamic(func() {
		for _, file := range loaded.Get() {
			a.attachmentPreview(file)
		}
	})
}
