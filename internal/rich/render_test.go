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
	_, inline := PrepareInlineMarkdown(`Area $\pi r^2$ and \(\frac{a}{b}\) with ` + "`$ignored$`")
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

func TestPaddedTableFormulas(t *testing.T) {
	source := `| 半径 $r$ | 面积 $A$ |
| --- | --- |
| 1 | $ \pi \times 1^2 = \pi $ |
| 2 | $ \pi \times 2^2 = 4\pi $ |
| 3 | $ \pi \times 3^2 = 9\pi $ |
| 值 | $ 2x$ |
| 绝对值 | $ \|x\| $ |
| 价格 | $ 5 and $ 10 |
| 文本 | \$ x \$ |
| 代码 | ` + "`$ x $`" + ` |
| 空白 | $  $ |

普通文本 $ x $。

` + "```md\n| 半径 | 面积 |\n| --- | --- |\n| 1 | $ \\pi \\times 1^2 = \\pi $ |\n```\n"
	normalized, formulas := PrepareInlineMarkdown(source)
	areas := []string{`\pi \times 1^2 = \pi`, `\pi \times 2^2 = 4\pi`, `\pi \times 3^2 = 9\pi`}
	want := source
	for _, tex := range append(areas, `\|x\|`) {
		want = strings.Replace(want, "$ "+tex+" $", `\(`+tex+`\)`, 1)
	}
	want = strings.Replace(want, "$ 2x$", `\(2x\)`, 1)
	if normalized != want {
		t.Errorf("unexpected normalized Markdown:\n%s", normalized)
	}
	wantFormulas := append(areas, "r", "A", "2x", "|x|")
	for _, tex := range wantFormulas {
		if formulas[tex].SVG == nil {
			t.Errorf("formula %q did not render", tex)
		}
	}
	if len(formulas) != len(wantFormulas) {
		t.Errorf("parsed %d formulas, want %d", len(formulas), len(wantFormulas))
	}
}
