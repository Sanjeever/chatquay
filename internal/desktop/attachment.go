package desktop

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/Sanjeever/chatquay/internal/rich"
	"github.com/Sanjeever/chatquay/internal/tools"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) pageDialog(current *conversation, open *ui.Signal[bool]) {
	ui.Dialog(open, func(panel ui.Element) {
		title := a.words("Attach web page", "添加网页正文")
		panel.Label(title).Style(s.Width(480), s.MaxWidth(s.Percent(94)), s.Gap(8))
		value, status := ui.NewSignal(""), ui.NewSignal("")
		ctx, stop := context.WithCancel(a.ctx)
		ui.OnCleanup(stop)
		busy := ui.NewSignal(false)
		load := func() {
			if busy.Peek() {
				return
			}
			address := value.Peek()
			busy.Set(true)
			status.Set("")
			post := ui.Current().Post
			a.workers.Go(func() {
				file, err := tools.ReadPage(ctx, address)
				post(func() {
					if ctx.Err() != nil {
						return
					}
					busy.Set(false)
					if err != nil {
						status.Set(a.words("Enter a direct HTTP(S) page with up to 2 MiB of text. Redirects are blocked.", "请填写不重定向的 HTTP(S) 网页地址，正文上限为 2 MiB。"))
						return
					}
					if current.preparing.Peek() {
						status.Set(a.words("Wait for the pending send to finish.", "请等待当前发送操作完成。"))
						return
					}
					open.Set(false)
					a.receiveAttachments(current, []workspace.Attachment{file}, nil)
				})
			})
		}
		ui.Text(title).Style(s.FontSize(17), s.FontWeight(s.Semibold))
		field := ui.TextInput(value).Placeholder("https://").OnSubmit(load)
		field.Label(a.words("Page URL", "网页地址")).Disabled(busy).Style(s.Width(s.Fill)).Focus()
		ui.Text(a.words("The attachment includes the URL and page text. Remove private query parameters first.", "附件包含网址和网页正文。请先移除网址中的私密参数。")).Style(s.Width(s.Fill), s.TextColor(muted))
		ui.Show(func() bool { return status.Get() != "" }, func() { ui.Text(status).Style(s.Width(s.Fill), s.TextColor(danger)) })
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(6)).Children(func() {
			ui.Button(a.words("Cancel", "取消")).OnClick(func() { open.Set(false) })
			ui.PrimaryButton(func() string {
				if busy.Get() {
					return a.words("Reading…", "正在读取…")
				}
				return a.words("Read and attach", "读取并添加")
			}).Disabled(busy).OnClick(load)
		})
	})
}

func (a *app) window(compact bool) *mygo.Window {
	if compact {
		return a.companion
	}
	return a.main
}

func (a *app) attach(current *conversation, compact bool) {
	parent := a.window(compact)
	title := a.words("Attach files", "添加附件")
	post := a.mainContext.Post
	a.workers.Go(func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: title, Multiple: true})
		if err == nil && len(paths) == 0 {
			return
		}
		var files []workspace.Attachment
		if err == nil {
			files, err = readFiles(a.ctx, files, paths, false)
		}
		post(func() { a.receiveAttachments(current, files, err) })
	})
}

func (a *app) dropAttachments(current *conversation, paths []string) {
	if current.preparing.Peek() {
		return
	}
	post := a.mainContext.Post
	a.workers.Go(func() {
		files, err := readFiles(a.ctx, nil, paths, false)
		post(func() { a.receiveAttachments(current, files, err) })
	})
}

func (a *app) pasteImage(current *conversation) {
	if current.preparing.Peek() {
		return
	}
	post := a.mainContext.Post
	a.workers.Go(func() {
		file, err := rich.PastedImage(mygo.Clipboard.ReadImage())
		post(func() { a.receiveAttachments(current, []workspace.Attachment{file}, err) })
	})
}

func (a *app) receiveAttachments(current *conversation, files []workspace.Attachment, err error) {
	if errors.Is(err, rich.ErrOffice) {
		current.notice.Set(a.words("Could not extract Office text. Check the document format, size and encryption.", "无法提取 Office 正文，请检查格式、大小和加密状态。"))
		return
	}
	if errors.Is(err, rich.ErrPDF) {
		current.notice.Set(a.words("Could not extract PDF text. Check for scans, encryption or more than 1,000 pages.", "无法提取 PDF 文字，请检查是否为扫描件、加密文件或超过 1,000 页。"))
		return
	}
	if err != nil {
		current.notice.Set(a.words("Could not attach these files", "无法添加所选文件"))
		return
	}
	if current.preparing.Peek() || a.sessions[current.id] != current {
		return
	}
	attachments := append(slices.Clone(current.attachments.Peek()), files...)
	total := 0
	for _, file := range attachments {
		total += len(file.Data)
	}
	if len(attachments) > 16 || total > rich.MaxTotal {
		current.notice.Set(a.words("Attachments exceed the 16-file or 32 MiB limit", "附件超过 16 个文件或 32 MiB 的上限"))
		return
	}
	current.attachments.Set(attachments)
	if capability, known := a.capabilityFor(current.chat.Peek().Model); known && capability.Vision != nil && !*capability.Vision {
		for _, file := range files {
			if strings.HasPrefix(file.MIME, "image/") {
				current.notice.Set(a.words("The selected model does not advertise image support", "所选模型未声明支持图片"))
				break
			}
		}
	}
	a.persistDraft(current, true)
}

func readFiles(ctx context.Context, files []workspace.Attachment, paths []string, textOnly bool) ([]workspace.Attachment, error) {
	total := 0
	for _, f := range files {
		total += len(f.Data)
	}
	for _, path := range paths {
		f, err := rich.ReadAttachment(ctx, path)
		if err != nil {
			return nil, err
		}
		if textOnly && f.MIME != "text/plain" {
			return nil, errors.New("project files must be UTF-8 text")
		}
		total += len(f.Data)
		if total > rich.MaxTotal || len(files) >= 16 {
			return nil, errors.New("attachment limit exceeded")
		}
		files = append(files, f)
	}
	return files, nil
}

type attachmentItem struct {
	index int
	file  workspace.Attachment
}

type attachmentKey struct {
	// Index distinguishes duplicate files in the same draft.
	index int
	// Name identifies empty text files.
	name string
	// Data follows the immutable attachment bytes when files are removed.
	data *byte
}

func (a *app) draftAttachments(current *conversation) {
	c := ui.Current()
	ui.Show(func() bool { return len(current.attachments.Get()) > 0 }, func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(func() float32 {
			if c.Size().Get().Height < 440 {
				return 42
			}
			return 80
		})).Children(func() {
			ui.Column().Style(s.Gap(4), s.Padding(4, 8)).Children(func() {
				ui.For(func() []attachmentItem {
					files := current.attachments.Get()
					items := make([]attachmentItem, len(files))
					for i, file := range files {
						items[i] = attachmentItem{i, file}
					}
					return items
				}, func(item attachmentItem) attachmentKey {
					key := attachmentKey{index: item.index, name: item.file.Name}
					if len(item.file.Data) > 0 {
						key.data = &item.file.Data[0]
					}
					return key
				}, func(item attachmentItem) {
					ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(6), s.Padding(0, 4, 0, 8),
						s.Background(surface), s.Radius(8)).Children(func() {
						a.fileButton(item.file)
						iconButton(a.words("Remove attachment", "移除附件"), closeIcon).Style(s.Width(28), s.Height(28), s.MinHeight(28)).
							Disabled(current.preparing).OnClick(func() {
							files := slices.Clone(current.attachments.Peek())
							if item.index < len(files) {
								current.attachments.Set(slices.Delete(files, item.index, item.index+1))
								a.persistDraft(current, true)
							}
						})
					})
				})
			})
		})
	})
}

func (a *app) attachmentPreview(file workspace.Attachment) {
	if !strings.HasPrefix(file.MIME, "image/") {
		a.fileButton(file)
		return
	}
	bitmap := ui.NewSignal[*ui.Bitmap](nil)
	live := true
	ui.OnCleanup(func() { live = false })
	runJob(a, a.notice, func(context.Context) (*ui.Bitmap, error) {
		img, err := rich.DecodeImage(file.Data)
		if err != nil {
			return nil, err
		}
		return ui.NewBitmap(img), nil
	}, func(image *ui.Bitmap, err error) {
		if live && err == nil {
			bitmap.Set(image)
		}
	})
	ui.Show(func() bool { return bitmap.Get() != nil }, func() {
		ui.ButtonBase().Label(file.Name).Style(quiet, s.MaxWidth(s.Percent(100))).OnClick(func() { a.preview.Set(&file) }).Children(func() {
			ui.Image(func() ui.ImageSource { return bitmap.Get() }).Label(file.Name).
				Style(s.MaxWidth(s.Percent(100)), s.MaxHeight(230), s.Radius(8))
		})
	}, func() { ui.Text(file.Name).Style(s.TextColor(muted), s.FontSize(12)) })
}
