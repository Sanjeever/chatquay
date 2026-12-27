package desktop

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/Sanjeever/chatquay/internal/generation"
	"github.com/Sanjeever/chatquay/internal/provider"
	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/tools"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

func (a *app) defaultModel() workspace.Model {
	if m := a.defaults.Peek().Chat; m.ID != "" {
		return m.model()
	}
	for _, p := range a.providers.Peek() {
		if len(p.Models) > 0 {
			return workspace.Model{ProviderID: p.ID, ID: p.Models[0]}
		}
	}
	return workspace.Model{}
}

type conversationData struct {
	chat    workspace.Chat
	draft   workspace.Draft
	page    []workspace.Message
	anchor  workspace.Anchor
	newer   bool
	pending []workspace.Pending
}

func (d conversationData) mount() *conversation {
	current := newConversation(d.chat, d.draft, d.page, d.anchor)
	current.newer.Set(d.newer)
	current.pending.Set(d.pending)
	current.paused.Set(len(d.pending) > 0)
	return current
}

func (a *app) loadConversation(ctx context.Context, chat workspace.Chat, position int64) (conversationData, error) {
	draft, err := a.store.Draft(ctx, chat.ID)
	if err != nil {
		return conversationData{}, err
	}
	anchor, err := a.store.Anchor(ctx, chat.BranchID)
	if err != nil {
		return conversationData{}, err
	}
	if position == 0 {
		position = anchor.Position
	}
	var before int64
	if position > 0 {
		before = position + storage.PageSize/2
	}
	page, err := a.store.Page(ctx, chat.BranchID, before, storage.PageSize)
	if err != nil {
		return conversationData{}, err
	}
	newer := false
	if before > 0 && len(page) > 0 {
		newer, err = a.store.HasLater(ctx, chat.BranchID, page[len(page)-1].Position)
	}
	if err != nil {
		return conversationData{}, err
	}
	pending, err := a.store.Pending(ctx, chat.ID)
	return conversationData{chat, draft, page, anchor, newer, pending}, err
}

func (a *app) selectChat(chat workspace.Chat, hit workspace.Anchor) {
	a.navigation++
	order := a.navigation
	if current := a.sessions[chat.ID]; current != nil {
		a.activate(current)
		if hit.Position > 0 {
			a.showPosition(current, hit)
		}
		return
	}
	runJob(a, a.notice, func(ctx context.Context) (conversationData, error) {
		latest, err := a.store.Chat(ctx, chat.ID)
		if err != nil {
			return conversationData{}, err
		}
		return a.loadConversation(ctx, latest, hit.Position)
	}, func(data conversationData, err error) {
		if order != a.navigation {
			return
		}
		if err != nil {
			a.notice.Set(a.words("Could not load conversation", "无法加载对话"))
			return
		}
		current := data.mount()
		a.sessions[current.id] = current
		if hit.MessageID != 0 {
			current.anchor, current.panelAnchor = hit, hit
		}
		a.activate(current)
		if hit.MessageID != 0 {
			current.jump.Set(hit)
		}
	})
}

func (a *app) activate(current *conversation) {
	current.visited = a.navigation
	a.active.Set(current)
	a.settings.Set(false)
	for len(a.sessions) > 12 {
		var oldest *conversation
		for _, entry := range a.sessions {
			if entry != current && !entry.busy.Peek() && !entry.summarizing.Peek() && entry.summaryDraft.Peek() == nil && !entry.queueWrite.Peek() && !entry.draftDirty && (oldest == nil || entry.visited < oldest.visited) {
				oldest = entry
			}
		}
		if oldest == nil {
			break
		}
		delete(a.sessions, oldest.id)
	}
	a.write(a.notice, a.words("Could not save active conversation", "无法保存当前对话"),
		func(ctx context.Context) error { return a.store.SetSetting(ctx, "active_chat", current.id) }, nil)
}

func (a *app) newChat(project string, assistant workspace.Assistant) {
	model := assistant.Model
	if model.ID == "" {
		model = a.defaultModel()
		if current := a.active.Peek(); a.defaults.Peek().Chat.ID == "" && current != nil && current.chat.Peek().Model.ID != "" {
			model = current.chat.Peek().Model
		}
	}
	a.navigation++
	order := a.navigation
	runJob(a, a.notice, func(ctx context.Context) (workspace.Chat, error) {
		return a.store.CreateChat(ctx, workspace.Chat{Model: model, ProjectID: project, Assistant: assistant})
	}, func(chat workspace.Chat, err error) {
		if err != nil {
			a.notice.Set(a.words("Could not create conversation", "无法新建对话"))
			return
		}
		a.upsertChat(chat)
		if order == a.navigation {
			current := newConversation(chat, workspace.Draft{}, nil, workspace.Anchor{})
			a.sessions[chat.ID] = current
			a.activate(current)
		}
	})
}

func (a *app) upsertChat(chat workspace.Chat) {
	chats := slices.DeleteFunc(slices.Clone(a.chats.Peek()), func(c workspace.Chat) bool { return c.ID == chat.ID })
	a.sortChats(append(chats, chat))
}

func (a *app) sortChats(chats []workspace.Chat) {
	slices.SortStableFunc(chats, func(x, y workspace.Chat) int {
		if x.Archived != y.Archived {
			if x.Archived {
				return 1
			}
			return -1
		}
		if x.Pinned != y.Pinned {
			if x.Pinned {
				return -1
			}
			return 1
		}
		return y.Updated.Compare(x.Updated)
	})
	a.chats.Set(chats)
}

func (a *app) updateChat(current *conversation, chat workspace.Chat) {
	before := current.chat.Peek()
	changedSettings := before.Model != chat.Model || before.ProjectID != chat.ProjectID || before.Tools != chat.Tools || before.Assistant.ID != chat.Assistant.ID || !slices.Equal(before.Assistant.Tools, chat.Assistant.Tools)
	if changedSettings && (len(current.pending.Peek()) > 0 || current.queueWrite.Peek()) {
		current.paused.Set(true)
	}
	if changedSettings {
		current.savingModel.Update(func(count int) int { return count + 1 })
	}
	runJob(a, current.notice, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, a.store.UpdateChat(ctx, chat)
	}, func(_ struct{}, err error) {
		if changedSettings {
			current.savingModel.Update(func(count int) int { return count - 1 })
		}
		if err != nil {
			current.notice.Set(a.words("Could not update conversation", "无法更新对话"))
			return
		}
		chat.BranchID = current.chat.Peek().BranchID
		chat.Folder, chat.Archived = current.chat.Peek().Folder, current.chat.Peek().Archived
		chat.Updated = current.chat.Peek().Updated
		current.chat.Set(chat)
		a.upsertChat(chat)
	})
}

func (a *app) persistDraft(current *conversation, attachments bool) {
	current.draftEpoch++
	epoch := current.draftEpoch
	current.draftDirty = true
	draft := workspace.Draft{Text: current.draft.Peek(), Attachments: current.attachments.Peek()}
	a.write(current.notice, a.words("Could not save draft", "无法保存草稿"), func(ctx context.Context) error {
		if attachments {
			return a.store.SaveDraft(ctx, current.id, draft)
		}
		return a.store.SaveDraftText(ctx, current.id, draft.Text)
	}, func() {
		if current.draftEpoch == epoch && current.draft.Peek() == draft.Text {
			current.draftDirty = false
		}
	})
}

func (a *app) loadEarlier(current *conversation) {
	rows := current.rows.Peek()
	if len(rows) == 0 || current.paging.Peek() {
		return
	}
	chat := current.chat.Peek()
	before := rows[0].message.Peek().Position
	current.pageRequest++
	request := current.pageRequest
	current.paging.Set(true)
	runJob(a, current.notice, func(ctx context.Context) ([]workspace.Message, error) {
		return a.store.Page(ctx, chat.BranchID, before, storage.PageSize)
	}, func(messages []workspace.Message, err error) {
		if request != current.pageRequest {
			return
		}
		current.paging.Set(false)
		if current.chat.Peek().BranchID != chat.BranchID {
			return
		}
		if err != nil {
			current.notice.Set(a.words("Could not load messages", "无法加载消息"))
			return
		}
		latest := current.rows.Peek()
		paged := make([]*messageRow, 0, min(storage.MaxPage, len(messages)+len(latest)))
		for _, message := range messages {
			paged = append(paged, newRow(message))
		}
		kept := min(len(latest), storage.MaxPage-len(paged))
		paged = append(paged, latest[:kept]...)
		current.more.Set(len(paged) > 0 && paged[0].message.Peek().Position > 1)
		if kept < len(latest) {
			current.newer.Set(true)
		}
		current.rows.Set(paged)
	})
}

func (a *app) newest(current *conversation) {
	chat := current.chat.Peek()
	liveAtStart := current.liveReply
	current.pageRequest++
	request := current.pageRequest
	current.paging.Set(true)
	runJob(a, current.notice, func(ctx context.Context) ([]workspace.Message, error) {
		return a.store.Page(ctx, chat.BranchID, 0, storage.PageSize)
	}, func(page []workspace.Message, err error) {
		if request != current.pageRequest {
			return
		}
		current.paging.Set(false)
		if current.chat.Peek().BranchID != chat.BranchID {
			return
		}
		if err != nil {
			current.notice.Set(a.words("Could not load messages", "无法加载消息"))
			return
		}
		rows := current.windowRows(page)
		if current.liveReply != nil && current.liveReply != liveAtStart && (len(rows) == 0 || current.liveReply.message.Peek().Position > rows[len(rows)-1].message.Peek().Position) {
			a.newest(current)
			return
		}
		current.more.Set(len(rows) > 0 && page[0].Position > 1)
		current.newer.Set(false)
		current.rows.Set(rows)
		current.panelAnchor = workspace.Anchor{}
		current.anchor = workspace.Anchor{}
		a.write(current.notice, a.words("Could not save reading position", "无法保存阅读位置"),
			func(ctx context.Context) error { return a.store.SaveAnchor(ctx, chat.BranchID, workspace.Anchor{}) }, nil)
		current.jump.Set(workspace.Anchor{MessageID: -time.Now().UnixNano()})
	})
}

func (a *app) send(current *conversation) {
	if current.busy.Peek() {
		current.paused.Set(true)
		a.gen.Stop(current.id)
		return
	}
	if current.savingModel.Peek() > 0 || current.queueWrite.Peek() {
		return
	}
	text := strings.TrimSpace(current.draft.Peek())
	attachments := current.attachments.Peek()
	if text == "" && len(attachments) == 0 {
		return
	}
	model := current.chat.Peek().Model
	if model.ID == "" {
		model = a.defaultModel()
	}
	a.generate(current, model, &workspace.Message{Text: text, Attachments: attachments}, nil)
}

func (a *app) generate(current *conversation, model workspace.Model, prompt *workspace.Message, cutoff *int64) {
	current.paused.Set(len(current.pending.Peek()) > 0)
	a.startTurn(current, model, prompt, cutoff, 0)
}

func (a *app) startTurn(current *conversation, model workspace.Model, prompt *workspace.Message, cutoff *int64, pending int64) {
	if current.busy.Peek() || current.queueWrite.Peek() || current.summarizing.Peek() {
		return
	}
	providers := a.providers.Peek()
	p := slices.IndexFunc(providers, func(p workspace.Provider) bool { return p.ID == model.ProviderID })
	if p < 0 || model.ID == "" {
		current.paused.Set(true)
		current.notice.Set(a.words("Choose a model before sending", "请先选择模型"))
		return
	}
	cfg := providers[p]
	chat := current.chat.Peek()
	chat.Model = model
	current.busy.Set(true)
	a.running.Add(current.id)
	openTools := a.generationTools(current, chat, cfg)
	ask := a.approver(current, cfg)
	recoverTool := func(ctx context.Context, name string) bool {
		return ask(ctx, tools.Operation{Name: "tool_failure", After: name}) == nil
	}
	current.preparing.Set(true)
	current.notice.Set("")
	post := a.mainContext.Post
	run := func(ctx context.Context) (struct{}, error) {
		if err := a.store.UpdateChat(ctx, chat); err != nil {
			return struct{}{}, err
		}
		a.workers.Go(func() {
			var final workspace.Status
			err := a.gen.Run(generation.Request{Chat: chat, Provider: cfg, Prompt: prompt, Cutoff: cutoff, OpenTools: openTools, PendingID: pending, ContinueWithoutTools: recoverTool}, func(u generation.Update) {
				final = u.Reply.Status
				post(func() { a.receive(current, u, cutoff, chat.Model, pending) })
			})
			post(func() {
				current.busy.Set(false)
				a.running.Delete(current.id)
				if !current.queueWrite.Peek() {
					current.preparing.Set(false)
				}
				if final != workspace.Complete || err != nil {
					current.paused.Set(true)
				}
				if errors.Is(err, generation.ErrToolDenied) {
					current.notice.Set(a.words("Tool request denied. Generation stopped.", "工具请求已拒绝，生成已停止。"))
				} else if errors.Is(err, generation.ErrToolSession) {
					current.notice.Set(a.words("Could not start tools. Check the selected sources.", "无法启动工具，请检查已选来源。"))
				} else if errors.Is(err, provider.ErrInterrupted) {
					current.notice.Set(a.words("Incomplete response. Check the output limit or retry.", "回复不完整，请检查输出限制或重试。"))
				} else if errors.Is(err, generation.ErrRetrieval) {
					current.notice.Set(a.words("Check your library index and embedding model, or turn off semantic search.", "请检查知识库索引和向量模型，或关闭语义检索。"))
				} else if err != nil {
					if detail := a.providerError(err); detail != "" {
						current.notice.Set(detail)
					} else {
						current.notice.Set(a.words("Generation failed. Check the provider settings or retry.", "生成失败。请检查服务商设置或重试。"))
					}
				}
				if final == workspace.Complete || final == workspace.Failed {
					a.notifyReply(current, final)
				}
				a.drainQueue(current)
			})
		})
		return struct{}{}, nil
	}
	runJob(a, current.notice, run, func(_ struct{}, err error) {
		if err != nil {
			current.busy.Set(false)
			a.running.Delete(current.id)
			current.preparing.Set(false)
			current.paused.Set(true)
			current.notice.Set(a.words("Could not start generation", "无法开始生成"))
		}
	})
}

func (a *app) receive(current *conversation, update generation.Update, cutoff *int64, model workspace.Model, pending int64) {
	if live := current.liveReply; live != nil && live.id == update.Reply.ID {
		wasGenerating := live.message.Peek().Status == workspace.Generating
		live.message.Set(update.Reply)
		if wasGenerating && cutoff == nil && update.Reply.Status == workspace.Complete {
			a.suggestTitle(current, update.Reply)
			a.maybeAutoSummary(current, update.Reply)
		}
		return
	}
	chat := current.chat.Peek()
	chat.Model = model
	rows := current.rows.Peek()
	if chat.BranchID != update.Branch {
		current.summaryDraft.Set(nil)
		current.newer.Set(false)
		chat.BranchID = update.Branch
		rows = slices.DeleteFunc(slices.Clone(rows), func(row *messageRow) bool {
			return row.message.Peek().Position >= update.Reply.Position
		})
		if update.Prompt != nil {
			rows = slices.DeleteFunc(rows, func(row *messageRow) bool { return row.message.Peek().Position >= update.Prompt.Position })
		}
	}
	current.liveReply = newRow(update.Reply)
	// A concurrent tail read can already contain the durable placeholder.
	changed := slices.DeleteFunc(slices.Clone(rows), func(row *messageRow) bool {
		return row.id == update.Reply.ID || update.Prompt != nil && row.id == update.Prompt.ID
	})
	if update.Prompt != nil {
		changed = append(changed, newRow(*update.Prompt))
		if pending != 0 {
			current.pending.Set(slices.DeleteFunc(slices.Clone(current.pending.Peek()), func(p workspace.Pending) bool { return p.ID == pending }))
		} else if cutoff == nil {
			current.draft.Set("")
			current.attachments.Set(nil)
			current.draftDirty = false
			current.draftEpoch++
		}
		if chat.Title == "" {
			title := []rune(strings.Join(strings.Fields(update.Prompt.Text), " "))
			chat.Title = string(title[:min(54, len(title))])
			if chat.Title == "" && len(update.Prompt.Attachments) > 0 {
				chat.Title = update.Prompt.Attachments[0].Name
			}
			a.updateChat(current, chat)
		}
	}
	chat.Updated = time.Now()
	current.chat.Set(chat)
	a.upsertChat(chat)
	current.preparing.Set(false)
	if current.newer.Peek() && cutoff == nil {
		return
	}
	changed = append(changed, current.liveReply)
	if len(changed) > storage.MaxPage {
		changed = changed[len(changed)-storage.MaxPage:]
		current.more.Set(true)
	}
	current.rows.Set(changed)
	if cutoff != nil {
		current.jump.Set(workspace.Anchor{MessageID: -time.Now().UnixNano()})
	}
}
