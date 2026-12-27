package storage

import (
	"path/filepath"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestQueueRecoveryAndBranchIsolation(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "q.sqlite")
	s, err := Open(ctx, path, true)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { s.Close() }()
	chat, err := s.CreateChat(ctx, workspace.Chat{})
	if err != nil {
		t.Fatal(err)
	}
	d := workspace.Draft{Text: "queued", Attachments: []workspace.Attachment{{Name: "a.txt", MIME: "text/plain", Data: []byte("data")}}}
	if err := s.SaveDraft(ctx, chat.ID, d); err != nil {
		t.Fatal(err)
	}
	first, err := s.Enqueue(ctx, chat, d)
	if err != nil {
		t.Fatal(err)
	}
	if restored, err := s.Draft(ctx, chat.ID); err != nil || len(restored.Attachments) > 0 || restored.Text != "" {
		t.Fatal(restored, err)
	}
	second, err := s.Enqueue(ctx, chat, workspace.Draft{Text: "later"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.EditPending(ctx, chat.ID, first.ID, "edited"); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDraftText(ctx, chat.ID, "unsent"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(ctx, path, false)
	if err != nil {
		t.Fatal(err)
	}
	items, err := s.Pending(ctx, chat.ID)
	if err != nil || len(items) != 2 || items[0].Text != "edited" || len(items[0].Files) != 1 || items[0].Files[0] != "a.txt" {
		t.Fatal(items, err)
	}
	var prompt, reply workspace.Message
	if _, err := s.BeginPending(ctx, chat, second.ID, &prompt, &reply); err == nil {
		t.Fatal("skipped head")
	}
	cutoff := int64(0)
	other := chat
	other.BranchID, err = s.BeginTurn(ctx, chat, &cutoff, &workspace.Message{Text: "new path"}, &reply)
	if err != nil {
		t.Fatal(err)
	}
	reply.Status = workspace.Complete
	if err := s.SaveReply(ctx, reply); err != nil {
		t.Fatal(err)
	}
	if _, err := s.BeginPending(ctx, other, first.ID, &prompt, &reply); err == nil {
		t.Fatal("sent to another path")
	}
	if err := s.SelectBranch(ctx, chat.ID, chat.BranchID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.BeginPending(ctx, chat, first.ID, &prompt, &reply); err != nil {
		t.Fatal(err)
	}
	if prompt.Text != "edited" || len(prompt.Attachments) != 1 || string(prompt.Attachments[0].Data) != "data" {
		t.Fatal(prompt)
	}
	reply.Status = workspace.Stopped
	if err := s.SaveReply(ctx, reply); err != nil {
		t.Fatal(err)
	}
	if _, err := s.BeginPending(ctx, chat, first.ID, &prompt, &reply); err == nil {
		t.Fatal("sent twice")
	}
	if restored, err := s.Draft(ctx, chat.ID); err != nil || restored.Text != "unsent" {
		t.Fatal(restored, err)
	}
	if err := s.RemovePending(ctx, chat.ID, second.ID); err != nil {
		t.Fatal(err)
	}
	if items, err := s.Pending(ctx, chat.ID); err != nil || len(items) != 0 {
		t.Fatal(items, err)
	}
	if _, err := s.Enqueue(ctx, chat, d); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteChat(ctx, chat.ID); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := s.db.QueryRow("SELECT (SELECT count(*) FROM queue_files)+(SELECT count(*) FROM pending_messages)").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}
