package desktop

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) enqueue(c *conversation) {
	if !c.busy.Peek() || c.preparing.Peek() || c.queueWrite.Peek() {
		return
	}
	draft := workspace.Draft{Text: strings.TrimSpace(c.draft.Peek()), Attachments: c.attachments.Peek()}
	if draft.Text == "" && len(draft.Attachments) == 0 {
		return
	}
	if len(c.pending.Peek()) >= storage.MaxPending || len(draft.Text) > storage.MaxPendingText {
		c.notice.Set(a.words("Queue limit: 16 messages, 128 KiB of text each.", "最多排队 16 条消息，每条正文上限 128 KiB。"))
		return
	}
	chat := c.chat.Peek()
	c.queueWrite.Set(true)
	c.preparing.Set(true)
	runJob(a, c.notice, func(ctx context.Context) (workspace.Pending, error) {
		return a.store.Enqueue(ctx, chat, draft)
	}, func(item workspace.Pending, err error) {
		c.queueWrite.Set(false)
		c.preparing.Set(false)
		if err != nil {
			c.paused.Set(true)
			c.notice.Set(a.words("Could not queue message. Draft kept.", "无法加入队列，草稿已保留。"))
			return
		}
		c.pending.Set(append(slices.Clone(c.pending.Peek()), item))
		c.draft.Set("")
		c.attachments.Set(nil)
		c.draftEpoch++
		c.draftDirty = false
		a.drainQueue(c)
	})
}

func (a *app) drainQueue(c *conversation) {
	items := c.pending.Peek()
	if len(items) == 0 || c.paused.Peek() || c.busy.Peek() || c.queueWrite.Peek() || c.summarizing.Peek() || a.quitting {
		return
	}
	chat := c.chat.Peek()
	if a.sessions[c.id] != c || chat.BranchID != items[0].BranchID || c.savingModel.Peek() > 0 {
		c.paused.Set(true)
		return
	}
	a.startTurn(c, chat.Model, nil, nil, items[0].ID)
}

func (a *app) changePending(c *conversation, item workspace.Pending, remove bool) {
	if c.preparing.Peek() || c.queueWrite.Peek() {
		return
	}
	c.paused.Set(true)
	c.queueWrite.Set(true)
	runJob(a, c.notice, func(ctx context.Context) (struct{}, error) {
		if remove {
			return struct{}{}, a.store.RemovePending(ctx, c.id, item.ID)
		}
		return struct{}{}, a.store.EditPending(ctx, c.id, item.ID, item.Text)
	}, func(_ struct{}, err error) {
		c.queueWrite.Set(false)
		if err != nil {
			c.notice.Set(a.words("Could not update the queued message", "无法更新排队消息"))
			return
		}
		items := slices.Clone(c.pending.Peek())
		for i, p := range items {
			if p.ID == item.ID {
				if remove {
					items = slices.Delete(items, i, i+1)
				} else {
					items[i] = item
				}
				break
			}
		}
		c.pending.Set(items)
		if len(items) == 0 {
			c.paused.Set(false)
		}
	})
}

func (a *app) queueBar(c *conversation) {
	ui.Show(func() bool { return len(c.pending.Get()) > 0 }, func() {
		open := ui.NewSignal(false)
		ui.Row().Style(contentWidth, s.Gap(6), s.Align(s.Center)).Children(func() {
			label := func() string {
				count := len(c.pending.Get())
				if c.paused.Get() {
					return fmt.Sprintf(a.words("Queue paused (%d)", "队列已暂停（%d）"), count)
				}
				return fmt.Sprintf(a.words("Queued (%d)", "排队中（%d）"), count)
			}
			trigger := ui.ButtonBase().Label(label).Style(quiet, s.Padding(0, 8), s.Gap(6)).OnClick(func() { open.Set(!open.Peek()) }).Children(func() {
				ui.Text(label)
				ui.Icon(chevronIcon).Style(s.Width(14), s.Height(14))
			})
			ui.PopoverBase(trigger, open, func(panel ui.Element) {
				panel.Label(a.words("Message queue", "消息队列")).Style(popupPanel, popupMotion(), s.Width(352))
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(196)).Children(func() {
					ui.Dynamic(func() {
						for _, item := range c.pending.Get() {
							ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4), s.Padding(4)).Children(func() {
								ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
									if item.Text != "" {
										ui.Text(item.Text).Style(s.SingleLine(true)).TooltipTruncated()
									}
									if len(item.Files) > 0 {
										ui.Text(strings.Join(item.Files, ", ")).Style(s.TextColor(muted), s.SingleLine(true)).TooltipTruncated()
									}
								})
								iconButton(a.words("Edit queued message", "编辑排队消息"), editIcon).Disabled(c.queueWrite).OnClick(func() {
									c.paused.Set(true)
									open.Set(false)
									a.textDialog(a.words("Edit queued message", "编辑排队消息"), item.Text, func(text string) {
										item.Text = strings.TrimSpace(text)
										a.changePending(c, item, false)
									})
								})
								iconButton(a.words("Remove from queue", "移出队列"), closeIcon).Disabled(c.queueWrite).OnClick(func() {
									open.Set(false)
									a.changePending(c, item, true)
								})
							})
						}
					})
				})
			}, ui.Placement{Side: ui.SideTop, Offset: 6})
			ui.Box().Style(s.Grow(1))
			ui.Dynamic(func() {
				items := c.pending.Get()
				if len(items) == 0 {
					return
				}
				if items[0].BranchID != c.chat.Get().BranchID {
					ui.Button(a.words("Original branch", "原分支")).Disabled(c.busy).OnClick(func() { a.switchBranch(c, items[0].BranchID) })
				} else if c.paused.Get() {
					ui.Button(a.words("Resume queue", "恢复队列")).Disabled(func() bool { return c.queueWrite.Get() || c.preparing.Get() || c.summarizing.Get() }).OnClick(func() {
						c.paused.Set(false)
						a.drainQueue(c)
					})
				} else {
					ui.Button(a.words("Pause queue", "暂停队列")).Style(quiet).OnClick(func() { c.paused.Set(true) })
				}
			})
		})
	})
}
