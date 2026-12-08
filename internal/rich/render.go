package rich

import (
	"errors"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	texmath "github.com/go-tex/math"
	mermaid "github.com/zkrebbekx/go-mermaid"
)

const (
	FormulaSize  = 16
	maxFormula   = 4096
	maxDiagram   = 32 << 10
	maxSVG       = 4 << 20
	maxDimension = 4096
)

type Formula struct {
	SVG                  *ui.SVG
	Width, Ascent, Depth float32
}

var newTypesetter = sync.OnceValues(func() (*texmath.Renderer, error) {
	return texmath.New(texmath.DefaultFont())
})

func Typeset(tex string, display bool) (Formula, error) {
	if len(tex) > maxFormula || strings.Count(tex, "{") > 256 {
		return Formula{}, errors.New("formula exceeded its source limits")
	}
	r, err := newTypesetter()
	if err != nil {
		return Formula{}, err
	}
	render := r.RenderSVGMetrics
	if display {
		render = r.RenderDisplaySVGMetrics
	}
	source, box, err := render(tex, FormulaSize)
	if err != nil {
		return Formula{}, err
	}
	svg, err := parseSVG([]byte(source))
	return Formula{SVG: svg, Width: float32(box.Width), Ascent: float32(box.Height), Depth: float32(box.Depth)}, err
}

func PrepareInlineMarkdown(text string) (string, map[string]Formula) {
	if len(text) > 1<<20 || !strings.ContainsAny(text, "\\$") {
		return text, nil
	}
	document := parser.New(parser.Default | parser.ExtDollarMath)
	document.Set(text)
	if normalized := normalizeTableMath(document); normalized != text {
		text = normalized
		document.Set(text)
	}
	formulas := make(map[string]Formula)
	for i := 1; i < document.Len(); i++ {
		for _, inline := range document.Inlines(i) {
			if inline.Kind != parser.Math || inline.Display {
				continue
			}
			if _, exists := formulas[inline.Text]; exists {
				continue
			}
			if len(formulas) >= 96 {
				return text, formulas
			}
			f, _ := Typeset(inline.Text, false)
			formulas[inline.Text] = f
		}
	}
	return text, formulas
}

// MyGo omits padded dollar math to keep currency readable. Accept the
// padded delimiters when they enclose the entire contents of a table cell.
func normalizeTableMath(document *parser.Document) string {
	source := document.Source()
	var normalized strings.Builder
	var written int
	for i := 1; i < document.Len(); i++ {
		cell := document.Block(i)
		if cell.Kind != parser.TableCell {
			continue
		}
		raw := source[cell.Start:cell.End]
		if len(raw) < 3 || raw[0] != '$' || raw[len(raw)-1] != '$' || strings.HasSuffix(raw, `\$`) {
			continue
		}
		body := raw[1 : len(raw)-1]
		tex := strings.TrimSpace(body)
		if tex == "" || tex == body || strings.Contains(tex, "$") || strings.Contains(tex, `\)`) {
			continue
		}
		normalized.WriteString(source[written:cell.Start])
		normalized.WriteString(`\(`)
		normalized.WriteString(tex)
		normalized.WriteString(`\)`)
		written = cell.End
	}
	if written == 0 {
		return source
	}
	normalized.WriteString(source[written:])
	return normalized.String()
}

func Diagram(source string, dark bool) (*ui.SVG, error) {
	if len(source) > maxDiagram || strings.Count(source, "\n") > 240 {
		return nil, errors.New("diagram exceeded its source limits")
	}
	appearance := mermaid.Default
	if dark {
		appearance = mermaid.Dark
	}
	raw, err := mermaid.Render(source, mermaid.WithTheme(appearance), mermaid.WithFont("Geist", 14))
	if err != nil {
		return nil, err
	}
	return parseSVG(raw)
}

func parseSVG(data []byte) (*ui.SVG, error) {
	if len(data) > maxSVG {
		return nil, errors.New("diagram exceeded its output size limit")
	}
	svg, err := ui.ParseSVG(data)
	if err != nil {
		return nil, err
	}
	w, h := svg.Size()
	if !(w > 0 && h > 0 && w <= maxDimension && h <= maxDimension) {
		return nil, errors.New("diagram exceeded its dimension limit")
	}
	return svg, nil
}
