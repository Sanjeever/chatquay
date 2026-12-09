package storage

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

const maxImportItems = 1000

type ImportBundle struct {
	Providers  []workspace.Provider
	Assistants []workspace.Assistant
	Projects   []workspace.Project
	Tools      string
}

type ImportResult struct {
	Providers, Assistants, Projects int
}

// Import adds the bundle as new entries. Provider names stay unique so the
// model picker remains unambiguous.
func (s *Store) Import(ctx context.Context, bundle ImportBundle) (ImportResult, error) {
	var result ImportResult
	if len(bundle.Providers) > maxImportItems || len(bundle.Assistants) > maxImportItems || len(bundle.Projects) > maxImportItems {
		return result, errors.New("configuration import exceeds supported limits")
	}
	err := s.write(ctx, func(tx *sql.Tx) error {
		names, err := providerNames(ctx, tx)
		if err != nil {
			return err
		}
		remap := make(map[string]string, len(bundle.Providers))
		for _, p := range bundle.Providers {
			name := strings.TrimSpace(p.Name)
			if name == "" {
				name = "Imported provider"
			}
			name = uniqueName(name, names)
			oldID := p.ID
			p.ID, p.Name = rand.Text(), name
			if oldID != "" {
				remap[oldID] = p.ID
			}
			data, err := encode(p)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO providers(id,data) VALUES(?,?)", p.ID, data); err != nil {
				return err
			}
			result.Providers++
		}
		for _, a := range bundle.Assistants {
			if strings.TrimSpace(a.Name) == "" {
				a.Name = "Imported assistant"
			}
			if next, ok := remap[a.Model.ProviderID]; ok {
				a.Model.ProviderID = next
			}
			a.ID = rand.Text()
			data, err := encode(a)
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO assistants(id,data) VALUES(?,?)", a.ID, data); err != nil {
				return err
			}
			result.Assistants++
		}
		for _, p := range bundle.Projects {
			if strings.TrimSpace(p.Name) == "" {
				p.Name = "Imported project"
			}
			p.ID = rand.Text()
			if _, err := tx.ExecContext(ctx, "INSERT INTO projects(id,name,instruction,memory) VALUES(?,?,?,?)",
				p.ID, p.Name, p.Instruction, p.Memory); err != nil {
				return err
			}
			result.Projects++
		}
		if bundle.Tools != "" {
			if _, err := tx.ExecContext(ctx, "INSERT INTO settings(name,value) VALUES('tools',?) ON CONFLICT(name) DO UPDATE SET value=excluded.value", bundle.Tools); err != nil {
				return err
			}
		}
		return nil
	})
	return result, err
}

func providerNames(ctx context.Context, tx *sql.Tx) (map[string]bool, error) {
	rows, err := tx.QueryContext(ctx, "SELECT data FROM providers")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := make(map[string]bool)
	for rows.Next() {
		var raw []byte
		var p workspace.Provider
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, err
		}
		names[strings.ToLower(strings.TrimSpace(p.Name))] = true
	}
	return names, rows.Err()
}

func uniqueName(base string, names map[string]bool) string {
	name := base
	if names[strings.ToLower(name)] {
		name = base + " (imported)"
		for n := 2; names[strings.ToLower(name)]; n++ {
			name = fmt.Sprintf("%s (imported %d)", base, n)
		}
	}
	names[strings.ToLower(name)] = true
	return name
}
