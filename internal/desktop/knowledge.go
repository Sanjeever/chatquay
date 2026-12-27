package desktop

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Sanjeever/chatquay/internal/rich"
	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) knowledgePage() {
	selectedID := ui.NewSignal("")
	name := ui.NewSignal("")
	busy := ui.NewSignal(false)
	ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		label := a.words("Library name", "知识库名称")
		create := func() {
			if busy.Peek() || strings.TrimSpace(name.Peek()) == "" {
				return
			}
			value := name.Peek()
			busy.Set(true)
			runJob(a, a.notice, func(ctx context.Context) (storage.Library, error) {
				return a.store.CreateLibrary(ctx, value)
			}, func(l storage.Library, err error) {
				busy.Set(false)
				if err != nil {
					a.notice.Set(a.words("Could not create library. Choose a unique name.", "无法创建知识库，请使用不同的名称。"))
					return
				}
				a.libraries.Set(append(slices.Clone(a.libraries.Peek()), l))
				selectedID.Set(l.ID)
				name.Set("")
				a.notice.Set("")
			})
		}
		ui.TextInput(name).Placeholder(label).OnSubmit(create).Label(label).Style(s.Grow(1), s.MinWidth(0))
		ui.Button(a.words("Create library", "创建知识库")).Disabled(func() bool { return busy.Get() || strings.TrimSpace(name.Get()) == "" }).OnClick(create)
	})
	ui.Text(a.words("Index documents locally. Select libraries in conversation settings to send matching excerpts with your question.",
		"文档在本地建立索引。在对话设置中选择知识库后，匹配片段会随问题一起发送。")).Style(s.Width(s.Fill), s.TextColor(muted))
	ui.For(a.libraries, func(l storage.Library) string { return l.ID }, func(l storage.Library) {
		settingsRow(l.Name, func() {
			ui.Button(a.words("Documents", "文档")).OnClick(func() {
				if selectedID.Peek() == l.ID {
					selectedID.Set("")
				} else {
					selectedID.Set(l.ID)
				}
			})
			ui.Button(a.words("Delete", "删除")).Style(quiet).Disabled(busy).OnClick(func() {
				a.confirm(a.words("Delete library and indexed documents?", "删除知识库及其文档？"), l.Name, func() {
					a.write(a.notice, a.words("Could not delete library", "无法删除知识库"), func(ctx context.Context) error { return a.store.DeleteLibrary(ctx, l.ID) }, func() {
						a.libraries.Set(slices.DeleteFunc(slices.Clone(a.libraries.Peek()), func(item storage.Library) bool { return item.ID == l.ID }))
					})
				})
			})
		})
		ui.Show(func() bool { return selectedID.Get() == l.ID }, func() { a.libraryDocuments(l) })
	})
}

func (a *app) libraryDocuments(l storage.Library) {
	docs := ui.NewSignalFunc([]storage.Document(nil), nil)
	status := ui.NewSignal("")
	loading := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	retry := ui.NewSignal("")
	var cancel context.CancelFunc
	live := true
	ui.OnCleanup(func() {
		live = false
		if cancel != nil {
			cancel()
		}
	})
	refresh := func() {
		loading.Set(true)
		runJob(a, status, func(ctx context.Context) ([]storage.Document, error) { return a.store.Documents(ctx, l.ID) }, func(items []storage.Document, err error) {
			if !live {
				return
			}
			loading.Set(false)
			if err != nil {
				status.Set(a.words("Could not load documents", "无法加载文档"))
				return
			}
			docs.Set(items)
		})
	}
	refresh()
	index := func(path string) {
		if busy.Peek() {
			return
		}
		ctx, stop := context.WithCancel(a.ctx)
		cancel = stop
		busy.Set(true)
		retry.Set("")
		status.Set(a.words("Indexing ", "正在索引 ") + filepath.Base(path))
		post := a.mainContext.Post
		a.workers.Go(func() {
			defer stop()
			file, err := rich.ReadAttachment(ctx, path)
			if err == nil && file.MIME != "text/plain" {
				err = errors.New("text document required")
			}
			if err == nil {
				err = a.store.IndexDocument(ctx, l.ID, file.Name, rich.Chunks(string(file.Data)))
			}
			post(func() {
				if !live {
					return
				}
				busy.Set(false)
				cancel = nil
				if err != nil {
					retry.Set(path)
					if errors.Is(err, context.Canceled) {
						status.Set(a.words("Indexing canceled", "索引已取消"))
						return
					}
					status.Set(a.words("Could not index ", "无法索引 ") + filepath.Base(path))
					return
				}
				status.Set("")
				refresh()
			})
		})
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Button(a.words("Add or update document…", "添加或更新文档…")).Disabled(func() bool { return busy.Get() || loading.Get() }).OnClick(func() {
			parent, post := a.main, a.mainContext.Post
			title := a.words("Choose document", "选择文档")
			a.workers.Go(func() {
				paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: title})
				post(func() {
					if !live {
						return
					}
					if err != nil {
						status.Set(a.words("Could not open document", "无法打开文档"))
						return
					}
					if len(paths) == 0 {
						return
					}
					path := paths[0]
					if slices.ContainsFunc(docs.Peek(), func(doc storage.Document) bool { return doc.Name == filepath.Base(path) }) {
						a.confirmAction(a.words("Replace indexed document?", "替换已索引文档？"), filepath.Base(path), a.words("Replace", "替换"), func() {
							if live {
								index(path)
							}
						})
						return
					}
					index(path)
				})
			})
		})
		ui.Show(busy, func() {
			ui.Button(a.words("Cancel", "取消")).OnClick(func() {
				if cancel != nil {
					cancel()
				}
			})
		})
		ui.Show(func() bool { return retry.Get() != "" }, func() { ui.Button(a.words("Retry", "重试")).OnClick(func() { index(retry.Peek()) }) })
	})
	ui.Show(func() bool { return status.Get() != "" }, func() { ui.Text(status).Style(s.TextColor(muted), s.Width(s.Fill)) })
	ui.Show(func() bool { return !loading.Get() && len(docs.Get()) == 0 }, func() { ui.Text(a.words("No indexed documents", "暂无已索引文档")).Style(s.TextColor(muted)) })
	ui.List(docs, func(d storage.Document) storage.Document { return d }, func(d storage.Document, row ui.ListRow) {
		ui.Row().Style(s.Width(s.Fill), s.Height(40), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text(d.Name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true)).TooltipTruncated()
			ui.Text(fmt.Sprintf(a.words("%d sections", "%d 个片段"), d.Sections)).Style(s.TextColor(muted), s.FontSize(12))
			iconButton(a.words("Remove document", "移除文档"), closeIcon).Disabled(busy).OnClick(func() {
				a.confirm(a.words("Remove indexed document?", "移除已索引文档？"), d.Name, func() {
					a.write(status, a.words("Could not remove document", "无法移除文档"), func(ctx context.Context) error { return a.store.DeleteDocument(ctx, l.ID, d.Name) }, refresh)
				})
			})
		})
	}).EstimatedRowHeight(40).Style(s.Width(s.Fill), s.Height(func() float32 { return float32(min(6, len(docs.Get())) * 40) }))
}
