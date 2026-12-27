package storage

import (
	"path/filepath"
	"testing"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func TestDeleteMessageRange(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "delete.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	chat, err := s.CreateChat(ctx, workspace.Chat{})
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{"First", "Second", "Third"} {
		prompt := workspace.Message{Text: text, Attachments: []workspace.Attachment{{Name: "file", MIME: "text/plain", Data: []byte(text)}}}
		var reply workspace.Message
		if _, err := s.BeginTurn(ctx, chat, nil, &prompt, &reply); err != nil {
			t.Fatal(err)
		}
		if err := s.DeleteMessages(ctx, chat, prompt, FromMessage); err == nil {
			t.Fatal("deleted during generation")
		}
		reply.Status, reply.Text = workspace.Complete, text+" answer"
		if err := s.SaveReply(ctx, reply); err != nil {
			t.Fatal(err)
		}
	}
	branch, err := s.ForkChat(ctx, chat, 4, "Saved")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SaveSummary(ctx, chat.BranchID, workspace.Summary{Text: "stale", Through: 4}); err != nil {
		t.Fatal(err)
	}
	page, err := s.Page(ctx, chat.BranchID, 0, 6)
	if err != nil || len(page) != 6 {
		t.Fatal(page, err)
	}
	if err := s.DeleteMessages(ctx, chat, page[2], OneMessage); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteMessages(ctx, chat, page[2], OneMessage); err == nil {
		t.Fatal("reused stale position")
	}
	if summary, err := s.Summary(ctx, chat.BranchID); err != nil || summary.Through != 0 || summary.Text != "" {
		t.Fatal(summary, err)
	}
	if kept, err := s.Message(ctx, branch.BranchID, 3); err != nil || kept.Text != "Second" || len(kept.Attachments) != 1 {
		t.Fatal(kept, err)
	}
	pivot, err := s.Message(ctx, chat.BranchID, 4)
	if err != nil || pivot.Text != "Third" {
		t.Fatal(pivot, err)
	}
	if err := s.DeleteMessages(ctx, chat, pivot, BeforeMessage); err != nil {
		t.Fatal(err)
	}
	pivot, err = s.Message(ctx, chat.BranchID, 1)
	if err != nil || pivot.Text != "Third" {
		t.Fatal(pivot, err)
	}
	if err := s.DeleteMessages(ctx, chat, pivot, FromMessage); err != nil {
		t.Fatal(err)
	}
	if hits, err := s.Search(ctx, "Third"); err != nil || len(hits) > 0 {
		t.Fatal(hits, err)
	}
	if files, err := s.Attachments(ctx, pivot.ID); err != nil || len(files) > 0 {
		t.Fatal(files, err)
	}
	if messages, err := s.Page(ctx, chat.BranchID, 0, 6); err != nil || len(messages) > 0 {
		t.Fatal(messages, err)
	}
}
