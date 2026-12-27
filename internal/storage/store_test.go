package storage

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestWorkspaceHistoryAndSnapshot(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	path := filepath.Join(dir, "聊天 #1.sqlite")
	s, err := Open(ctx, path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close() }()
	if duplicate, err := Open(ctx, path, false); err == nil {
		duplicate.Close()
		t.Fatal("opened the same workspace twice")
	}

	chat, err := s.CreateChat(ctx, workspace.Chat{Title: "Quartz"})
	if err != nil {
		t.Fatal(err)
	}
	attachment := workspace.Attachment{Name: "notes.txt", MIME: "text/plain", Data: []byte("context")}
	draft := workspace.Draft{Text: "请介绍灯塔", Attachments: []workspace.Attachment{attachment}}
	if err := s.SaveDraft(ctx, chat.ID, draft); err != nil {
		t.Fatal(err)
	}
	prompt := workspace.Message{Text: draft.Text, Attachments: draft.Attachments}
	reply := workspace.Message{Model: "model-one"}
	if _, err := s.BeginTurn(ctx, chat, nil, &prompt, &reply); err != nil {
		t.Fatal(err)
	}
	if d, err := s.Draft(ctx, chat.ID); err != nil || d.Text != "" || len(d.Attachments) != 0 {
		t.Fatalf("draft after sending: %+v, %v", d, err)
	}
	if _, err := s.BeginTurn(ctx, chat, nil, &prompt, &workspace.Message{}); err == nil {
		t.Fatal("accepted concurrent turn")
	}
	reply.Status, reply.Text = workspace.Stopped, "介绍灯塔的部分回答"
	page, err := s.Page(ctx, chat.BranchID, 0, 2)
	if err != nil || len(page) != 2 || !page[0].HasAttachments || page[1].HasAttachments || len(page[0].Attachments) != 0 {
		t.Fatalf("unexpected attachment metadata: %+v %v", page, err)
	}
	history, err := s.HistoryPage(ctx, chat.BranchID, 0, 2)
	if err != nil || len(history) != 2 || !history[0].HasAttachments || history[1].HasAttachments || len(history[0].Attachments) != 0 {
		t.Fatalf("unexpected history metadata: %+v %v", history, err)
	}
	if err := s.SaveReply(ctx, reply); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{"Quartz", "灯", "灯塔", "介绍灯塔"} {
		hits, err := s.Search(ctx, query)
		if err != nil || len(hits) == 0 || hits[0].ChatID != chat.ID {
			t.Fatalf("search %q: %+v, %v", query, hits, err)
		}
	}
	retry := workspace.Message{Model: "model-two"}
	branch, err := s.BeginTurn(ctx, chat, &prompt.Position, nil, &retry)
	if err != nil || branch == chat.BranchID {
		t.Fatalf("retry branch %d: %v", branch, err)
	}
	if err := s.SaveDraftText(ctx, chat.ID, "草稿"); err != nil {
		t.Fatal(err)
	}
	backup := filepath.Join(dir, "backup.sqlite")
	if err := s.Backup(ctx, backup); err != nil {
		t.Fatal(err)
	}
	if err := s.Backup(ctx, backup); err == nil {
		t.Fatal("backup replaced an existing file")
	}
	restored := filepath.Join(dir, "restored.sqlite")
	if err := Restore(ctx, backup, restored); err != nil {
		t.Fatal(err)
	}
	copy, err := Open(ctx, restored, false)
	if err != nil {
		t.Fatal(err)
	}
	defer copy.Close()
	page, err = copy.Page(ctx, branch, 0, PageSize)
	if err != nil || len(page) != 2 || page[0].ID != prompt.ID || page[1].Status != workspace.Interrupted {
		t.Fatalf("restored page: %+v, %v", page, err)
	}
	if d, err := copy.Draft(ctx, chat.ID); err != nil || d.Text != "草稿" {
		t.Fatalf("restored draft: %+v, %v", d, err)
	}
	media, err := copy.Attachments(ctx, prompt.ID)
	if err != nil || len(media) != 1 || !bytes.Equal(media[0].Data, attachment.Data) {
		t.Fatalf("restored attachment: %+v, %v", media, err)
	}
	if versions, err := copy.Versions(ctx, chat.ID, 2, prompt.ID); err != nil || len(versions) != 2 {
		t.Fatalf("versions: %v, %v", versions, err)
	}
}

func BenchmarkHistoryPage(b *testing.B) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(b.TempDir(), "history.sqlite"), true)
	if err != nil {
		b.Fatal(err)
	}
	defer s.Close()
	chat, err := s.CreateChat(ctx, workspace.Chat{Title: "Long conversation"})
	if err != nil {
		b.Fatal(err)
	}
	if err := s.write(ctx, func(tx *sql.Tx) error {
		for seq := int64(1); seq <= 16_000; seq++ {
			message := workspace.Message{Position: seq, Role: workspace.AssistantRole, Status: workspace.Complete,
				Text: "A completed Markdown **reply** in a long conversation 灯塔."}
			if err := insertMessage(ctx, tx, chat.BranchID, &message); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		messages, err := s.Page(ctx, chat.BranchID, 8000, PageSize)
		if err != nil || len(messages) != PageSize || messages[len(messages)-1].Position != 7999 {
			b.Fatalf("invalid history page: %v", err)
		}
	}
}

func TestRejectForeignWorkspace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "foreign.sqlite")
	if err := os.WriteFile(path, []byte("foreign application data"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Validate(context.Background(), path); err == nil {
		t.Fatal("accepted a corrupt workspace")
	}
}

func TestPreserveUnsupportedWorkspace(t *testing.T) {
	for _, version := range []int{0, schemaVersion + 1} {
		path := filepath.Join(t.TempDir(), "unsupported.sqlite")
		db, err := connect(path, "rwc")
		if err != nil {
			t.Fatal(err)
		}
		if version == 0 {
			_, err = db.Exec("VACUUM")
		} else {
			_, err = db.Exec(fmt.Sprintf("PRAGMA application_id=%d; PRAGMA user_version=%d", applicationID, version))
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Close(); err != nil {
			t.Fatal(err)
		}
		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if s, err := Open(t.Context(), path, true); !errors.Is(err, ErrWorkspaceFormat) {
			if s != nil {
				s.Close()
			}
			t.Fatal("unexpected workspace result", err)
		}
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatal("unsupported workspace changed", err)
		}
	}
}
