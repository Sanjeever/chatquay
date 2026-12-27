package storage

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

const chatColumns = "id,title,coalesce(project_id,''),branch_id,model,assistant,pinned,tools,updated,folder,archived"

type scanner interface{ Scan(...any) error }

func scanChat(row scanner) (workspace.Chat, error) {
	var c workspace.Chat
	var model, assistant []byte
	var updated int64
	if err := row.Scan(&c.ID, &c.Title, &c.ProjectID, &c.BranchID, &model, &assistant, &c.Pinned, &c.Tools, &updated, &c.Folder, &c.Archived); err != nil {
		return c, err
	}
	c.Updated = time.UnixMilli(updated)
	return c, errors.Join(json.Unmarshal(model, &c.Model), json.Unmarshal(assistant, &c.Assistant))
}

func (s *Store) Chat(ctx context.Context, id string) (workspace.Chat, error) {
	return scanChat(s.db.QueryRowContext(ctx, "SELECT "+chatColumns+" FROM chats WHERE id=?", id))
}

func (s *Store) Chats(ctx context.Context) ([]workspace.Chat, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+chatColumns+" FROM chats ORDER BY pinned DESC,updated DESC,id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var chats []workspace.Chat
	for rows.Next() {
		chat, err := scanChat(rows)
		if err != nil {
			return nil, err
		}
		chats = append(chats, chat)
	}
	return chats, rows.Err()
}

func (s *Store) CreateChat(ctx context.Context, c workspace.Chat) (workspace.Chat, error) {
	err := s.write(ctx, func(tx *sql.Tx) error {
		return insertChat(ctx, tx, &c)
	})
	return c, err
}

func insertChat(ctx context.Context, tx *sql.Tx, c *workspace.Chat) error {
	c.ID, c.Updated = rand.Text(), time.Now()
	model, err := encode(c.Model)
	if err != nil {
		return err
	}
	assistant, err := encode(c.Assistant)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO chats(id,title,project_id,model,assistant,pinned,tools,updated,folder,archived)
			VALUES(?,?,nullif(?,''),?,?,?,?,?,?,?)`, c.ID, c.Title, c.ProjectID, model, assistant, c.Pinned, c.Tools, c.Updated.UnixMilli(), c.Folder, c.Archived); err != nil {
		return err
	}
	if err := tx.QueryRowContext(ctx, "INSERT INTO branches(chat_id) VALUES (?) RETURNING id", c.ID).Scan(&c.BranchID); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE chats SET branch_id=? WHERE id=?", c.BranchID, c.ID)
	return err
}

type Transcript struct {
	// Title is the display name for this imported topic.
	Title string
	// Messages contains the selected path in chronological order.
	Messages []workspace.Message
}

func (s *Store) ImportTranscripts(ctx context.Context, topics []Transcript) ([]workspace.Chat, error) {
	chats := make([]workspace.Chat, len(topics))
	err := s.write(ctx, func(tx *sql.Tx) error {
		for i, topic := range topics {
			chat := &chats[i]
			chat.Title = topic.Title
			if err := insertChat(ctx, tx, chat); err != nil {
				return err
			}
			for j, source := range topic.Messages {
				if source.Role != workspace.User && source.Role != workspace.AssistantRole {
					return errors.New("invalid transcript role")
				}
				m := workspace.Message{Role: source.Role, Text: source.Text, Status: workspace.Complete, Position: int64(j + 1)}
				if err := insertMessage(ctx, tx, chat.BranchID, &m); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return chats, nil
}

func (s *Store) UpdateChat(ctx context.Context, c workspace.Chat) error {
	model, err := encode(c.Model)
	if err != nil {
		return err
	}
	assistant, err := encode(c.Assistant)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `UPDATE chats SET title=?,project_id=nullif(?,''),model=?,assistant=?,pinned=?,tools=?
		WHERE id=?`, c.Title, c.ProjectID, model, assistant, c.Pinned, c.Tools, c.ID)
	return err
}

func (s *Store) DeleteChat(ctx context.Context, id string) error {
	return s.write(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM queue_files WHERE pending_id IN (SELECT id FROM pending_messages WHERE chat_id=?)", id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM pending_messages WHERE chat_id=?", id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM chats WHERE id=?", id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM messages WHERE NOT EXISTS (SELECT 1 FROM branch_messages WHERE message_id=messages.id)")
		return err
	})
}

func (s *Store) SelectBranch(ctx context.Context, chatID string, branchID int64) error {
	result, err := s.db.ExecContext(ctx, "UPDATE chats SET branch_id=? WHERE id=? AND EXISTS (SELECT 1 FROM branches WHERE id=? AND chat_id=?)", branchID, chatID, branchID, chatID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err == nil && n == 0 {
		err = sql.ErrNoRows
	}
	return err
}

// StartTopic keeps the previous path available but carries no messages or summary into the new path.
func (s *Store) StartTopic(ctx context.Context, chat workspace.Chat) (int64, error) {
	var id int64
	err := s.write(ctx, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `INSERT INTO branches(chat_id)
			SELECT id FROM chats WHERE id=? AND branch_id=? AND EXISTS(
				SELECT 1 FROM branch_messages WHERE branch_id=?)
			AND NOT EXISTS (SELECT 1 FROM branch_messages bm JOIN messages m ON m.id=bm.message_id
				WHERE bm.branch_id=? AND m.status='generating') RETURNING id`,
			chat.ID, chat.BranchID, chat.BranchID, chat.BranchID).Scan(&id); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "UPDATE chats SET branch_id=? WHERE id=?", id, chat.ID)
		return err
	})
	return id, err
}

type Topic struct {
	// Branch identifies the selected history path.
	Branch int64
	// Preview shows a short excerpt of its final message.
	Preview string
	// Count is the last contiguous position in the branch.
	Count int64
}

func (s *Store) Topics(ctx context.Context, chatID string, before int64) ([]Topic, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT b.id,coalesce(substr(m.text,1,120),''),coalesce(bm.position,0)
		FROM branches b LEFT JOIN branch_messages bm ON bm.branch_id=b.id
			AND bm.position=(SELECT max(position) FROM branch_messages WHERE branch_id=b.id)
		LEFT JOIN messages m ON m.id=bm.message_id
		WHERE b.chat_id=? AND (?=0 OR b.id<?) ORDER BY b.id DESC LIMIT ?`, chatID, before, before, PageSize+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var topics []Topic
	for rows.Next() {
		var topic Topic
		if err := rows.Scan(&topic.Branch, &topic.Preview, &topic.Count); err != nil {
			return nil, err
		}
		topics = append(topics, topic)
	}
	return topics, rows.Err()
}

func (s *Store) ForkChat(ctx context.Context, source workspace.Chat, through int64, title string) (workspace.Chat, error) {
	c := source
	c.Archived = false
	c.ID, c.Title, c.Pinned, c.Updated = rand.Text(), title, false, time.Now()
	err := s.write(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO chats(id,title,project_id,model,assistant,tools,updated,folder)
			SELECT ?,?,project_id,model,assistant,tools,?,folder FROM chats WHERE id=?`, c.ID, c.Title, c.Updated.UnixMilli(), source.ID); err != nil {
			return err
		}
		branch, err := fork(ctx, tx, c.ID, source.BranchID, through)
		c.BranchID = branch
		return err
	})
	return c, err
}

func fork(ctx context.Context, tx *sql.Tx, chatID string, original, through int64) (int64, error) {
	var branch int64
	err := tx.QueryRowContext(ctx, `INSERT INTO branches(chat_id,parent_id,fork_position,summary,summary_through)
		SELECT ?,id,?,CASE WHEN summary_through<=? THEN summary ELSE '' END,
		    CASE WHEN summary_through<=? THEN summary_through ELSE 0 END
		FROM branches WHERE id=? RETURNING id`, chatID, through, through, through, original).Scan(&branch)
	if err != nil {
		return 0, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO branch_messages SELECT ?, position, message_id FROM branch_messages
		WHERE branch_id=? AND position<=?`, branch, original, through); err != nil {
		return 0, err
	}
	_, err = tx.ExecContext(ctx, "UPDATE chats SET branch_id=? WHERE id=?", branch, chatID)
	return branch, err
}

func (s *Store) Draft(ctx context.Context, chatID string) (workspace.Draft, error) {
	var d workspace.Draft
	err := s.db.QueryRowContext(ctx, "SELECT text FROM drafts WHERE chat_id=?", chatID).Scan(&d.Text)
	if errors.Is(err, sql.ErrNoRows) {
		return d, nil
	}
	if err != nil {
		return d, err
	}
	d.Attachments, err = readAttachments(ctx, s.db, "WHERE draft_id=?", chatID)
	return d, err
}

func (s *Store) SaveDraft(ctx context.Context, chatID string, d workspace.Draft) error {
	return s.write(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM drafts WHERE chat_id=?", chatID); err != nil {
			return err
		}
		if d.Text == "" && len(d.Attachments) == 0 {
			return nil
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO drafts VALUES (?,?)", chatID, d.Text); err != nil {
			return err
		}
		for _, attachment := range d.Attachments {
			if _, err := tx.ExecContext(ctx, "INSERT INTO attachments(draft_id,name,mime,data) VALUES (?,?,?,?)", chatID, attachment.Name, attachment.MIME, attachment.Data); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) SaveDraftText(ctx context.Context, chatID, text string) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO drafts VALUES (?,?) ON CONFLICT(chat_id) DO UPDATE SET text=excluded.text", chatID, text)
	return err
}

func (s *Store) Anchor(ctx context.Context, branch int64) (workspace.Anchor, error) {
	var anchor workspace.Anchor
	var raw []byte
	err := s.db.QueryRowContext(ctx, "SELECT anchor FROM branches WHERE id=?", branch).Scan(&raw)
	if err == nil && len(raw) > 0 {
		err = json.Unmarshal(raw, &anchor)
	}
	return anchor, err
}

func (s *Store) SaveAnchor(ctx context.Context, branch int64, anchor workspace.Anchor) error {
	raw, err := encode(anchor)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "UPDATE branches SET anchor=? WHERE id=?", raw, branch)
	return err
}

func (s *Store) Summary(ctx context.Context, branch int64) (workspace.Summary, error) {
	var v workspace.Summary
	err := s.db.QueryRowContext(ctx, "SELECT summary,summary_through FROM branches WHERE id=?", branch).Scan(&v.Text, &v.Through)
	return v, err
}

func (s *Store) SaveSummary(ctx context.Context, branch int64, summary workspace.Summary) error {
	_, err := s.db.ExecContext(ctx, "UPDATE branches SET summary=?,summary_through=? WHERE id=?", summary.Text, summary.Through, branch)
	return err
}
