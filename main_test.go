package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Sanjeever/chatquay/internal/rich"
	"github.com/razvandimescu/gopdf/pdf"
)

func TestMain(m *testing.M) {
	if len(os.Args) == 2 && os.Args[1] == rich.PDFWorkerFlag {
		main()
		return
	}
	os.Exit(m.Run())
}

func TestPDFWorker(t *testing.T) {
	doc := pdf.NewCreator()
	for _, text := range []string{"First page", "Another page"} {
		page := doc.NewPage(400, 600)
		page.SetFont("Helvetica", 14)
		page.DrawText(25, 400, text)
	}
	raw, err := doc.Build()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "document.PDF")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	file, err := rich.ReadAttachment(t.Context(), path)
	if err != nil || file.MIME != "text/plain" || !strings.Contains(string(file.Data), "[p. 1]\nFirst page") || !strings.Contains(string(file.Data), "[p. 2]\nAnother page") {
		t.Fatal(string(file.Data), err)
	}
	if err := os.WriteFile(path, []byte("%PDF-1.7\nbroken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := rich.ReadAttachment(t.Context(), path); !errors.Is(err, rich.ErrPDF) {
		t.Fatal(err)
	}
}
