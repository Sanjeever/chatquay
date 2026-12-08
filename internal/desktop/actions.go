package desktop

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) confirm(title, detail string, action func()) {
	parent := a.main
	if a.companion != nil && a.companion.IsFocused() {
		parent = a.companion
	}
	post := a.mainContext.Post
	remove, cancel := a.words("Delete", "删除"), a.words("Cancel", "取消")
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
	if chat.Pinned {
		label = a.words("Unpin conversation", "取消置顶")
	}
	menu.Item(label).OnClick(func() { chat.Pinned = !chat.Pinned; a.updateChat(current, chat) })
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
	menu.Item(a.words("Export Markdown…", "导出 Markdown…")).OnClick(func() { a.export(current, compact) })
	menu.Item(a.words("Context summary…", "上下文摘要…")).OnClick(func() { a.editSummary(current) })
	menu.Item(a.words("Generate context summary…", "生成上下文摘要…")).OnClick(func() { a.generateSummary(current) })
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
	if current.busy.Peek() {
		menu.Item(a.words("Copy", "复制")).OnClick(func() { ui.Current().WriteClipboard(message.Text) })
		return
	}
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
}

func (a *app) textDialog(title, initial string, save func(string)) {
	a.edit.Set(&textEdit{title, initial, save})
}

func (a *app) actionDialogs() {
	ui.DialogFor(a.edit, func(edit *textEdit, panel ui.Element) {
		panel.Label(edit.title).Style(s.Width(490), s.Gap(8))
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
		panel.Label(a.words("Reply versions", "回复版本")).Style(s.Width(360))
		title := a.words("Reply versions", "回复版本")
		ui.Text(title).Style(s.FontSize(17), s.FontWeight(s.Semibold))
		for i, branch := range v.items {
			label := fmt.Sprintf(a.words("Version %d", "版本 %d"), i+1)
			ui.Button(label).OnClick(func() {
				a.versions.Set(nil)
				a.switchBranch(v.current, branch)
			})
		}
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
			a.versions.Set(&branchSelection{current, branches})
		}
	})
}

func (a *app) switchBranch(current *conversation, branch int64) {
	if current.busy.Peek() {
		return
	}
	runJob(a, current.notice, func(ctx context.Context) ([]workspace.Message, error) {
		page, err := a.store.Page(ctx, branch, 0, storage.PageSize)
		if err != nil {
			return nil, err
		}
		return page, a.store.SelectBranch(ctx, current.id, branch)
	}, func(page []workspace.Message, err error) {
		if err != nil {
			current.notice.Set(a.words("Could not switch reply version", "无法切换回复版本"))
			return
		}
		chat := current.chat.Peek()
		chat.BranchID = branch
		current.chat.Set(chat)
		a.upsertChat(chat)
		rows := make([]*messageRow, 0, len(page))
		for _, message := range page {
			rows = append(rows, newRow(message))
		}
		current.rows.Set(rows)
		current.more.Set(len(rows) > 0 && page[0].Position > 1)
		current.newer.Set(false)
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
		if len(page) > 0 && page[0].Role == workspace.AssistantRole && page[0].Status != workspace.Generating {
			through = page[0].Position
		}
		return payload{summary, through}, err
	}, func(out payload, err error) {
		if err == nil {
			a.textDialog(a.words("Context summary", "上下文摘要"), out.previous.Text, func(text string) {
				value := workspace.Summary{Text: strings.TrimSpace(text), Through: out.through}
				if value.Text == "" {
					value.Through = 0
				}
				a.write(current.notice, a.words("Could not save summary", "无法保存摘要"),
					func(ctx context.Context) error { return a.store.SaveSummary(ctx, branch, value) }, nil)
			})
		}
	})
}

func (a *app) export(current *conversation, compact bool) {
	chat := current.chat.Peek()
	title := a.chatTitle(chat.Title)
	a.saveFile(a.window(compact), a.words("Export Markdown", "导出 Markdown"), "conversation.md", "md",
		current.notice, func(ctx context.Context, path string) error {
			return writeMarkdown(ctx, a.store, chat.BranchID, title, path)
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

func writeMarkdown(ctx context.Context, s *storage.Store, branch int64, title, path string) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".chatquay-export-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	writer := bufio.NewWriter(tmp)
	_, err = fmt.Fprintf(writer, "# %s\n", title)
	// Query bounded pages in forward order for export.
	var next int64 = 1
	for err == nil {
		message, readErr := s.Message(ctx, branch, next)
		if readErr != nil {
			if !storage.NoMessage(readErr) {
				err = readErr
			}
			break
		}
		label := "User"
		if message.Role == workspace.AssistantRole {
			label = "Assistant"
		}
		_, err = fmt.Fprintf(writer, "\n## %s\n\n%s\n", label, message.Text)
		for _, attachment := range message.Attachments {
			if err != nil {
				break
			}
			_, err = fmt.Fprintf(writer, "\n- %s\n", attachment.Name)
		}
		next++
	}
	if err = errors.Join(err, writer.Flush(), tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
