package rich

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime/debug"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/razvandimescu/gopdf/pdf"
)

const PDFWorkerFlag = "--extract-pdf-text"

var ErrPDF = errors.New("cannot extract PDF text")
var pdfSlot = make(chan struct{}, 1)

// The parser runs in a short-lived copy of the executable. Document data
// travels over pipes and never appears in arguments or temporary files.
func readPDF(parent context.Context, raw []byte) ([]byte, error) {
	select {
	case pdfSlot <- struct{}{}:
		defer func() { <-pdfSlot }()
	case <-parent.Done():
		return nil, parent.Err()
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, PDFWorkerFlag)
	cmd.Stdin = bytes.NewReader(raw)
	var text bytes.Buffer
	cmd.Stdout = &text
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, ErrPDF
	}
	if text.Len() == 0 || text.Len() > MaxAttachment || !utf8.Valid(text.Bytes()) {
		return nil, ErrPDF
	}
	return text.Bytes(), nil
}

// ExtractPDF is the worker entry point. A failed page rejects the document
// instead of returning a transcript that looks complete.
func ExtractPDF(input io.Reader, output io.Writer) error {
	debug.SetMemoryLimit(256 << 20)
	raw, err := io.ReadAll(io.LimitReader(input, MaxAttachment+1))
	if err != nil || len(raw) > MaxAttachment {
		return ErrPDF
	}
	doc, err := pdf.OpenBytes(raw)
	if err != nil || doc.NumPages() > 1000 {
		return ErrPDF
	}
	total := 0
	for i := 0; i < doc.NumPages(); i++ {
		text, err := doc.Page(i).Text()
		if err != nil {
			return ErrPDF
		}
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		if total+len(text)+32 > MaxAttachment {
			return ErrPDF
		}
		n, err := fmt.Fprintf(output, "[p. %d]\n%s\n\n", i+1, text)
		if err != nil {
			return err
		}
		total += n
	}
	if total == 0 {
		return ErrPDF
	}
	return nil
}
