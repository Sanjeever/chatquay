package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

const queueSchema = `
-- Unsent prompts retained until a turn starts or the user removes them.
CREATE TABLE pending_messages (
    -- Durable FIFO sequence and unique identity for delayed UI actions.
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    -- Conversation owning the prompt.
    chat_id TEXT NOT NULL,
    -- Path selected when the user queued the message.
    branch_id INTEGER NOT NULL,
    -- Editable prompt body.
    text TEXT NOT NULL
);
-- Read one conversation in enqueue order.
CREATE INDEX pending_by_chat ON pending_messages(chat_id,id);
-- File payloads are read at delivery, independently of queue previews.
CREATE TABLE queue_files (
    -- Original attachment order.
    id INTEGER PRIMARY KEY,
    -- Prompt that owns this copy.
    pending_id INTEGER NOT NULL,
    -- User-facing filename.
    name TEXT NOT NULL,
    -- Content type validated at attachment time.
    mime TEXT NOT NULL,
    -- Local attachment bytes.
    data BLOB NOT NULL
);
-- Locate files in the order they were attached.
CREATE INDEX files_by_pending ON queue_files(pending_id,id);`

const MaxPending = 16
const MaxPendingText = 128 << 10

func (s *Store) Pending(ctx context.Context, chatID string) ([]workspace.Pending, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,branch_id,text,
		(SELECT json_group_array(name ORDER BY id) FROM queue_files WHERE pending_id=p.id)
		FROM pending_messages p WHERE chat_id=? ORDER BY id LIMIT ?`, chatID, MaxPending)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []workspace.Pending
	for rows.Next() {
		var item workspace.Pending
		var files []byte
		if err := rows.Scan(&item.ID, &item.BranchID, &item.Text, &files); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(files, &item.Files); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) Enqueue(ctx context.Context, chat workspace.Chat, draft workspace.Draft) (workspace.Pending, error) {
	item := workspace.Pending{BranchID: chat.BranchID, Text: strings.TrimSpace(draft.Text)}
	if len(item.Text) > MaxPendingText || (item.Text == "" && len(draft.Attachments) == 0) {
		return item, errors.New("invalid queued message")
	}
	err := s.write(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `INSERT INTO pending_messages(chat_id,branch_id,text)
			SELECT id,branch_id,? FROM chats WHERE id=? AND branch_id=?
			AND (SELECT count(*) FROM pending_messages WHERE chat_id=?)<? RETURNING id`,
			item.Text, chat.ID, chat.BranchID, chat.ID, MaxPending).Scan(&item.ID); err != nil {
			return err
		}
		for _, file := range draft.Attachments {
			if _, err := tx.ExecContext(ctx, `INSERT INTO queue_files(pending_id,name,mime,data) VALUES(?,?,?,?)`, item.ID, file.Name, file.MIME, file.Data); err != nil {
				return err
			}
			item.Files = append(item.Files, file.Name)
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM drafts WHERE chat_id=?", chat.ID)
		return err
	})
	return item, err
}

func (s *Store) EditPending(ctx context.Context, chatID string, id int64, text string) error {
	text = strings.TrimSpace(text)
	if len(text) > MaxPendingText {
		return errors.New("queued message too long")
	}
	return s.db.QueryRowContext(ctx, `UPDATE pending_messages SET text=? WHERE chat_id=? AND id=?
		AND (?<>'' OR EXISTS(SELECT 1 FROM queue_files WHERE pending_id=?)) RETURNING id`, text, chatID, id, text, id).Scan(&id)
}

func deletePending(ctx context.Context, tx *sql.Tx, chatID string, id int64) error {
	if err := tx.QueryRowContext(ctx, "DELETE FROM pending_messages WHERE chat_id=? AND id=? RETURNING id", chatID, id).Scan(&id); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "DELETE FROM queue_files WHERE pending_id=?", id)
	return err
}

func (s *Store) RemovePending(ctx context.Context, chatID string, id int64) error {
	return s.write(ctx, func(tx *sql.Tx) error { return deletePending(ctx, tx, chatID, id) })
}

func takePending(ctx context.Context, tx *sql.Tx, chat workspace.Chat, id int64, prompt *workspace.Message) error {
	if err := tx.QueryRowContext(ctx, `SELECT text FROM pending_messages WHERE chat_id=? AND id=? AND branch_id=?
		AND id=(SELECT min(id) FROM pending_messages WHERE chat_id=?)`, chat.ID, id, chat.BranchID, chat.ID).Scan(&prompt.Text); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, "SELECT name,mime,data FROM queue_files WHERE pending_id=? ORDER BY id", id)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var file workspace.Attachment
		if err := rows.Scan(&file.Name, &file.MIME, &file.Data); err != nil {
			return err
		}
		prompt.Attachments = append(prompt.Attachments, file)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return deletePending(ctx, tx, chat.ID, id)
}
