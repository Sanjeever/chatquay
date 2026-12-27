package desktop

import (
	"context"
	"slices"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

func (c *conversation) windowRows(page []workspace.Message) []*messageRow {
	old := make(map[int64]*messageRow, len(c.rows.Peek()))
	for _, row := range c.rows.Peek() {
		old[row.id] = row
	}
	if c.liveReply != nil {
		old[c.liveReply.id] = c.liveReply
	}
	rows := make([]*messageRow, 0, len(page))
	for _, m := range page {
		row := old[m.ID]
		if row == nil {
			row = newRow(m)
		}
		rows = append(rows, row)
	}
	return rows
}

func (a *app) adjacentPrompt(c *conversation, position int64, next bool) {
	branch := c.chat.Peek().BranchID
	request := c.pageRequest
	runJob(a, c.notice, func(ctx context.Context) (workspace.Anchor, error) {
		return a.store.AdjacentPrompt(ctx, branch, position, next)
	}, func(hit workspace.Anchor, err error) {
		if c.pageRequest != request || c.chat.Peek().BranchID != branch {
			return
		}
		if err != nil {
			c.notice.Set(a.words("Could not locate prompt", "无法定位提问"))
			return
		}
		if hit.MessageID != 0 {
			a.showPosition(c, hit)
		}
	})
}

func (a *app) showPosition(c *conversation, hit workspace.Anchor) {
	branch := c.chat.Peek().BranchID
	c.pageRequest++
	request := c.pageRequest
	c.paging.Set(true)
	runJob(a, c.notice, func(ctx context.Context) (conversationData, error) {
		before := hit.Position + storage.PageSize/2
		page, err := a.store.Page(ctx, branch, before, storage.PageSize)
		if err != nil || len(page) == 0 {
			return conversationData{}, err
		}
		newer, err := a.store.HasLater(ctx, branch, page[len(page)-1].Position)
		return conversationData{page: page, newer: newer}, err
	}, func(data conversationData, err error) {
		if c.pageRequest != request {
			return
		}
		c.paging.Set(false)
		if c.chat.Peek().BranchID != branch {
			return
		}
		if err != nil || len(data.page) == 0 {
			c.notice.Set(a.words("Could not locate message", "无法定位消息"))
			return
		}
		i := slices.IndexFunc(data.page, func(m workspace.Message) bool {
			return m.Position == hit.Position && (hit.MessageID == 0 || hit.MessageID == m.ID)
		})
		if i < 0 {
			c.notice.Set(a.words("Message no longer available", "消息已不存在"))
			return
		}
		hit.MessageID = data.page[i].ID
		c.more.Set(data.page[0].Position > 1)
		c.newer.Set(data.newer || c.liveReply != nil && c.liveReply.message.Peek().Position > data.page[len(data.page)-1].Position)
		c.rows.Set(c.windowRows(data.page))
		c.anchor, c.panelAnchor = hit, hit
		c.jump.Set(workspace.Anchor{})
		c.jump.Set(hit)
		a.write(c.notice, a.words("Could not save reading position", "无法保存阅读位置"), func(ctx context.Context) error { return a.store.SaveAnchor(ctx, branch, hit) }, nil)
	})
}
