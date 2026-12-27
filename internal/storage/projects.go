package storage

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

func (s *Store) Projects(ctx context.Context) ([]workspace.Project, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id,name,instruction,memory,libraries FROM projects ORDER BY name COLLATE NOCASE,id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var projects []workspace.Project
	for rows.Next() {
		var p workspace.Project
		var raw []byte
		if err := rows.Scan(&p.ID, &p.Name, &p.Instruction, &p.Memory, &raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, &p.Libraries); err != nil {
			return nil, err
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

func (s *Store) SaveProject(ctx context.Context, p workspace.Project) (workspace.Project, error) {
	if strings.TrimSpace(p.Name) == "" {
		return p, errors.New("project name is required")
	}
	if p.ID == "" {
		p.ID = rand.Text()
	}
	raw, err := encode(p.Libraries)
	if err != nil {
		return p, err
	}
	_, err = s.db.ExecContext(ctx, `INSERT INTO projects(id,name,instruction,memory,libraries) VALUES (?,?,?,?,?) ON CONFLICT(id)
		DO UPDATE SET name=excluded.name,instruction=excluded.instruction,memory=excluded.memory,libraries=excluded.libraries`, p.ID, p.Name, p.Instruction, p.Memory, raw)
	return p, err
}

func (s *Store) DeleteProject(ctx context.Context, id string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM projects WHERE id=?", id)
	return err
}

type ProjectFile struct {
	ID   int64
	Name string
}

func (s *Store) ProjectFiles(ctx context.Context, id string) ([]ProjectFile, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id,name FROM project_files WHERE project_id=? ORDER BY id", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var files []ProjectFile
	for rows.Next() {
		var f ProjectFile
		if err := rows.Scan(&f.ID, &f.Name); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, rows.Err()
}

func (s *Store) ProjectContext(ctx context.Context, id string, budget int) (workspace.Project, []workspace.Attachment, error) {
	p := workspace.Project{ID: id}
	if id == "" {
		return p, nil, nil
	}
	var raw []byte
	if err := s.db.QueryRowContext(ctx, "SELECT name,instruction,memory,libraries FROM projects WHERE id=?", id).Scan(&p.Name, &p.Instruction, &p.Memory, &raw); err != nil {
		return p, nil, err
	}
	if err := json.Unmarshal(raw, &p.Libraries); err != nil {
		return p, nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT name,mime,data FROM project_files WHERE id IN (
		SELECT id FROM (SELECT id,sum(length(data)) OVER (ORDER BY id) AS used FROM project_files WHERE project_id=?)
		WHERE used<=?
	) ORDER BY id`, id, budget)
	if err != nil {
		return p, nil, err
	}
	defer rows.Close()
	var docs []workspace.Attachment
	for rows.Next() {
		var a workspace.Attachment
		if err := rows.Scan(&a.Name, &a.MIME, &a.Data); err != nil {
			return p, nil, err
		}
		docs = append(docs, a)
	}
	return p, docs, rows.Err()
}

func (s *Store) SaveProjectFiles(ctx context.Context, id string, files []workspace.Attachment) error {
	return s.write(ctx, func(tx *sql.Tx) error {
		for _, a := range files {
			if _, err := tx.ExecContext(ctx, "INSERT INTO project_files(project_id,name,mime,data) VALUES (?,?,?,?)", id, a.Name, a.MIME, a.Data); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) DeleteProjectFile(ctx context.Context, project string, id int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM project_files WHERE project_id=? AND id=?", project, id)
	return err
}
