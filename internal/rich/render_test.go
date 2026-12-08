package rich

import (
	"embed"
	"strings"
	"testing"
)

//go:embed testdata/mermaid-gallery.md
var gallery embed.FS

func TestMermaidGallery(t *testing.T) {
	source, err := gallery.ReadFile("testdata/mermaid-gallery.md")
	if err != nil {
		t.Fatal(err)
	}
	examples := strings.Split(string(source), "```mermaid\n")[1:]
	if len(examples) != 12 {
		t.Fatalf("gallery has %d diagrams", len(examples))
	}
	for _, example := range examples {
		code := strings.TrimSpace(strings.SplitN(example, "```", 2)[0])
		t.Run(strings.Fields(code)[0], func(t *testing.T) {
			for _, dark := range []bool{false, true} {
				if _, err := Diagram(code, dark); err != nil {
					t.Errorf("dark=%t: %v", dark, err)
				}
			}
		})
	}
}

func TestMathMetricsAndInlineExtraction(t *testing.T) {
	inline := InlineFormulas(`Area $\pi r^2$ and \(\frac{a}{b}\) with ` + "`$ignored$`")
	if len(inline) != 2 {
		t.Fatalf("inline formulas = %v", inline)
	}
	for source, f := range inline {
		if f.SVG == nil || f.Width <= 0 || f.Ascent <= 0 {
			t.Errorf("%q: invalid metrics %+v", source, f)
		}
	}
	for _, source := range []string{`\int_0^1 x^2\,dx`, `\begin{pmatrix} a & b \\ c & d \end{pmatrix}`, `\sqrt{\frac{1}{x^2}}`} {
		if _, err := Typeset(source, true); err != nil {
			t.Errorf("%q: %v", source, err)
		}
	}
}
