package desktop

import (
	"net/url"
	"strings"

	"github.com/Sanjeever/chatquay/internal/rich"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
)

func (a *app) richMarkdown(c *ui.Context, text func() string, done func() bool, options readingOptions) {
	type inlineMarkdown struct {
		original, source string
		formulas         map[string]rich.Formula
	}
	prepared := ui.NewSignal[*inlineMarkdown](nil)
	query := func() string {
		if done() && !options.NoMath {
			value := text()
			if strings.ContainsAny(value, "\\$") {
				return value
			}
		}
		return ""
	}
	mounted := true
	ui.OnCleanup(func() { mounted = false })
	var pending string
	renderInline := func(value string) {
		if value == "" || pending == value {
			return
		}
		pending = value
		go func() {
			source, cache := rich.PrepareInlineMarkdown(value)
			c.Post(func() {
				if mounted && query() == value && len(cache) > 0 {
					prepared.Set(&inlineMarkdown{original: value, source: source, formulas: cache})
				}
			})
		}()
	}
	ui.Watch(query, func(value, _ string) { renderInline(value) })

	render := func(source func() string, cache map[string]rich.Formula) {
		opts := &markdown.Options{
			Theme: &markdown.Theme{
				Font: "Geist", FontSize: options.fontSize(), LineHeight: 1.65, CodeFont: "Geist Mono", CodeSize: 0.8125,
				Text: ink, Muted: muted, Link: focus, Rule: line, QuoteBar: line,
				Headings:            [6]markdown.HeadingStyle{{Size: 1.38, Weight: s.Semibold}, {Size: 1.2, Weight: s.Semibold}},
				CodeBlockBackground: surface, CodeBlockBorder: line,
				TableHeader: canvas, TableBorder: line, TableCellPadding: [2]float32{0.75, 0.5},
			},
			Extensions: parser.Default | parser.ExtDollarMath,
			Menu: func(menu *ui.Menu, selection string) {
				if selection != "" && a.active.Peek() != nil {
					a.textMenu(menu, a.active.Peek(), selection)
				}
			},
			OnLink: func(raw string) bool {
				dest, err := url.Parse(raw)
				if err == nil && dest.Hostname() != "" && (dest.Scheme == "https" || dest.Scheme == "http") && ui.SafeToOpen(raw) {
					c.OpenURL(raw)
				}
				// Consume rejected links too, so MyGo cannot open them by default.
				return true
			},
			Reveal: &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1},
			Math: func(tex string) {
				renderSVG(c, func() (*ui.SVG, error) {
					f, err := rich.Typeset(tex, true)
					return f.SVG, err
				}, func() {
					ui.Text(tex).Style(s.Font("Geist Mono"), s.TextColor(muted))
				}, true)
			},
			CodeBlock: a.codeBlock,
			Code: map[string]func(*markdown.CodeBlockView){
				"mermaid": func(block *markdown.CodeBlockView) {
					ui.Show(block.Open, func() { a.codeBlock(block) }, func() {
						ui.Dynamic(func() {
							source, dark := block.Code(), c.Theme().Dark
							renderSVG(c, func() (*ui.SVG, error) { return rich.Diagram(source, dark) },
								func() { ui.Text(source).Style(s.Font("Geist Mono"), s.TextColor(muted)) }, false)
							a.codeActions(block, nil)
						})
					})
				},
			},
			InlineMath: func(tex string, size float32) (markdown.InlineObject, bool) {
				f := cache[tex]
				if f.SVG == nil {
					return markdown.InlineObject{}, false
				}
				scale := size / rich.FormulaSize
				return markdown.InlineObject{Width: f.Width * scale, Height: f.Ascent * scale, Depth: f.Depth * scale,
					Draw: func(p *ui.Painter, r ui.Rect) { p.Icon(f.SVG, r, ink) }}, true
			},
		}
		opts.WrapCode = options.WrapCode
		opts.PreserveLineBreaks = options.PreserveBreaks
		if options.NoDiagrams {
			opts.Code = nil
		}
		if options.NoMath {
			opts.Extensions = parser.Default
			opts.Math = nil
			opts.InlineMath = nil
		}
		markdown.Stream(source, done, opts)
	}
	ui.Dynamic(func() {
		result := prepared.Get()
		if result == nil {
			render(text, nil)
			return
		}
		render(func() string {
			value := text()
			if value == result.original && done() {
				return result.source
			}
			return value
		}, result.formulas)
	})
}

func renderSVG(c *ui.Context, render func() (*ui.SVG, error), fallback func(), formula bool) {
	loaded := ui.NewSignal[*ui.SVG](nil)
	live := true
	ui.OnCleanup(func() { live = false })
	go func() {
		img, err := render()
		if err == nil {
			c.Post(func() {
				if live {
					loaded.Set(img)
				}
			})
		}
	}()
	ui.Show(func() bool { return loaded.Get() != nil }, func() {
		source := loaded.Peek()
		if formula {
			w, h := source.Size()
			ui.Box().Draw(func(p *ui.Painter, box ui.Rect) {
				p.Icon(source, box, ink)
			}).Style(s.Width(w), s.Height(h), s.MaxWidth(s.Fill))
		} else {
			ui.Image(func() ui.ImageSource { return source }).Style(s.MaxWidth(s.Fill), s.MaxHeight(430))
		}
	}, fallback)
}
