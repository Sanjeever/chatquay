package desktop

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/Sanjeever/chatquay/internal/rich"
	"github.com/Sanjeever/chatquay/internal/workspace"
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *app) fileButton(file workspace.Attachment) {
	ui.ButtonBase().Label(file.Name).Tooltip(a.words("Preview ", "预览 ")+file.Name).Style(quiet, s.MaxWidth(250), s.Gap(6), s.Padding(0, 6), s.TextColor(muted)).
		OnClick(func() { a.preview.Set(&file) }).Children(func() {
		ui.Icon(clipIcon).Style(s.Width(14), s.Height(14), s.NoShrink(true))
		ui.Text(file.Name).Style(s.SingleLine(true), s.MinWidth(0))
	})
}

const previewBytes = 8192

func pageStart(data []byte, page int) int {
	i := min(len(data), page*previewBytes)
	for i < len(data) && !utf8.RuneStart(data[i]) {
		i++
	}
	return i
}

func (a *app) filePreview(file *workspace.Attachment, panel ui.Element) {
	c := ui.Current()
	compact := c != a.mainContext
	panel.Label(file.Name).Style(s.Width(760), s.MaxWidth(s.Percent(94)), s.Height(s.Percent(82)), s.Gap(12))
	status := ui.NewSignal("")
	busy := ui.NewSignal(false)
	imageFile := strings.HasPrefix(file.MIME, "image/")
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Text(file.Name).Style(s.FontWeight(s.Semibold), s.SingleLine(true), s.MinWidth(0), s.Grow(1)).TooltipTruncated()
		ui.Text(fmt.Sprintf("%.1f KiB", float64(len(file.Data))/1024)).Style(s.TextColor(muted), s.FontSize(12))
		iconButton(a.words("Close preview", "关闭预览"), closeIcon).OnClick(func() { a.preview.Set(nil) })
	})
	page := ui.NewSignal(0)
	pages := max(1, (len(file.Data)+previewBytes-1)/previewBytes)
	area := s.Of(s.Width(s.Fill), s.MinHeight(0), s.Grow(1))
	if imageFile {
		bitmap := ui.NewSignal[*ui.Bitmap](nil)
		live := true
		ui.OnCleanup(func() { live = false })
		runJob(a, status, func(context.Context) (*ui.Bitmap, error) {
			img, err := rich.DecodeImage(file.Data)
			if err != nil {
				return nil, err
			}
			return ui.NewBitmap(img), nil
		}, func(img *ui.Bitmap, err error) {
			if !live {
				return
			}
			if err != nil {
				status.Set(a.words("Could not decode image", "无法解码图片"))
				return
			}
			bitmap.Set(img)
		})
		ui.Image(func() ui.ImageSource { return bitmap.Get() }).Fit(ui.Contain).Label(file.Name).Style(area)
	} else {
		ui.Dynamic(func() {
			n := page.Get()
			text := string(file.Data[pageStart(file.Data, n):pageStart(file.Data, n+1)])
			ui.ScrollView().Style(area, s.Background(surface), s.Padding(12), s.Radius(6)).Children(func() {
				ui.Column().Selectable().Style(s.Width(s.Fill)).Children(func() {
					ui.Text(text).Style(s.Width(s.Fill), s.LineHeight(1.55))
				})
			})
		})
	}
	ui.Show(func() bool { return status.Get() != "" }, func() { ui.Text(status).Style(s.TextColor(muted)) })
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
		if !imageFile && pages > 1 {
			iconButton(a.words("Previous page", "上一页"), backIcon).Disabled(func() bool { return page.Get() == 0 }).OnClick(func() { page.Set(page.Peek() - 1) })
			ui.Text(func() string { return fmt.Sprintf("%d / %d", page.Get()+1, pages) }).Style(s.FontSize(12))
			iconButton(a.words("Next page", "下一页"), nextIcon).Disabled(func() bool { return page.Get()+1 >= pages }).OnClick(func() { page.Set(page.Peek() + 1) })
		}
		ui.Box().Style(s.Grow(1))
		ui.Button(a.words("Copy", "复制")).Disabled(busy).OnClick(func() {
			busy.Set(true)
			done := func(err error) {
				busy.Set(false)
				if err != nil {
					status.Set(a.words("Could not copy attachment", "无法复制附件"))
					return
				}
				status.Set(a.words("Copied", "已复制"))
			}
			if !imageFile {
				c.WriteClipboardThen(string(file.Data), done)
				return
			}
			post := c.Post
			a.workers.Go(func() {
				img, err := rich.DecodeImage(file.Data)
				var buf bytes.Buffer
				if err == nil {
					err = png.Encode(&buf, img)
				}
				if err == nil {
					err = mygo.Clipboard.WriteImage(buf.Bytes())
				}
				post(func() { done(err) })
			})
		})
		ui.Button(a.words("Save as…", "另存为…")).OnClick(func() {
			name := filepath.Base(file.Name)
			if imageFile {
				ext := strings.TrimPrefix(file.MIME, "image/")
				if ext == "jpeg" {
					ext = "jpg"
				}
				name = strings.TrimSuffix(name, filepath.Ext(name)) + "." + ext
			}
			if !imageFile && !strings.HasSuffix(strings.ToLower(name), ".txt") {
				name += ".txt"
			}
			a.saveFile(a.window(compact), a.words("Save attachment", "保存附件"), name, strings.TrimPrefix(filepath.Ext(name), "."), status, func(ctx context.Context, path string) error {
				return saveBytes(ctx, path, file.Data)
			})
		})
	})
}

func saveBytes(ctx context.Context, path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".chatquay-file-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err := errors.Join(err, tmp.Close(), ctx.Err()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
