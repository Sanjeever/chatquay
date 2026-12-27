package desktop

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/transcript"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) confirm(title, detail string, action func()) {
	a.confirmAction(title, detail, a.words("Delete", "删除"), action)
}

func (a *app) confirmAction(title, detail, remove string, action func()) {
	parent := a.main
	if a.companion != nil && a.companion.IsFocused() {
		parent = a.companion
	}
	post := a.mainContext.Post
	cancel := a.words("Cancel", "取消")
	a.workers.Go(func() {
		result, err := mygo.Dialog.Message(mygo.MessageOptions{Parent: parent, Type: mygo.MessageWarning,
			Message: title, Detail: detail, Buttons: []string{cancel, remove}, DestructiveButtons: []int{1}})
		if err == nil && result.Button == 1 {
			post(action)
		}
	})
}

func (a *app) chatMenu(menu *ui.Menu, current *conversation, compact bool) {
	chat := current.chat.Peek()
	menu.Item(a.words("Rename…", "重命名…")).OnClick(func() {
		a.textDialog(a.words("Rename conversation", "重命名对话"), chat.Title, func(value string) {
			chat.Title = strings.TrimSpace(value)
			a.updateChat(current, chat)
		})
	})
	label := a.words("Pin conversation", "置顶对话")
	menu.Item(a.words("Conversation settings…", "对话设置…")).OnClick(func() {
		options := current.chat.Peek().Assistant
		options.Model = current.chat.Peek().Model
		a.chatOptions.Set(&options)
	})
	if chat.Pinned {
		label = a.words("Unpin conversation", "取消置顶")
	}
	menu.Item(label).OnClick(func() { chat.Pinned = !chat.Pinned; a.updateChat(current, chat) })
	archive := !chat.Archived
	archiveLabel := a.words("Archive", "归档")
	if !archive {
		archiveLabel = a.words("Unarchive", "取消归档")
	}
	menu.Item(archiveLabel).OnClick(func() { a.organize([]string{chat.ID}, nil, &archive, current.notice, nil) })
	menu.Item(a.words("Move to folder…", "移至文件夹…")).OnClick(func() {
		a.textDialog(a.words("Folder name (blank to remove)", "文件夹名称（留空移出）"), chat.Folder, func(value string) {
			folder := strings.TrimSpace(value)
			a.organize([]string{chat.ID}, &folder, nil, current.notice, nil)
		})
	})
	blocked := current.busy.Peek() || current.queueWrite.Peek() || current.summarizing.Peek()
	menu.Item(a.words("New topic", "新话题")).Disabled(blocked || len(current.rows.Peek()) == 0).OnClick(func() { a.switchBranch(current, 0) })
	menu.Item(a.words("Topics and branches…", "话题与分支…")).Disabled(blocked).OnClick(func() {
		a.versions.Set(&branchSelection{current: current, history: true})
	})
	for _, assistant := range a.assistants.Peek() {
		menu.Item(a.words("Use assistant ", "使用助手 ") + assistant.Name).OnClick(func() {
			chat.Assistant = assistant
			if assistant.Model.ID != "" {
				chat.Model = assistant.Model
			}
			a.updateChat(current, chat)
		})
	}
	if chat.ProjectID != "" {
		menu.Item(a.words("Remove from project", "移出项目")).OnClick(func() {
			chat.ProjectID = ""
			a.updateChat(current, chat)
		})
	}
	for _, project := range a.projects.Peek() {
		if project.ID != chat.ProjectID {
			menu.Item(a.words("Move to ", "移至 ") + project.Name).OnClick(func() {
				chat.ProjectID = project.ID
				a.updateChat(current, chat)
			})
		}
	}
	menu.Separator()
	menu.Submenu(a.words("Export conversation", "导出对话"), func(formats *ui.Menu) {
		for _, format := range []struct{ label, extension string }{
			{"Markdown", "md"}, {a.words("Plain text", "纯文本"), "txt"}, {"HTML", "html"}, {"JSON", "json"},
			{a.words("All topics and branches (JSON)", "全部话题和分支（JSON）"), "history"},
		} {
			formats.Item(format.label + "…").OnClick(func() {
				a.exportTranscript(current, compact, format.extension)
			})
		}
	}).Disabled(current.exporting.Peek())
	menu.Item(a.words("Context summary…", "上下文摘要…")).Disabled(blocked).OnClick(func() { a.editSummary(current) })
	menu.Item(a.words("Generate context summary…", "生成上下文摘要…")).Disabled(blocked).OnClick(func() { a.generateSummary(current) })
	menu.Item(a.words("Delete conversation…", "删除对话…")).OnClick(func() {
		if current.busy.Peek() {
			return
		}
		a.confirm(a.words("Delete conversation?", "删除对话？"), a.chatTitle(chat.Title), func() {
			a.write(current.notice, a.words("Could not delete conversation", "无法删除对话"), func(ctx context.Context) error {
				return a.store.DeleteChat(ctx, chat.ID)
			}, func() {
				current.draftDirty = false
				delete(a.sessions, chat.ID)
				chats := slices.DeleteFunc(slices.Clone(a.chats.Peek()), func(c workspace.Chat) bool { return c.ID == chat.ID })
				a.chats.Set(chats)
				if a.active.Peek() == current {
					if len(chats) == 0 {
						a.newChat("", workspace.Assistant{})
					} else {
						a.selectChat(chats[0], workspace.Anchor{})
					}
				}
			})
		})
	})
}

func (a *app) messageMenu(menu *ui.Menu, current *conversation, row *messageRow, user bool) {
	message := row.message.Peek()
	a.textMenu(menu, current, message.Text)
	if current.busy.Peek() {
		menu.Item(a.words("Copy", "复制")).OnClick(func() { ui.Current().WriteClipboard(message.Text) })
		return
	}
	a.messageOperations(menu, current, message, user)
}

func (a *app) textMenu(menu *ui.Menu, current *conversation, value string) {
	input := a.mainInput
	if ui.Current() != a.mainContext {
		input = a.panelInput
	}
	if value != "" && input != nil {
		menu.Item(a.words("Translate or proofread…", "翻译或校对…")).OnClick(func() {
			a.textTask.Set(&textTask{current: current, source: value, input: input})
		})
		menu.Item(a.words("Quote in draft", "引用到草稿")).Disabled(current.preparing.Peek()).OnClick(func() {
			if !input.Valid() || current != a.active.Peek() || current.preparing.Peek() {
				return
			}
			text := strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", "\n"), "\r", "\n")
			quote := "> " + strings.ReplaceAll(strings.TrimRight(text, "\n"), "\n", "\n> ") + "\n\n"
			draft := current.draft.Peek()
			if draft != "" && !strings.HasSuffix(draft, "\n") {
				quote = "\n\n" + quote
			}
			end := utf8.RuneCountInString(draft)
			input.ReplaceText(end, end, quote)
			input.Focus()
		})
	}
}

func (a *app) messageOperations(menu *ui.Menu, current *conversation, message workspace.Message, user bool) {
	chat := current.chat.Peek()
	if user {
		menu.Item(a.words("Edit and resend…", "编辑并重发…")).OnClick(func() {
			a.textDialog(a.words("Edit message", "编辑消息"), message.Text, func(text string) {
				runJob(a, current.notice, func(ctx context.Context) ([]workspace.Attachment, error) {
					return a.store.Attachments(ctx, message.ID)
				}, func(files []workspace.Attachment, err error) {
					if err == nil && (strings.TrimSpace(text) != "" || len(files) > 0) {
						cutoff := message.Position - 1
						a.generate(current, chat.Model, &workspace.Message{Text: text, Attachments: files}, &cutoff)
					}
				})
			})
		})
	} else {
		menu.Item(a.words("Retry", "重试")).OnClick(func() {
			a.retryReply(current, message, current.chat.Peek().Model)
		})
		menu.Item(a.words("Retry with model…", "换模型重试…")).OnClick(func() {
			a.modelChoice.Set(&modelSelection{initial: chat.Model, choose: func(model workspace.Model) {
				a.retryReply(current, message, model)
			}})
		})
		menu.Item(a.words("Reply versions…", "回复版本…")).OnClick(func() { a.replyVersions(current, message) })
	}
	menu.Item(a.words("Branch from here", "从此处分支")).OnClick(func() {
		title := a.chatTitle(chat.Title) + a.words(" (branch)", "（分支）")
		runJob(a, current.notice, func(ctx context.Context) (workspace.Chat, error) {
			return a.store.ForkChat(ctx, chat, message.Position, title)
		}, func(branched workspace.Chat, err error) {
			if err != nil {
				current.notice.Set(a.words("Could not create branch", "无法创建分支"))
				return
			}
			a.upsertChat(branched)
			a.selectChat(branched, workspace.Anchor{})
		})
	})
	menu.Submenu(a.words("Delete messages", "删除消息"), func(options *ui.Menu) {
		for _, choice := range []struct {
			label string
			scope storage.DeleteScope
		}{
			{a.words("This message", "这条消息"), storage.OneMessage},
			{a.words("Earlier messages", "此前的消息"), storage.BeforeMessage},
			{a.words("This and later messages", "这条及之后的消息"), storage.FromMessage},
		} {
			options.Item(choice.label + "…").Danger().Disabled(choice.scope == storage.BeforeMessage && message.Position == 1).OnClick(func() {
				a.confirm(a.words("Delete messages from this branch?", "从当前分支删除消息？"), choice.label+a.words(". This also clears any summary covering deleted messages.", "。同时清除包含已删消息的摘要。"), func() {
					a.deleteMessages(current, chat, message, choice.scope)
				})
			})
		}
	}).Disabled(current.summarizing.Peek() || current.queueWrite.Peek())
}

func (a *app) deleteMessages(current *conversation, chat workspace.Chat, message workspace.Message, scope storage.DeleteScope) {
	if current.busy.Peek() || current.summarizing.Peek() || current.queueWrite.Peek() || current.chat.Peek().BranchID != chat.BranchID {
		current.notice.Set(a.words("Conversation changed. Select the messages again.", "对话已变化，请重新选择消息。"))
		return
	}
	current.paused.Set(true)
	current.queueWrite.Set(true)
	runJob(a, current.notice, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, a.store.DeleteMessages(ctx, chat, message, scope)
	}, func(_ struct{}, err error) {
		current.queueWrite.Set(false)
		if err != nil {
			current.notice.Set(a.words("Could not delete messages", "无法删除消息"))
			return
		}
		current.anchor, current.panelAnchor = workspace.Anchor{}, workspace.Anchor{}
		current.summaryDraft.Set(nil)
		current.liveReply = nil
		current.rows.Set(nil)
		current.more.Set(false)
		current.newer.Set(false)
		a.newest(current)
	})
}

func (a *app) retryReply(current *conversation, message workspace.Message, model workspace.Model) {
	if current.savingModel.Peek() == 0 {
		cutoff := message.Position - 1
		a.generate(current, model, nil, &cutoff)
	}
}

type textEdit struct {
	title, text string
	save        func(string)
}

type modelSelection struct {
	initial workspace.Model
	choose  func(workspace.Model)
}

type branchSelection struct {
	current *conversation
	items   []int64
	history bool
}

func (a *app) textDialog(title, initial string, save func(string)) {
	a.edit.Set(&textEdit{title, initial, save})
}

func (a *app) actionDialogs() {
	ui.DialogFor(a.preview, a.filePreview)
	ui.DialogFor(a.artifact, a.artifactDialog)
	ui.DialogFor(a.textTask, a.writingDialog)
	a.assistantEditor(a.chatOptions, true)
	ui.DialogFor(a.edit, func(edit *textEdit, panel ui.Element) {
		panel.Label(edit.title).Style(s.Width(490), s.MaxWidth(s.Percent(94)), s.Gap(8))
		draft := ui.NewSignal(edit.text)
		save := func() { a.edit.Set(nil); edit.save(draft.Peek()) }
		ui.Text(edit.title).Style(s.FontSize(17), s.FontWeight(s.Semibold))
		ui.TextArea(draft).Lines(2, 8).OnSubmit(save).Label(edit.title).Style(s.Width(s.Fill)).Focus()
		ui.Row().Style(s.Justify(s.End), s.Gap(6)).Children(func() {
			ui.Button(a.words("Cancel", "取消")).OnClick(func() { a.edit.Set(nil) })
			ui.PrimaryButton(a.words("Save", "保存")).OnClick(save)
		})
	})
	ui.Dynamic(func() {
		current := a.modelChoice.Get()
		if current != nil {
			show := ui.NewSignal(true)
			a.modelDialog(show, func() workspace.Model { return current.initial }, func(model workspace.Model) {
				a.modelChoice.Set(nil)
				current.choose(model)
			}, func() { a.modelChoice.Set(nil) })
		}
	})
	ui.DialogFor(a.versions, func(v *branchSelection, panel ui.Element) {
		if v.history {
			a.topicHistory(v.current, panel)
			return
		}
		panel.Label(a.words("Reply versions", "回复版本")).Style(s.Width(360), s.MaxHeight(s.Percent(90)))
		title := a.words("Reply versions", "回复版本")
		ui.Text(title).Style(s.FontSize(17), s.FontWeight(s.Semibold))
		ui.ScrollView().Style(s.Width(s.Fill), s.Shrink(1)).Children(func() {
			for i, branch := range v.items {
				label := fmt.Sprintf(a.words("Version %d", "版本 %d"), i+1)
				ui.Button(label).Style(quiet, s.Width(s.Fill)).OnClick(func() {
					a.versions.Set(nil)
					a.switchBranch(v.current, branch)
				})
			}
		})
	})
}

func (a *app) topicHistory(current *conversation, panel ui.Element) {
	title := a.words("Topics and branches", "话题与分支")
	panel.Label(title).Style(s.Width(456), s.MaxWidth(s.Percent(94)), s.MaxHeight(s.Percent(90)), s.Gap(10))
	ui.Text(title).Style(s.FontWeight(s.Semibold), s.FontSize(17))
	items := ui.NewSignalFunc([]storage.Topic(nil), nil)
	busy, more, previous := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	status := ui.NewSignal("")
	cursors := []int64{0}
	live := true
	ui.OnCleanup(func() { live = false })
	load := func(next []int64) {
		busy.Set(true)
		status.Set("")
		runJob(a, status, func(ctx context.Context) ([]storage.Topic, error) {
			return a.store.Topics(ctx, current.id, next[len(next)-1])
		}, func(page []storage.Topic, err error) {
			if !live {
				return
			}
			busy.Set(false)
			if err != nil {
				status.Set(a.words("Could not load topics", "无法加载话题"))
				return
			}
			cursors = next
			previous.Set(len(next) > 1)
			more.Set(len(page) > storage.PageSize)
			items.Set(page[:min(len(page), storage.PageSize)])
		})
	}
	load(cursors)
	ui.Show(busy, func() { ui.Text(a.words("Loading…", "正在加载…")).Style(s.TextColor(muted)) })
	ui.Show(func() bool { return status.Get() != "" }, func() { ui.Text(status).Style(s.TextColor(danger)) })
	ui.Dynamic(func() {
		page := items.Get()
		ui.ScrollView().Style(s.Width(s.Fill), s.Shrink(1), s.MaxHeight(340)).Children(func() {
			for _, topic := range page {
				text := strings.Join(strings.Fields(topic.Preview), " ")
				if text == "" {
					text = a.words("Topic", "话题") + fmt.Sprintf(" #%d", topic.Branch)
				}
				isCurrent := func() bool { return current.chat.Get().BranchID == topic.Branch }
				ui.ButtonBase().Label(text).AccessSelected(isCurrent).Style(quiet, s.Width(s.Fill), s.Padding(6, 10), s.Gap(8), s.When(isCurrent, s.Background(selected))).OnClick(func() {
					a.versions.Set(nil)
					if current.chat.Peek().BranchID != topic.Branch {
						a.switchBranch(current, topic.Branch)
					}
				}).Children(func() {
					ui.Text(text).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true)).TooltipTruncated()
					ui.Text(fmt.Sprintf(a.words("%d messages", "%d 条消息"), topic.Count)).Style(s.TextColor(muted), s.FontSize(12), s.NoShrink(true))
					ui.Show(isCurrent, func() { ui.Icon(checkIcon).Style(s.Width(16), s.Height(16)) })
				})
			}
		})
	})
	ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Show(previous, func() {
			ui.Button(a.words("Newer", "较新")).Disabled(busy).OnClick(func() { load(cursors[:len(cursors)-1]) })
		})
		ui.Show(more, func() {
			ui.Button(a.words("Older", "较早")).Disabled(busy).OnClick(func() { page := items.Peek(); load(append(cursors, page[len(page)-1].Branch)) })
		})
		ui.Box().Style(s.Grow(1))
		ui.Button(a.words("Close", "关闭")).OnClick(func() { a.versions.Set(nil) })
	})
}

func (a *app) replyVersions(current *conversation, message workspace.Message) {
	chat := current.chat.Peek()
	runJob(a, current.notice, func(ctx context.Context) ([]int64, error) {
		prompt, err := a.store.Message(ctx, chat.BranchID, message.Position-1)
		if err != nil {
			return nil, err
		}
		return a.store.Versions(ctx, chat.ID, message.Position, prompt.ID)
	}, func(branches []int64, err error) {
		if err == nil && len(branches) > 0 {
			a.versions.Set(&branchSelection{current: current, items: branches})
		}
	})
}

func (a *app) switchBranch(current *conversation, branch int64) {
	if current.busy.Peek() || current.queueWrite.Peek() || current.summarizing.Peek() {
		return
	}
	current.paused.Set(true)
	current.queueWrite.Set(true)
	selected := current.chat.Peek()
	runJob(a, current.notice, func(ctx context.Context) (conversationData, error) {
		if branch == 0 {
			id, err := a.store.StartTopic(ctx, selected)
			selected.BranchID = id
			return conversationData{chat: selected}, err
		}
		selected.BranchID = branch
		data, err := a.loadConversation(ctx, selected, 0)
		if err != nil {
			return conversationData{}, err
		}
		return data, a.store.SelectBranch(ctx, current.id, branch)
	}, func(data conversationData, err error) {
		current.queueWrite.Set(false)
		if err != nil {
			current.notice.Set(a.words("Could not switch conversation history", "无法切换对话历史"))
			return
		}
		chat := current.chat.Peek()
		chat.BranchID = data.chat.BranchID
		current.summaryDraft.Set(nil)
		current.liveReply = nil
		current.chat.Set(chat)
		a.upsertChat(chat)
		page := data.page
		rows := make([]*messageRow, 0, len(page))
		for _, message := range page {
			rows = append(rows, newRow(message))
		}
		current.rows.Set(rows)
		current.more.Set(len(rows) > 0 && page[0].Position > 1)
		current.newer.Set(data.newer)
		current.anchor, current.panelAnchor = data.anchor, data.anchor
		jump := data.anchor
		if jump.MessageID == 0 {
			jump.MessageID = -chat.BranchID
		}
		current.jump.Set(jump)
	})
}

func (a *app) editSummary(current *conversation) {
	branch := current.chat.Peek().BranchID
	type payload struct {
		previous workspace.Summary
		through  int64
	}
	runJob(a, current.notice, func(ctx context.Context) (payload, error) {
		summary, err := a.store.Summary(ctx, branch)
		if err != nil {
			return payload{}, err
		}
		page, err := a.store.Page(ctx, branch, 0, 1)
		through := summary.Through
		if through == 0 && len(page) > 0 && page[0].Role == workspace.AssistantRole && page[0].Status != workspace.Generating {
			through = page[0].Position
		}
		return payload{summary, through}, err
	}, func(out payload, err error) {
		if err != nil {
			current.notice.Set(a.words("Could not read summary", "无法读取摘要"))
			return
		}
		if current.chat.Peek().BranchID == branch && current == a.active.Peek() {
			a.reviewSummary(current, workspace.Summary{Text: out.previous.Text, Through: out.through})
		}
	})
}

func (a *app) exportTranscript(current *conversation, compact bool, format string) {
	chat := current.chat.Peek()
	title := a.chatTitle(chat.Title)
	extension := format
	if extension == "history" {
		extension = "json"
	}
	parent, post := a.window(compact), a.mainContext.Post
	label := a.words("Export conversation", "导出对话")
	ctx, cancel := context.WithCancel(a.ctx)
	current.stopExport = cancel
	current.exporting.Set(true)
	a.workers.Go(func() {
		defer cancel()
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: parent, Title: label, DefaultPath: "conversation." + extension,
			Filters: []mygo.FileFilter{{Name: extension, Extensions: []string{extension}}}})
		if err == nil && path != "" && ctx.Err() == nil {
			err = transcript.Export(ctx, a.store, chat.BranchID, title, format, path)
		}
		stopped := ctx.Err() != nil
		post(func() {
			current.stopExport = nil
			current.exporting.Set(false)
			if !stopped && err != nil {
				current.notice.Set(a.words("Could not export conversation", "无法导出对话"))
			}
		})
	})
}

func (a *app) saveFile(parent *mygo.Window, title, name, extension string, notice *ui.Signal[string], save func(context.Context, string) error) {
	post := a.mainContext.Post
	a.workers.Go(func() {
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: parent, Title: title, DefaultPath: name,
			Filters: []mygo.FileFilter{{Name: extension, Extensions: []string{extension}}}})
		if err == nil && path == "" {
			return
		}
		if err == nil {
			err = save(a.ctx, path)
		}
		if err != nil {
			post(func() { notice.Set(a.words("Could not save file", "无法保存文件")) })
		}
	})
}
