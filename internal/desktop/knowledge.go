package desktop

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Sanjeever/chatquay/internal/rich"
	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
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

func (a *app) embeddingTarget() (workspace.EmbeddingTarget, string) {
	m := a.defaults.Peek().Embedding
	cfg, ok := a.providerFor(m.model())
	if !ok || (cfg.API != workspace.ChatCompletions && cfg.API != workspace.Responses && cfg.API != workspace.Ollama) {
		return workspace.EmbeddingTarget{}, ""
	}
	return workspace.EmbeddingTarget{Provider: cfg.ID, Endpoint: cfg.Endpoint, Model: m.ID}, cfg.Name
}

func (a *app) libraryDocuments(l storage.Library) {
	docs := ui.NewSignalFunc([]storage.Document(nil), nil)
	status := ui.NewSignal("")
	loading := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	retry := ui.NewSignal("")
	target, providerName := a.embeddingTarget()
	indexed := ui.NewSignal(0)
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
		var count int
		runJob(a, status, func(ctx context.Context) ([]storage.Document, error) {
			if target.Model != "" {
				raw, err := json.Marshal(target)
				if err != nil {
					return nil, err
				}
				count, err = a.store.VectorCount(ctx, []string{l.ID}, string(raw))
				if err != nil {
					return nil, err
				}
			}
			return a.store.Documents(ctx, l.ID)
		}, func(items []storage.Document, err error) {
			if !live {
				return
			}
			loading.Set(false)
			if err != nil {
				status.Set(a.words("Could not load documents", "无法加载文档"))
				return
			}
			docs.Set(items)
			indexed.Set(count)
		})
	}
	refresh()
	a.searchLibrary(l, docs)
	if target.Model != "" {
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Text(func() string {
				total := 0
				for _, d := range docs.Get() {
					total += d.Sections
				}
				return fmt.Sprintf("%s · %d / %d", target.Model, indexed.Get(), total)
			}).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true)).TooltipTruncated()
			ui.Button(a.words("Build embeddings…", "建立向量索引…")).Disabled(func() bool { return busy.Get() || loading.Get() || len(docs.Get()) == 0 }).OnClick(func() {
				a.confirmAction(a.words("Send sections for embedding?", "发送文档片段以生成向量？"),
					fmt.Sprintf(a.words("New or changed sections in %s will be sent to %s (%s). Charges may apply. Changing models replaces old vectors.",
						"将把 %s 中新增或变化的片段发送到 %s（%s），可能产生费用。更换模型会替换旧向量。"), l.Name, providerName, target.Endpoint),
					a.words("Send", "发送"), func() {
						if !live || busy.Peek() {
							return
						}
						ctx, stop := context.WithTimeout(a.ctx, 15*time.Minute)
						cancel = stop
						busy.Set(true)
						status.Set(a.words("Building embeddings…", "正在生成向量…"))
						post := a.mainContext.Post
						a.workers.Go(func() {
							defer stop()
							err := a.gen.EmbedLibrary(ctx, l.ID, target, func(n int) {
								post(func() {
									if live {
										status.Set(fmt.Sprintf(a.words("Embedded %d sections", "已生成 %d 个片段的向量"), n))
									}
								})
							})
							post(func() {
								if !live {
									return
								}
								busy.Set(false)
								cancel = nil
								switch {
								case err == nil:
									status.Set("")
								case errors.Is(err, context.Canceled):
									status.Set(a.words("Indexing canceled", "索引已取消"))
								default:
									status.Set(a.words("Embedding failed. Build again to continue.", "生成向量失败，再次建立索引可继续。"))
								}
								refresh()
							})
						})
					})
			})
		})
	} else {
		ui.Button(a.words("Choose an OpenAI or Ollama embedding model…", "选择 OpenAI 或 Ollama 向量模型…")).Style(quiet, s.AlignSelf(s.Start)).OnClick(func() { a.configPage.Set("models") })
	}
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

func (a *app) searchLibrary(l storage.Library, docs *ui.Signal[[]storage.Document]) {
	query := ui.NewSignal("")
	busy := ui.NewSignal(false)
	status := ui.NewSignal("")
	matches := ui.NewSignalFunc([]workspace.Source(nil), nil)
	ctx, stop := context.WithCancel(a.ctx)
	ui.OnCleanup(stop)
	var request uint64
	reset := func() {
		request++
		matches.Set(nil)
		status.Set("")
	}
	watchEdits(query, func(string) { reset() })
	ui.WatchFunc(docs.Get, func(_, _ []storage.Document) { reset() }, nil)
	search := func() {
		term := strings.TrimSpace(query.Peek())
		if term == "" || busy.Peek() {
			return
		}
		busy.Set(true)
		reset()
		id := request
		post := a.mainContext.Post
		a.workers.Go(func() {
			hits, err := a.store.Retrieve(ctx, []string{l.ID}, term)
			post(func() {
				if ctx.Err() != nil {
					return
				}
				busy.Set(false)
				if id != request {
					return
				}
				if err != nil {
					status.Set(a.words("Library search failed", "知识库检索失败"))
					return
				}
				if len(hits) == 0 {
					status.Set(a.words("No matching sections", "没有匹配片段"))
				}
				matches.Set(hits)
			})
		})
	}
	ui.Show(func() bool { return len(docs.Get()) > 0 }, func() {
		label := a.words("Search locally", "本地检索")
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.TextInput(query).Placeholder(label).OnSubmit(search).Label(label).Style(s.Grow(1), s.MinWidth(0))
			ui.Button(a.words("Search", "检索")).Disabled(func() bool { return busy.Get() || strings.TrimSpace(query.Get()) == "" }).OnClick(search)
		})
		ui.Show(func() bool { return status.Get() != "" }, func() { ui.Text(status).Style(s.TextColor(muted)) })
		ui.Dynamic(func() {
			for _, hit := range matches.Get() {
				title := fmt.Sprintf("%s §%d", hit.File, hit.Section)
				ui.ButtonBase().Label(title).Style(quiet, s.Width(s.Fill), s.Padding(6, 8), s.Justify(s.Start)).OnClick(func() {
					a.preview.Set(&workspace.Attachment{Name: title, MIME: "text/plain", Data: []byte(hit.Text)})
				}).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						ui.Text(title).Style(s.SingleLine(true))
						ui.Text(strings.Join(strings.Fields(hit.Text), " ")).Style(s.TextColor(muted), s.FontSize(12), s.SingleLine(true))
					})
				})
			}
		})
	})
}
