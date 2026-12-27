package storage

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

const knowledgeSchema = `
-- Local knowledge collections selected per conversation.
CREATE TABLE libraries (
    -- Stable collection identity.
    id TEXT PRIMARY KEY,
    -- User-assigned display name.
    name TEXT NOT NULL UNIQUE
);
-- Local document sections, updated independently when re-indexing.
CREATE TABLE knowledge_chunks (
    -- Search row ID.
    id INTEGER PRIMARY KEY,
    -- Owner collection.
    library_id TEXT NOT NULL,
    -- Document identity within the collection.
    file TEXT NOT NULL,
    -- One-based citation number.
    section INTEGER NOT NULL,
    -- Original text including whitespace.
    body TEXT NOT NULL,
    -- One indexed copy of each section.
    UNIQUE(library_id,file,section)
);
-- Trigram index for mixed-language substring matching.
CREATE VIRTUAL TABLE knowledge_search USING fts5(
    -- Searchable body of a local section.
    body,content='knowledge_chunks',content_rowid='id',tokenize='trigram'
);`

type Library struct {
	// ID is stable across document changes.
	ID string
	// Name is displayed in conversation settings and source labels.
	Name string
}
type Document struct {
	// Name identifies a document in its library.
	Name string
	// Sections counts the indexed parts.
	Sections int
}

func (s *Store) Libraries(ctx context.Context) ([]Library, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id,name FROM libraries ORDER BY name COLLATE NOCASE")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var all []Library
	for rows.Next() {
		var l Library
		if err := rows.Scan(&l.ID, &l.Name); err != nil {
			return nil, err
		}
		all = append(all, l)
	}
	return all, rows.Err()
}

func (s *Store) CreateLibrary(ctx context.Context, name string) (Library, error) {
	l := Library{ID: rand.Text(), Name: strings.TrimSpace(name)}
	if l.Name == "" || len(l.Name) > 256 {
		return Library{}, errors.New("invalid library name")
	}
	_, err := s.db.ExecContext(ctx, "INSERT INTO libraries(id,name) VALUES(?,?)", l.ID, l.Name)
	return l, err
}

func (s *Store) Documents(ctx context.Context, id string) ([]Document, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT file,count(*) FROM knowledge_chunks WHERE library_id=? GROUP BY file ORDER BY file", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var docs []Document
	for rows.Next() {
		var d Document
		if err := rows.Scan(&d.Name, &d.Sections); err != nil {
			return nil, err
		}
		docs = append(docs, d)
	}
	return docs, rows.Err()
}

func removeChunks(ctx context.Context, tx *sql.Tx, library, file string, after int) error {
	const filter = " WHERE library_id=? AND (?='' OR file=?) AND section>?"
	if _, err := tx.ExecContext(ctx, `INSERT INTO knowledge_search(knowledge_search,rowid,body)
		SELECT 'delete',id,body FROM knowledge_chunks`+filter, library, file, file, after); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "DELETE FROM knowledge_chunks"+filter, library, file, file, after)
	return err
}

func (s *Store) DeleteDocument(ctx context.Context, library, file string) error {
	if file == "" {
		return errors.New("missing document")
	}
	return s.write(ctx, func(tx *sql.Tx) error { return removeChunks(ctx, tx, library, file, 0) })
}

func (s *Store) DeleteLibrary(ctx context.Context, id string) error {
	return s.write(ctx, func(tx *sql.Tx) error {
		if err := removeChunks(ctx, tx, id, "", 0); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "DELETE FROM libraries WHERE id=?", id)
		return err
	})
}

func (s *Store) IndexDocument(ctx context.Context, library, file string, parts []string) error {
	if file == "" || len(parts) == 0 {
		return errors.New("empty document")
	}
	return s.write(ctx, func(tx *sql.Tx) error {
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM libraries WHERE id=?)", library).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return sql.ErrNoRows
		}
		for i, body := range parts {
			var id int64
			var old string
			err := tx.QueryRowContext(ctx, "SELECT id,body FROM knowledge_chunks WHERE library_id=? AND file=? AND section=?", library, file, i+1).Scan(&id, &old)
			switch {
			case errors.Is(err, sql.ErrNoRows):
				err = tx.QueryRowContext(ctx, "INSERT INTO knowledge_chunks(library_id,file,section,body) VALUES(?,?,?,?) RETURNING id", library, file, i+1, body).Scan(&id)
			case err != nil:
				return err
			case old == body:
				continue
			default:
				if _, err := tx.ExecContext(ctx, "INSERT INTO knowledge_search(knowledge_search,rowid,body) VALUES('delete',?,?)", id, old); err != nil {
					return err
				}
				_, err = tx.ExecContext(ctx, "UPDATE knowledge_chunks SET body=?,embedding=NULL,embedding_model='' WHERE id=?", body, id)
			}
			if err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, "INSERT INTO knowledge_search(rowid,body) VALUES(?,?)", id, body); err != nil {
				return err
			}
		}
		return removeChunks(ctx, tx, library, file, len(parts))
	})
}

func termsFor(text string) string {
	var terms []string
	seen := map[string]bool{}
	add := func(term string) {
		if len(terms) < 20 && !seen[term] {
			seen[term] = true
			terms = append(terms, `"`+term+`"`)
		}
	}
	for _, word := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		r := []rune(word)
		if len(r) < 3 {
			continue
		}
		if len(r) > 3 && unicode.Is(unicode.Han, r[0]) {
			for i := 0; i+3 <= len(r) && len(terms) < 20; i++ {
				add(string(r[i : i+3]))
			}
		} else {
			add(string(r[:min(64, len(r))]))
		}
		if len(terms) >= 20 {
			break
		}
	}
	return strings.Join(terms, " OR ")
}

func (s *Store) Retrieve(ctx context.Context, libraries []string, question string) ([]workspace.Source, error) {
	question = strings.TrimSpace(question)
	if len(libraries) == 0 || question == "" {
		return nil, nil
	}
	if len(question) > 4096 {
		question = question[:4096]
	}
	ids, err := encode(libraries)
	if err != nil {
		return nil, err
	}
	match := termsFor(question)
	query := `SELECT l.name,k.file,k.section,k.body FROM knowledge_search
		JOIN knowledge_chunks k ON k.id=knowledge_search.rowid JOIN libraries l ON l.id=k.library_id
		WHERE knowledge_search MATCH ? AND l.id IN (SELECT value FROM json_each(?))
		ORDER BY rank LIMIT 5`
	if match == "" {
		if utf8.RuneCountInString(question) > 2 {
			return nil, nil
		}
		match = question
		query = `SELECT l.name,k.file,k.section,k.body FROM knowledge_chunks k JOIN libraries l ON l.id=k.library_id
			WHERE instr(lower(k.body),lower(?))>0 AND l.id IN (SELECT value FROM json_each(?)) LIMIT 5`
	}
	rows, err := s.db.QueryContext(ctx, query, match, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var sources []workspace.Source
	for rows.Next() {
		var source workspace.Source
		if err := rows.Scan(&source.Library, &source.File, &source.Section, &source.Text); err != nil {
			return nil, err
		}
		sources = append(sources, source)
	}
	return sources, rows.Err()
}
