package desktop

import (
	"encoding/json"
	"strconv"

	"github.com/egoist/mygo/ui"
)

type readingOptions struct {
	// Timestamps shows local send times in the transcript.
	Timestamps bool `json:"timestamps,omitempty"`
	// Tokens shows reported token totals below replies.
	Tokens bool `json:"tokens,omitempty"`
	// Size sets the chat text and composer size in device-independent pixels.
	Size int `json:"size"`
	// Plain shows the unformatted text of assistant messages.
	Plain bool `json:"plain"`
	// NoMath shows source instead of typeset formulas.
	NoMath bool `json:"no_math"`
	// NoDiagrams keeps Mermaid blocks in the source view.
	NoDiagrams bool `json:"no_diagrams"`
	// WrapCode enables soft wrapping inside code blocks.
	WrapCode bool `json:"wrap_code"`
	// PreserveBreaks retains soft Markdown line breaks.
	PreserveBreaks bool `json:"preserve_breaks"`
}

func (o readingOptions) fontSize() float32 {
	if o.Size == 0 {
		return 16
	}
	return float32(o.Size)
}

func (a *app) chatSize() float32 { return a.reading.Get().fontSize() }

func (a *app) readingPage() {
	save := func(opts readingOptions) {
		data, err := json.Marshal(opts)
		if err != nil {
			a.notice.Set(a.words("Could not save reading preferences", "无法保存阅读设置"))
			return
		}
		a.reading.Set(opts)
		a.savePreference("reading", string(data))
	}
	label := a.words("Message font size", "消息字号")
	settingsRow(label, func() {
		size := ui.NewSignal(strconv.Itoa(int(a.reading.Peek().fontSize())))
		ui.Select(size, []string{"13", "14", "15", "16", "17", "18", "20", "22", "24"}).Label(label)
		watchEdits(size, func(value string) {
			opts := a.reading.Peek()
			n, err := strconv.Atoi(value)
			if err != nil {
				return
			}
			opts.Size = n
			save(opts)
		})
	})
	toggle := func(label string, initial bool, change func(*readingOptions, bool)) {
		settingsRow(label, func() {
			value := ui.NewSignal(initial)
			ui.Switch(value, "").Label(label)
			watchEdits(value, func(on bool) {
				opts := a.reading.Peek()
				change(&opts, on)
				save(opts)
			})
		})
	}
	opts := a.reading.Peek()
	toggle(a.words("Show message times", "显示消息时间"), opts.Timestamps, func(o *readingOptions, on bool) { o.Timestamps = on })
	toggle(a.words("Show token totals", "显示令牌用量"), opts.Tokens, func(o *readingOptions, on bool) { o.Tokens = on })
	toggle(a.words("Render Markdown", "渲染 Markdown"), !opts.Plain, func(o *readingOptions, on bool) { o.Plain = !on })
	toggle(a.words("Render math", "渲染数学公式"), !opts.NoMath, func(o *readingOptions, on bool) { o.NoMath = !on })
	toggle(a.words("Render Mermaid", "渲染 Mermaid 图表"), !opts.NoDiagrams, func(o *readingOptions, on bool) { o.NoDiagrams = !on })
	toggle(a.words("Wrap code", "代码自动换行"), opts.WrapCode, func(o *readingOptions, on bool) { o.WrapCode = on })
	toggle(a.words("Preserve line breaks", "保留原始换行"), opts.PreserveBreaks, func(o *readingOptions, on bool) { o.PreserveBreaks = on })
}
