package desktop

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/Sanjeever/chatquay/internal/credentials"
	"github.com/Sanjeever/chatquay/internal/provider"
	"github.com/Sanjeever/chatquay/internal/rich"
	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type imageStudio struct {
	open, busy                    *ui.Signal[bool]
	prompt, size, quality, status *ui.Signal[string]
	model                         *ui.Signal[workspace.Model]
	reference                     *ui.Signal[*workspace.Attachment]
	revision                      *ui.Signal[int]
	cancel                        context.CancelFunc
}

func newImageStudio() *imageStudio {
	return &imageStudio{open: ui.NewSignal(false), busy: ui.NewSignal(false), prompt: ui.NewSignal(""), size: ui.NewSignal("auto"), quality: ui.NewSignal("auto"), status: ui.NewSignal(""), model: ui.NewSignal(workspace.Model{}), reference: ui.NewSignal[*workspace.Attachment](nil), revision: ui.NewSignal(0)}
}

func (a *app) imageDialog(panel ui.Element) {
	st := a.images
	var cancelSave func()
	watchEdits(st.prompt, func(value string) {
		if cancelSave != nil {
			cancelSave()
		}
		cancelSave = ui.Current().After(350*time.Millisecond, func() {
			cancelSave = nil
			a.savePreference("image_draft", value)
		})
	})
	ui.OnCleanup(func() {
		if cancelSave != nil {
			cancelSave()
			if !a.quitting {
				a.savePreference("image_draft", st.prompt.Peek())
			}
		}
	})
	title := a.words("Images", "图片")
	panel.Label(title).Style(s.Width(720), s.MaxWidth(s.Percent(94)), s.Height(s.Percent(90)), s.MaxHeight(740), s.Gap(12))
	model := func() workspace.Model {
		if m := st.model.Get(); m.ID != "" {
			return m
		}
		return a.defaults.Get().Image.model()
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Text(title).Style(s.FontSize(18), s.FontWeight(s.Semibold), s.Grow(1))
		ui.Button(func() string {
			if m := model(); m.ID != "" {
				return m.ID
			}
			return a.words("Choose image model", "选择图片模型")
		}).Style(quiet, s.MaxWidth(s.Percent(60)), s.SingleLine(true)).Disabled(st.busy).OnClick(func() {
			a.modelChoice.Set(&modelSelection{initial: ui.Untrack(model), choose: st.model.Set})
		})
		iconButton(a.words("Close images", "关闭图片"), closeIcon).OnClick(func() { st.open.Set(false) })
	})
	prompt := a.words("Describe an image or edit", "描述要生成的图片或修改内容")
	ui.TextArea(st.prompt).Lines(2, 4).Placeholder(prompt).Label(prompt).Style(s.Width(s.Fill)).Focus()
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		option := func(label string, setting *ui.Signal[string], values, labels []string) {
			ui.ButtonBase().Label(label).Disabled(st.busy).Style(action, s.Width(144), s.Padding(0, 8), s.Background(surface), s.BorderWidth(1), s.BorderColor(controlLine), s.Gap(6)).Children(func() {
				ui.Text(func() string {
					value := setting.Get()
					for i, item := range values {
						if value == item {
							return label + " · " + labels[i]
						}
					}
					return value
				}).Style(s.Grow(1), s.SingleLine(true), s.FontSize(13))
				ui.Icon(chevronIcon).Style(s.Width(14), s.Height(14))
			}).PopoverMenuButton(func(menu *ui.Menu) {
				for i, value := range values {
					menu.Item(labels[i]).Checked(setting.Peek() == value).OnClick(func() { setting.Set(value) })
				}
			})
		}
		option(a.words("Size", "尺寸"), st.size, []string{"auto", "1024x1024", "1536x1024", "1024x1536"}, []string{a.words("Auto", "自动"), "1024×1024", "1536×1024", "1024×1536"})
		option(a.words("Quality", "质量"), st.quality, []string{"auto", "low", "medium", "high"}, []string{a.words("Auto", "自动"), a.words("Low", "低"), a.words("Medium", "中"), a.words("High", "高")})
		ui.Button(a.words("Reference…", "参考图…")).Disabled(st.busy).OnClick(a.pickImageReference)
		ui.Box().Style(s.Grow(1))
		ui.Show(st.busy, func() {
			ui.Button(a.words("Stop", "停止")).OnClick(func() {
				if st.cancel != nil {
					st.cancel()
				}
			})
		}, func() {
			ui.PrimaryButton(func() string {
				if st.reference.Get() != nil {
					return a.words("Edit image", "编辑图片")
				}
				return a.words("Generate", "生成图片")
			}).Disabled(func() bool { return strings.TrimSpace(st.prompt.Get()) == "" || model().ID == "" }).
				OnClick(func() { a.generateImage(ui.Untrack(model)) })
		})
	})
	ui.Dynamic(func() {
		if ref := st.reference.Get(); ref != nil {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				a.fileButton(*ref)
				iconButton(a.words("Remove reference", "移除参考图"), closeIcon).Disabled(st.busy).OnClick(func() { st.reference.Set(nil) })
				ui.Text(a.words("Sent with your prompt", "随提示词发送")).Style(s.TextColor(muted), s.FontSize(12))
			})
		}
	})
	ui.Show(func() bool { return st.status.Get() != "" }, func() { ui.Text(st.status).Style(s.TextColor(muted)) })
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(line))
	ui.Dynamic(func() {
		st.revision.Get()
		a.gallery()
	})
}

func (a *app) pickImageReference() {
	parent, post := a.main, a.mainContext.Post
	title := a.words("Choose reference image", "选择参考图")
	st := a.images
	a.workers.Go(func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: title, Filters: []mygo.FileFilter{{Name: "PNG, JPEG, WebP", Extensions: []string{"png", "jpg", "jpeg", "webp"}}}})
		if err == nil && len(paths) == 0 {
			return
		}
		var file workspace.Attachment
		if err == nil {
			file, err = rich.ReadAttachment(a.ctx, paths[0])
		}
		post(func() {
			if err != nil || file.MIME == "image/gif" || !strings.HasPrefix(file.MIME, "image/") {
				st.status.Set(a.words("Choose a PNG, JPEG or WebP image up to 16 MiB.", "请选择不超过 16 MiB 的 PNG、JPEG 或 WebP 图片。"))
				return
			}
			st.status.Set("")
			st.reference.Set(&file)
		})
	})
}

func (a *app) generateImage(model workspace.Model) {
	st := a.images
	if st.busy.Peek() {
		return
	}
	cfg, ok := a.providerFor(model)
	if !ok || (cfg.API != workspace.ChatCompletions && cfg.API != workspace.Responses) {
		st.status.Set(a.words("Choose an OpenAI-compatible image model.", "请选择兼容 OpenAI 图片接口的模型。"))
		return
	}
	in := provider.ImageRequest{Model: model.ID, Prompt: strings.TrimSpace(st.prompt.Peek()), Size: st.size.Peek(), Quality: st.quality.Peek(), Reference: st.reference.Peek()}
	if in.Prompt == "" || len(in.Prompt) > 65536 {
		st.status.Set(a.words("Enter a prompt up to 64 KiB.", "请输入不超过 64 KiB 的提示词。"))
		return
	}
	ctx, cancel := context.WithTimeout(a.ctx, 5*time.Minute)
	st.cancel = cancel
	st.busy.Set(true)
	st.status.Set(a.words("Generating image…", "正在生成图片…"))
	post := a.mainContext.Post
	a.workers.Go(func() {
		defer cancel()
		key, err := a.secrets.Get(cfg.ID)
		if errors.Is(err, credentials.ErrNotFound) {
			key, err = "", nil
		}
		var raw []byte
		if err == nil {
			raw, err = a.client.Image(ctx, cfg, key, in)
		}
		var file workspace.Attachment
		var thumb []byte
		if err == nil {
			file, thumb, err = rich.GalleryImage(raw)
		}
		if err == nil {
			_, err = a.store.SaveImage(ctx, storage.ImageEntry{Prompt: in.Prompt, Size: in.Size, Quality: in.Quality, Model: in.Model, Thumbnail: thumb}, file)
		}
		stopped := errors.Is(ctx.Err(), context.Canceled)
		post(func() {
			st.cancel = nil
			st.busy.Set(false)
			switch {
			case err == nil:
				st.status.Set("")
				st.revision.Set(st.revision.Peek() + 1)
			case stopped:
				st.status.Set(a.words("Stopped", "已停止"))
			case file.Data != nil:
				st.status.Set(a.words("Could not save to the gallery. Save a copy from the preview.", "无法保存到图库，请从预览中另存一份。"))
				a.preview.Set(&file)
			default:
				st.status.Set(a.words("Image request failed. Check the model, API key and image parameters.", "图片请求失败，请检查模型、API 密钥和图片参数。"))
			}
		})
	})
}

func (a *app) gallery() {
	st := a.images
	type card struct {
		entry  storage.ImageEntry
		bitmap *ui.Bitmap
		day    string
	}
	items := ui.NewSignalFunc([]card(nil), nil)
	more, previous, busy := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	live := true
	ui.OnCleanup(func() { live = false })
	cursors := []int64{math.MaxInt64}
	load := func(next []int64) {
		busy.Set(true)
		runJob(a, st.status, func(ctx context.Context) ([]card, error) {
			rows, err := a.store.Images(ctx, next[len(next)-1])
			if err != nil {
				return nil, err
			}
			cards := make([]card, 0, len(rows))
			lastDay := ""
			for _, row := range rows {
				img, err := rich.DecodeImage(row.Thumbnail)
				if err != nil {
					return nil, err
				}
				item := card{entry: row, bitmap: ui.NewBitmap(img)}
				day := time.UnixMilli(row.Created).Format("2006-01-02")
				if day != lastDay {
					item.day = day
					lastDay = day
				}
				cards = append(cards, item)
			}
			return cards, nil
		}, func(cards []card, err error) {
			if !live {
				return
			}
			busy.Set(false)
			if err != nil {
				st.status.Set(a.words("Could not load images", "无法加载图片"))
				return
			}
			cursors = next
			previous.Set(len(next) > 1)
			more.Set(len(cards) > storage.GallerySize)
			items.Set(cards[:min(len(cards), storage.GallerySize)])
		})
	}
	load(cursors)
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
		ui.Text(a.words("Gallery", "图库")).Style(s.FontWeight(s.Semibold), s.Grow(1))
		ui.Show(previous, func() {
			ui.Button(a.words("Newer", "较新")).Disabled(busy).OnClick(func() { load(cursors[:len(cursors)-1]) })
		})
		ui.Show(more, func() {
			ui.Button(a.words("Older", "较早")).Disabled(busy).OnClick(func() { page := items.Peek(); load(append(cursors, page[len(page)-1].entry.ID)) })
		})
	})
	ui.Show(func() bool { return len(items.Get()) == 0 }, func() {
		ui.Text(func() string {
			if busy.Get() {
				return a.words("Loading…", "正在加载…")
			}
			return a.words("No images yet", "暂无图片")
		}).Style(s.TextColor(muted))
	})
	ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
		ui.For(items, func(item card) int64 { return item.entry.ID }, func(item card) {
			row := item.entry
			if item.day != "" {
				ui.Text(item.day).Style(s.FontSize(12), s.TextColor(muted), s.Padding(8, 0, 2))
			}
			view := func(edit bool) {
				runJob(a, st.status, func(ctx context.Context) (workspace.Attachment, error) { return a.store.Image(ctx, row.ID) }, func(file workspace.Attachment, err error) {
					if err != nil {
						st.status.Set(a.words("Could not open image", "无法打开图片"))
						return
					}
					if edit {
						st.reference.Set(&file)
					} else {
						a.preview.Set(&file)
					}
				})
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12), s.Padding(6, 0)).Children(func() {
				ui.ButtonBase().Label(a.words("Preview image", "预览图片")).Style(quiet, s.Width(82), s.Height(82)).OnClick(func() { view(false) }).Children(func() {
					ui.Image(item.bitmap).Fit(ui.Contain).Style(s.Width(80), s.Height(80), s.Radius(6))
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
					ui.Text(row.Prompt).Style(s.SingleLine(true)).TooltipTruncated()
					size := row.Size
					if size == "auto" {
						size = a.words("Auto", "自动")
					}
					ui.Text(fmt.Sprintf("%s · %s · %s", row.Model, size, time.UnixMilli(row.Created).Format("15:04"))).Style(s.FontSize(12), s.TextColor(muted), s.SingleLine(true))
				})
				iconButton(a.words("Image actions", "图片操作"), moreIcon).PopoverMenuButton(func(menu *ui.Menu) {
					menu.Item(a.words("Use as reference", "用作参考图")).Disabled(st.busy.Peek()).OnClick(func() { view(true) })
					menu.Item(a.words("Reuse prompt", "复用提示词")).OnClick(func() { st.prompt.Set(row.Prompt); st.size.Set(row.Size); st.quality.Set(row.Quality) })
					menu.Item(a.words("Delete image…", "删除图片…")).Danger().OnClick(func() {
						a.confirm(a.words("Delete image?", "删除图片？"), row.Model, func() {
							a.write(st.status, a.words("Could not delete image", "无法删除图片"), func(ctx context.Context) error { return a.store.DeleteImage(ctx, row.ID) }, func() { st.revision.Set(st.revision.Peek() + 1) })
						})
					})
				})
			})
		})
	})
}
