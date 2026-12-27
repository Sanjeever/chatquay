package storage

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"math"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

const embeddingSchema = `
-- Identifies the provider, endpoint and model that produced the current vector.
ALTER TABLE knowledge_chunks ADD COLUMN embedding_model TEXT NOT NULL DEFAULT '';
-- Unit-length float32 vector in little-endian order, absent until explicit indexing.
ALTER TABLE knowledge_chunks ADD COLUMN embedding BLOB;`

type Passage struct {
	// ID identifies a chunk within the local database.
	ID int64
	// Body must still match at commit time.
	Body string
}

func (s *Store) VectorCount(ctx context.Context, libraries []string, model string) (int, error) {
	ids, err := encode(libraries)
	if err != nil {
		return 0, err
	}
	var count int
	err = s.db.QueryRowContext(ctx, `SELECT count(*) FROM knowledge_chunks
		WHERE library_id IN (SELECT value FROM json_each(?)) AND embedding_model=?`, ids, model).Scan(&count)
	return count, err
}

func (s *Store) Unembedded(ctx context.Context, library, model string, after int64) ([]Passage, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,body FROM knowledge_chunks
		WHERE library_id=? AND embedding_model<>? AND id>? ORDER BY id LIMIT 16`, library, model, after)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var page []Passage
	for rows.Next() {
		var p Passage
		if err := rows.Scan(&p.ID, &p.Body); err != nil {
			return nil, err
		}
		page = append(page, p)
	}
	return page, rows.Err()
}

func unitVector(v []float32) ([]float32, error) {
	var length float64
	for _, x := range v {
		length += float64(x) * float64(x)
	}
	if length == 0 || math.IsNaN(length) || math.IsInf(length, 0) {
		return nil, errors.New("invalid embedding norm")
	}
	length = math.Sqrt(length)
	out := make([]float32, len(v))
	for i, x := range v {
		out[i] = float32(float64(x) / length)
	}
	return out, nil
}

func (s *Store) SaveVectors(ctx context.Context, library, model string, page []Passage, vectors [][]float32) error {
	if len(vectors) != len(page) {
		return errors.New("incomplete embedding batch")
	}
	return s.write(ctx, func(tx *sql.Tx) error {
		for i, p := range page {
			v, err := unitVector(vectors[i])
			if err != nil {
				return err
			}
			data := make([]byte, 4*len(v))
			for n, x := range v {
				binary.LittleEndian.PutUint32(data[4*n:], math.Float32bits(x))
			}
			var id int64
			if err := tx.QueryRowContext(ctx, `UPDATE knowledge_chunks SET embedding_model=?,embedding=?
				WHERE library_id=? AND id=? AND body=? RETURNING id`, model, data, library, p.ID, p.Body).Scan(&id); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) VectorMatches(ctx context.Context, libraries []string, model string, vector []float32) ([]workspace.Source, error) {
	unit, err := unitVector(vector)
	if err != nil {
		return nil, err
	}
	ids, err := encode(libraries)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT k.embedding,l.name,k.file,k.section,k.body
		FROM knowledge_chunks k JOIN libraries l ON l.id=k.library_id
		WHERE k.library_id IN (SELECT value FROM json_each(?)) AND k.embedding_model=?`, ids, model)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var best []workspace.Source
	var scores [5]float64
	for rows.Next() {
		var data sql.RawBytes
		var source workspace.Source
		var body sql.RawBytes
		if err := rows.Scan(&data, &source.Library, &source.File, &source.Section, &body); err != nil {
			return nil, err
		}
		if len(data) != len(unit)*4 {
			return nil, errors.New("embedding dimension changed")
		}
		var score float64
		for i, x := range unit {
			score += float64(x) * float64(math.Float32frombits(binary.LittleEndian.Uint32(data[i*4:])))
		}
		pos := 0
		for pos < len(best) && scores[pos] >= score {
			pos++
		}
		if pos >= len(scores) || score <= 0 {
			continue
		}
		if len(best) < len(scores) {
			best = append(best, workspace.Source{})
		}
		copy(scores[pos+1:], scores[pos:])
		copy(best[pos+1:], best[pos:])
		scores[pos] = score
		source.Text = string(body)
		best[pos] = source
	}
	return best, rows.Err()
}
