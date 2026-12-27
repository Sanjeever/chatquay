package desktop

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Sanjeever/chatquay/internal/rich"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
)

type artifact struct {
	// Language is the code fence language.
	Language string
	// Source holds an immutable copy at the time of opening.
	Source string
	// Line identifies this code block within the reply.
	Line int
}

func (a *app) codeActions(b *markdown.CodeBlockView, folded *ui.Signal[bool]) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(3, 6, 3, 12), s.Gap(4)).Children(func() {
		if folded != nil {
			label := func() string {
				if folded.Get() {
					return a.words("Expand code", "展开代码")
				}
				return a.words("Collapse code", "折叠代码")
			}
			ui.ButtonBase().Label(label).Tooltip(label).Style(quiet, s.Width(26), s.Height(26), s.MinHeight(26)).OnClick(func() { folded.Set(!folded.Peek()) }).Children(func() {
				ui.Icon(chevronIcon).Style(s.Width(15), s.Height(15), s.When(folded, s.Rotate(-90)))
			})
		}
		ui.Text(b.Language).Style(s.Font("Geist Mono"), s.FontSize(12), s.TextColor(muted), s.Grow(1), s.SingleLine(true))
		ui.Button(a.words("Open artifact", "打开产物")).Style(quiet, s.FontSize(12)).Disabled(b.Open).OnClick(func() {
			a.artifact.Set(&artifact{Language: b.Language, Source: b.Code(), Line: b.SourceLine()})
		})
		b.CopyButton()
	})
}

func (a *app) codeBlock(b *markdown.CodeBlockView) {
	folded := ui.NewSignal(false)
	ui.Column().Style(s.Width(s.Fill), s.Background(surface), s.BorderWidth(1), s.BorderColor(line), s.Radius(6), s.Overflow(s.Clip)).Children(func() {
		a.codeActions(b, folded)
		b.Body().Hidden(folded)
	})
}

func (a *app) artifactDialog(item *artifact, panel ui.Element) {
	c := ui.Current()
	compact := c != a.mainContext
	language := strings.ToLower(item.Language)
	ext := map[string]string{"go": "go", "python": "py", "json": "json", "javascript": "js", "typescript": "ts", "rust": "rs", "java": "java", "yaml": "yaml", "sql": "sql", "markdown": "md", "md": "md", "html": "html", "css": "css", "mermaid": "mmd", "csv": "csv"}[language]
	if ext == "" {
		ext = "txt"
	}
	name := fmt.Sprintf("artifact-%d.%s", item.Line, ext)
	panel.Label(name).Style(s.Width(840), s.MaxWidth(s.Percent(94)), s.Height(s.Percent(86)), s.Gap(10))
	source := ui.NewSignal(true)
	status := ui.NewSignal("")
	page := ui.NewSignal(0)
	pages := max(1, (len(item.Source)+previewBytes-1)/previewBytes)
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
		ui.Text(name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.FontWeight(s.Semibold))
		if len(item.Source) <= 128<<10 && (ext == "html" || ext == "md" || ext == "mmd") {
			ui.Button(func() string {
				if !source.Get() {
					return a.words("Source", "源代码")
				}
				if ext == "html" {
					return a.words("Text preview", "正文预览")
				}
				return a.words("Preview", "预览")
			}).OnClick(func() { source.Set(!source.Peek()) })
		}
		iconButton(a.words("Close artifact", "关闭产物"), closeIcon).OnClick(func() { a.artifact.Set(nil) })
	})
	ui.Dynamic(func() {
		raw := source.Get()
		n := page.Get()
		ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Background(surface), s.Padding(12), s.Radius(6)).Children(func() {
			if raw {
				start := func(i int) int {
					p := min(len(item.Source), i*previewBytes)
					for p < len(item.Source) && !utf8.RuneStart(item.Source[p]) {
						p++
					}
					return p
				}
				ui.Column().Selectable().Style(s.Width(s.Fill)).Children(func() {
					ui.Text(item.Source[start(n):start(n+1)]).Style(s.Font("Geist Mono"), s.FontSize(14), s.LineHeight(1.55), s.Width(s.Fill))
				})
				return
			}
			switch ext {
			case "md":
				markdown.View(item.Source, &markdown.Options{OnLink: func(string) bool { return true }, WrapCode: true})
			case "html":
				text := ui.NewSignal(a.words("Reading…", "正在读取…"))
				runJob(a, status, func(context.Context) (string, error) { return rich.HTMLText(item.Source) }, func(body string, err error) {
					if err != nil || body == "" {
						body = a.words("No readable text", "没有可读正文")
					}
					text.Set(body)
				})
				ui.Column().Selectable().Style(s.Width(s.Fill)).Children(func() { ui.Text(text).Style(s.Width(s.Fill), s.LineHeight(1.6)) })
			case "mmd":
				ui.Dynamic(func() {
					dark := c.Theme().Dark
					renderSVG(c, func() (*ui.SVG, error) { return rich.Diagram(item.Source, dark) }, func() { ui.Text(item.Source).Style(s.Width(s.Fill)) }, false)
				})
			}
		})
	})
	ui.Show(func() bool { return status.Get() != "" }, func() { ui.Text(status).Style(s.TextColor(muted)) })
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
		ui.Show(func() bool { return source.Get() && pages > 1 }, func() {
			iconButton(a.words("Previous page", "上一页"), backIcon).Disabled(func() bool { return page.Get() == 0 }).OnClick(func() { page.Set(page.Peek() - 1) })
			ui.Text(func() string { return fmt.Sprintf("%d / %d", page.Get()+1, pages) })
			iconButton(a.words("Next page", "下一页"), nextIcon).Disabled(func() bool { return page.Get()+1 >= pages }).OnClick(func() { page.Set(page.Peek() + 1) })
		})
		ui.Box().Style(s.Grow(1))
		ui.Button(a.words("Copy source", "复制源码")).OnClick(func() {
			c.WriteClipboardThen(item.Source, func(err error) {
				if err != nil {
					status.Set(a.words("Copy failed", "复制失败"))
					return
				}
				status.Set(a.words("Copied", "已复制"))
			})
		})
		ui.Button(a.words("Save as…", "另存为…")).OnClick(func() {
			a.saveFile(a.window(compact), a.words("Save source", "保存源码"), name, ext, status, func(ctx context.Context, path string) error {
				return saveBytes(ctx, path, []byte(item.Source))
			})
		})
	})
}
