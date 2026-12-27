package transcript

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/Sanjeever/chatquay/internal/storage"
	"github.com/Sanjeever/chatquay/internal/workspace"
)

var (
	ErrFormat = errors.New("unsupported conversation JSON")
	ErrSize   = errors.New("conversation exceeds import limits")
)

const maxBytes = 32 << 20

type document struct {
	// Format distinguishes native exports from external session files.
	Format string `json:"format"`
	// Version specifies the native transcript layout.
	Version int `json:"version"`
	// Title is the native transcript title.
	Title string `json:"title"`
	// Topic holds the current conversation.
	Topic
	// Threads contains Chatbox history in addition to the current topic.
	Threads []Topic `json:"threads"`
}

type Topic struct {
	// Active marks the branch selected at export.
	Active bool `json:"active"`
	// Name identifies a Chatbox session or historical thread.
	Name string `json:"name"`
	// Messages excludes unselected forks.
	Messages json.RawMessage `json:"messages"`
}

type sourceMessage struct {
	// Role is validated before importing any text.
	Role workspace.Role `json:"role"`
	// Text is the native message body.
	Text *string `json:"text"`
	// Parts contains Chatbox content in display order.
	Parts []struct {
		// Type distinguishes visible text from media, reasoning and tool data.
		Type string `json:"type"`
		// Text holds a single text segment.
		Text *string `json:"text"`
	} `json:"contentParts"`
}

func Import(ctx context.Context, store *storage.Store, path string) ([]workspace.Chat, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxBytes {
		return nil, ErrSize
	}
	var doc document
	if !utf8.Valid(raw) || json.Unmarshal(raw, &doc) != nil {
		return nil, ErrFormat
	}
	native := doc.Format == "chatquay-transcript" || doc.Format == "chatquay-history"
	paths := append([]Topic{doc.Topic}, doc.Threads...)
	switch {
	case doc.Format == "chatquay-history" && doc.Version == 1 && len(doc.Threads) > 0:
		doc.Name = doc.Title
		paths = doc.Threads
		for i, path := range paths {
			if path.Active {
				paths[0], paths[i] = path, paths[0]
				break
			}
		}
	case doc.Format == "chatquay-transcript" && doc.Version == 1 && len(doc.Threads) == 0:
		doc.Name = doc.Title
	case doc.Format == "" && doc.Name != "":
	default:
		return nil, ErrFormat
	}
	if len(paths) > 256 {
		return nil, ErrSize
	}
	var topics []storage.Transcript
	remaining := 50000
	for i, source := range paths {
		title := doc.Name
		if i > 0 && source.Name != "" {
			title += " / " + source.Name
		}
		topic := storage.Transcript{Title: title}
		decoder := json.NewDecoder(bytes.NewReader(source.Messages))
		if token, err := decoder.Token(); err != nil || token != json.Delim('[') {
			return nil, ErrFormat
		}
		for decoder.More() {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			remaining--
			if remaining < 0 {
				return nil, ErrSize
			}
			var msg sourceMessage
			if decoder.Decode(&msg) != nil {
				return nil, ErrFormat
			}
			if !native && (msg.Role == "system" || msg.Role == "tool") {
				continue
			}
			if msg.Role != workspace.User && msg.Role != workspace.AssistantRole {
				return nil, ErrFormat
			}
			var text strings.Builder
			if native {
				if msg.Text == nil {
					return nil, ErrFormat
				}
				text.WriteString(*msg.Text)
			} else {
				if msg.Parts == nil {
					return nil, ErrFormat
				}
				for _, part := range msg.Parts {
					if part.Type == "text" {
						if part.Text == nil {
							return nil, ErrFormat
						}
						text.WriteString(*part.Text)
					}
				}
			}
			if text.Len() > 0 {
				topic.Messages = append(topic.Messages, workspace.Message{Role: msg.Role, Text: text.String()})
			}
		}
		if len(topic.Messages) > 0 {
			topics = append(topics, topic)
		}
	}
	if len(topics) == 0 {
		return nil, ErrFormat
	}
	return store.ImportTranscripts(ctx, topics)
}
