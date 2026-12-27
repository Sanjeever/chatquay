package storage

import (
	"context"
	"crypto/rand"
	"errors"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

const skillSchema = `
-- Locally authored reusable instructions exposed through tool calls.
CREATE TABLE skills (
    -- Stable identifier distinct from the editable name.
    id TEXT PRIMARY KEY,
    -- Unique name in the local catalog.
    name TEXT NOT NULL UNIQUE,
    -- Brief description supplied with the tool definition.
    description TEXT NOT NULL,
    -- Full Markdown instructions loaded only on request.
    body TEXT NOT NULL
);`

func (s *Store) Skills(ctx context.Context) ([]workspace.Skill, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id,name,description FROM skills ORDER BY name COLLATE NOCASE")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []workspace.Skill
	for rows.Next() {
		var item workspace.Skill
		if err := rows.Scan(&item.ID, &item.Name, &item.Description); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func (s *Store) SkillBody(ctx context.Context, id string) (string, error) {
	var text string
	err := s.db.QueryRowContext(ctx, "SELECT body FROM skills WHERE id=?", id).Scan(&text)
	return text, err
}

func (s *Store) SaveSkill(ctx context.Context, item workspace.Skill, body string) (workspace.Skill, error) {
	item.Name = strings.TrimSpace(item.Name)
	item.Description = strings.TrimSpace(item.Description)
	if len(item.Name) > 96 || item.Name == "" || len(item.Description) > 512 || item.Description == "" || len(body) > 32<<10 || strings.TrimSpace(body) == "" {
		return item, errors.New("invalid skill")
	}
	if item.ID == "" {
		item.ID = rand.Text()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO skills(id,name,description,body) VALUES(?,?,?,?)
		ON CONFLICT(id) DO UPDATE SET name=excluded.name,description=excluded.description,body=excluded.body`, item.ID, item.Name, item.Description, body)
	return item, err
}

func (s *Store) DeleteSkill(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM skills WHERE id=?", id)
	return err
}
