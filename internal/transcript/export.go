package transcript

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"os"
	"path/filepath"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

type entry struct {
	// Role identifies the speaker in the conversation.
	Role workspace.Role `json:"role"`
	// Text is the visible message body, without reasoning or tool data.
	Text string `json:"text"`
	// Files lists attachment names in their original order.
	Files []string `json:"files,omitempty"`
}

func Export(ctx context.Context, store *storage.Store, branch int64, title, format, path string) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".chatquay-export-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	w := bufio.NewWriter(file)
	err = write(ctx, store, branch, title, format, w)
	if err := errors.Join(err, w.Flush(), file.Close(), ctx.Err()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func write(ctx context.Context, store *storage.Store, branch int64, title, format string, w *bufio.Writer) error {
	var end string
	switch format {
	case "md":
		fmt.Fprintln(w, "#", title)
	case "txt":
		fmt.Fprintln(w, title)
	case "html":
		fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">
<title>%[1]s</title><style>body{color-scheme:light dark;background:Canvas;color:CanvasText;font:16px/1.6 system-ui;max-width:46rem;margin:3rem auto;padding:0 1rem;overflow-wrap:anywhere}h1{font-size:1.4rem}h2{font-size:1rem;border-top:1px solid #8886;padding-top:1rem}p{white-space:pre-wrap}</style>
<main><h1>%[1]s</h1>`, html.EscapeString(title))
		end = "</main>\n"
	case "json", "history":
		encoded, err := json.Marshal(title)
		if err != nil {
			return err
		}
		if format == "history" {
			fmt.Fprintf(w, `{"format":"chatquay-history","version":1,"title":%s,"threads":[`, encoded)
		} else {
			fmt.Fprintf(w, `{"format":"chatquay-transcript","version":1,"title":%s,"messages":[`, encoded)
		}
		end = "]}\n"
	default:
		return errors.New("unsupported transcript format")
	}
	separator := ""
	var previous int64
	err := store.ReadTranscript(ctx, branch, format == "history", func(path int64, role workspace.Role, text string, files []string) error {
		if format == "history" && path != previous {
			if previous != 0 {
				w.WriteString("]},")
			}
			fmt.Fprintf(w, `{"name":"#%d","active":%t,"messages":[`, path, path == branch)
			previous = path
			separator = ""
		}
		if role == "" {
			return nil
		}
		label := "User"
		if role == workspace.AssistantRole {
			label = "Assistant"
		}
		switch format {
		case "json", "history":
			w.WriteString(separator)
			separator = ","
			return json.NewEncoder(w).Encode(entry{role, text, files})
		case "html":
			fmt.Fprintf(w, "\n<h2>%s</h2><p>%s</p>", label, html.EscapeString(text))
			for _, name := range files {
				fmt.Fprintf(w, "<div>%s</div>", html.EscapeString(name))
			}
		default:
			if format == "md" {
				label = "## " + label
			}
			fmt.Fprintf(w, "\n%s\n\n%s\n", label, text)
			for _, name := range files {
				fmt.Fprintln(w, "-", name)
			}
		}
		// Buffered writes retain the first error until Flush.
		_, err := w.WriteString("")
		return err
	})
	if err != nil {
		return err
	}
	if format == "history" {
		w.WriteString("]}")
	}
	_, err = w.WriteString(end)
	return err
}
