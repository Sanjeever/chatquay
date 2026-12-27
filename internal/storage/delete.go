package storage

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

type DeleteScope int

const (
	OneMessage DeleteScope = iota
	BeforeMessage
	FromMessage
)

// DeleteMessages changes only the selected path. Messages still referenced
// by another path retain their files and search entries.
func (s *Store) DeleteMessages(ctx context.Context, chat workspace.Chat, pivot workspace.Message, scope DeleteScope) error {
	return s.write(ctx, func(tx *sql.Tx) error {
		branch := chat.BranchID
		var last int64
		if err := tx.QueryRowContext(ctx, `SELECT (SELECT max(position) FROM branch_messages WHERE branch_id=c.branch_id)
			FROM chats c JOIN branch_messages bm ON bm.branch_id=c.branch_id
			WHERE c.id=? AND c.branch_id=? AND bm.position=? AND bm.message_id=?
			AND NOT EXISTS (SELECT 1 FROM branch_messages path JOIN messages m ON m.id=path.message_id
			    WHERE path.branch_id=c.branch_id AND m.status='generating')`, chat.ID, branch, pivot.Position, pivot.ID).Scan(&last); err != nil {
			return err
		}
		start, end := pivot.Position, pivot.Position
		switch scope {
		case OneMessage:
		case BeforeMessage:
			start, end = 1, pivot.Position-1
		case FromMessage:
			end = last
		default:
			return errors.New("unknown deletion scope")
		}
		if end < start {
			return errors.New("no messages selected")
		}
		if _, err := tx.ExecContext(ctx, `
			-- Limit orphan cleanup to this deletion, even on a large workspace.
			CREATE TEMP TABLE removed_messages (
				-- Message previously referenced by the selected path.
				id INTEGER PRIMARY KEY
			)`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO removed_messages SELECT message_id FROM branch_messages
			WHERE branch_id=? AND position BETWEEN ? AND ?`, branch, start, end); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM branch_messages WHERE branch_id=? AND position BETWEEN ? AND ?`, branch, start, end); err != nil {
			return err
		}
		removed := end - start + 1
		if end < last {
			// Move the suffix through negative positions to avoid primary key collisions.
			if _, err := tx.ExecContext(ctx, "UPDATE branch_messages SET position=-position WHERE branch_id=? AND position>?", branch, end); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE branch_messages SET position=-position-? WHERE branch_id=? AND position<0", removed, branch); err != nil {
				return err
			}
		}
		if _, err := tx.ExecContext(ctx, `UPDATE branches SET anchor='',
			summary=CASE WHEN summary_through>=? THEN '' ELSE summary END,
			summary_through=CASE WHEN summary_through<? THEN summary_through
				WHEN summary='' THEN max(?-1,summary_through-?) ELSE 0 END
			WHERE id=?`, start, start, start, removed, branch); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM messages WHERE id IN (SELECT id FROM removed_messages)
			AND NOT EXISTS (SELECT 1 FROM branch_messages WHERE message_id=messages.id)`); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DROP TABLE temp.removed_messages")
		return err
	})
}
