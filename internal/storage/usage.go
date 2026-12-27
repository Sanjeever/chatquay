package storage

import (
	"context"
	"errors"
)

type ModelUsage struct {
	// Provider is the display name captured with the reply.
	Provider string
	// Model is the actual model ID sent for generation.
	Model string
	// Replies counts replies with provider-reported totals.
	Replies int64
	// Input includes input tokens across all tool rounds.
	Input int64
	// Output includes completion tokens across all tool rounds.
	Output int64
	// Total is the reported total across retained replies.
	Total int64
}

// Usage aggregates the canonical message rows. Branch references must
// never multiply the cost of a shared reply.
func (s *Store) Usage(ctx context.Context) ([]ModelUsage, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT json_extract(detail,'$.Provider'),json_extract(detail,'$.Model'),count(*),
		sum(json_extract(detail,'$.Usage.Input')),sum(json_extract(detail,'$.Usage.Output')),sum(json_extract(detail,'$.Usage.Total'))
		FROM messages WHERE role='assistant' AND json_extract(detail,'$.Usage.Total')>0
		GROUP BY 1,2 ORDER BY 6 DESC,1,2`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []ModelUsage
	for rows.Next() {
		var row ModelUsage
		if err := rows.Scan(&row.Provider, &row.Model, &row.Replies, &row.Input, &row.Output, &row.Total); err != nil {
			return nil, err
		}
		list = append(list, row)
	}
	return list, rows.Err()
}

type Diagnostics struct {
	// Schema is the workspace format version.
	Schema int
	// SQLite is the linked database engine version.
	SQLite string
	// Size is the logical page allocation in bytes.
	Size int64
	// Free estimates bytes on reusable free pages.
	Free int64
}

func (s *Store) Diagnostics(ctx context.Context) (Diagnostics, error) {
	var d Diagnostics
	err := s.db.QueryRowContext(ctx, `SELECT user_version,sqlite_version(),page_count*page_size,freelist_count*page_size
		FROM pragma_user_version,pragma_page_count,pragma_page_size,pragma_freelist_count`).Scan(&d.Schema, &d.SQLite, &d.Size, &d.Free)
	return d, err
}

func (s *Store) Compact(ctx context.Context) error {
	var check string
	if err := s.db.QueryRowContext(ctx, "PRAGMA quick_check(1)").Scan(&check); err != nil {
		return err
	}
	if check != "ok" {
		return errors.New("workspace integrity check failed")
	}
	_, err := s.db.ExecContext(ctx, "VACUUM")
	return err
}
