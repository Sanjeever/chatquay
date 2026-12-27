package rich

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func officeFixture(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var raw bytes.Buffer
	w := zip.NewWriter(&raw)
	for name, body := range files {
		part, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(part, body); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return raw.Bytes()
}

func TestOfficeAttachments(t *testing.T) {
	for _, tc := range []struct {
		file  string
		parts map[string]string
		want  string
	}{
		{"test.Docx", map[string]string{
			"word/document.xml": `<w:document xmlns:w="w"><w:p><w:r><w:t>计划 &amp; </w:t><w:t>事项</w:t></w:r></w:p><w:del><w:t>hidden</w:t></w:del><w:p><w:t>Next</w:t></w:p></w:document>`,
			"word/comments.xml": "private",
		}, "计划 & 事项\nNext"},
		{"test.pptx", map[string]string{
			"ppt/slides/slide10.xml": `<p><t>end</t></p>`,
			"ppt/slides/slide2.xml":  `<p><t>start</t></p>`,
		}, "[slide2]\nstart\n\n[slide10]\nend"},
		{"test.xlsx", map[string]string{
			"xl/sharedStrings.xml":     `<sst><si><r><t>A</t></r><r><t>B</t></r></si></sst>`,
			"xl/worksheets/sheet1.xml": `<worksheet><row><c r="A1" t="s"><v>0</v></c><c r="B1"><f>20+22</f><v>42</v></c><c r="D1" t="inlineStr"><is><t>总计</t></is></c><c r="E1" t="s"><v>0</v></c></row><row hidden="1"><c r="A2"><v>hidden</v></c></row></worksheet>`,
		}, "[sheet1]\nA1=AB\tB1=42\tD1=总计\tE1=AB"},
	} {
		t.Run(tc.file, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), tc.file)
			if err := os.WriteFile(file, officeFixture(t, tc.parts), 0600); err != nil {
				t.Fatal(err)
			}
			attachment, err := ReadAttachment(t.Context(), file)
			if err != nil || attachment.MIME != "text/plain" || string(attachment.Data) != tc.want {
				t.Fatalf("got %q: %v", attachment.Data, err)
			}
		})
	}
}

func TestOfficeFailures(t *testing.T) {
	for _, body := range []string{"<row>", `<c t="s"><v>200</v></c>`, `<row><c><f>external()</f></c></row>`} {
		raw := officeFixture(t, map[string]string{"xl/worksheets/sheet1.xml": body})
		if _, err := officeText(t.Context(), raw, ".xlsx"); !errors.Is(err, ErrOffice) {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	raw := officeFixture(t, map[string]string{"word/document.xml": strings.Repeat("<t>text</t>", 30)})
	if _, err := officeText(ctx, raw, ".docx"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
