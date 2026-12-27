package storage

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

const organizationSchema = `
-- Folder label independent of project membership and context.
ALTER TABLE chats ADD COLUMN folder TEXT NOT NULL DEFAULT '';
-- Archived conversations remain fully searchable.
ALTER TABLE chats ADD COLUMN archived INTEGER NOT NULL DEFAULT 0;
-- Stable sidebar ordering for active and archived conversations.
CREATE INDEX chats_sidebar ON chats(archived,pinned DESC,updated DESC,id);`

// ChatIndex avoids loading assistant instructions and tool settings for
// conversations that the user has not opened.
func (s *Store) ChatIndex(ctx context.Context) ([]workspace.Chat, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,title,pinned,folder,archived,updated,coalesce(project_id,'')
		FROM chats ORDER BY archived,pinned DESC,updated DESC,id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []workspace.Chat
	for rows.Next() {
		var chat workspace.Chat
		var ms int64
		if err := rows.Scan(&chat.ID, &chat.Title, &chat.Pinned, &chat.Folder, &chat.Archived, &ms, &chat.ProjectID); err != nil {
			return nil, err
		}
		chat.Updated = time.UnixMilli(ms)
		list = append(list, chat)
	}
	return list, rows.Err()
}

// Organize updates all selected IDs or none if the selection is stale.
func (s *Store) Organize(ctx context.Context, ids []string, folder *string, archive *bool) error {
	if len(ids) == 0 || (folder == nil && archive == nil) || (folder != nil && len(*folder) > 256) {
		return errors.New("invalid chat organization change")
	}
	raw, err := encode(ids)
	if err != nil {
		return err
	}
	return s.write(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `UPDATE chats SET folder=coalesce(?,folder),archived=coalesce(?,archived)
			WHERE id IN (SELECT value FROM json_each(?))`, folder, archive, raw)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != int64(len(ids)) {
			return errors.New("conversation selection changed")
		}
		return nil
	})
}
