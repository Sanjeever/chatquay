package storage

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func (s *Store) Providers(ctx context.Context) ([]workspace.Provider, error) {
	return configs[workspace.Provider](ctx, s, "providers")
}

func (s *Store) SaveProvider(ctx context.Context, p workspace.Provider) (workspace.Provider, error) {
	if strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Endpoint) == "" {
		return p, errors.New("provider name and endpoint are required")
	}
	if p.ID == "" {
		p.ID = rand.Text()
	}
	return p, s.saveConfig(ctx, "providers", p.ID, p)
}

func (s *Store) DeleteProvider(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM providers WHERE id=?", id)
	return err
}

func (s *Store) Assistants(ctx context.Context) ([]workspace.Assistant, error) {
	return configs[workspace.Assistant](ctx, s, "assistants")
}

func (s *Store) SaveAssistant(ctx context.Context, a workspace.Assistant) (workspace.Assistant, error) {
	if strings.TrimSpace(a.Name) == "" {
		return a, errors.New("assistant name is required")
	}
	if a.ID == "" {
		a.ID = rand.Text()
	}
	return a, s.saveConfig(ctx, "assistants", a.ID, a)
}

func (s *Store) DeleteAssistant(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM assistants WHERE id=?", id)
	return err
}

func configs[T any](ctx context.Context, s *Store, table string) ([]T, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT data FROM "+table+" ORDER BY rowid")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []T
	for rows.Next() {
		var raw []byte
		var config T
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &config); err != nil {
			return nil, err
		}
		result = append(result, config)
	}
	return result, rows.Err()
}

func (s *Store) saveConfig(ctx context.Context, table, id string, value any) error {
	data, err := encode(value)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, "INSERT INTO "+table+" VALUES (?,?) ON CONFLICT(id) DO UPDATE SET data=excluded.data", id, data)
	return err
}
