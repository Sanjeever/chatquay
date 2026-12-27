package storage

import (
	"context"
	"time"

	"github.com/Sanjeever/chatquay/internal/workspace"
)

const imageSchema = `
-- User-generated images in reverse creation order, independent of chats.
CREATE TABLE generated_images (
    -- Stable gallery identity for selection and deletion.
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    -- Creation time in Unix milliseconds.
    created INTEGER NOT NULL,
    -- Text supplied to the provider.
    prompt TEXT NOT NULL,
    -- Model or deployment used to generate the image.
    model TEXT NOT NULL,
    -- Requested resolution.
    size TEXT NOT NULL,
    -- Requested rendering quality.
    quality TEXT NOT NULL,
    -- Validated image media type.
    mime TEXT NOT NULL,
    -- Small PNG for paginated browsing.
    thumbnail BLOB NOT NULL,
    -- Original raster bytes returned by the provider.
    data BLOB NOT NULL
);`

type ImageEntry struct {
	// ID identifies the stored original.
	ID int64
	// Created records local completion time in Unix milliseconds.
	Created int64
	// Prompt records the user's request.
	Prompt string
	// Model labels the image in the gallery.
	Model string
	// Size records the requested resolution.
	Size string
	// Quality records the requested quality.
	Quality string
	// Thumbnail avoids decoding originals when browsing.
	Thumbnail []byte
}

func (s *Store) SaveImage(ctx context.Context, item ImageEntry, file workspace.Attachment) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `INSERT INTO generated_images(created,prompt,model,size,quality,mime,thumbnail,data)
		VALUES(?,?,?,?,?,?,?,?) RETURNING id`, time.Now().UnixMilli(), item.Prompt, item.Model, item.Size, item.Quality, file.MIME, item.Thumbnail, file.Data).Scan(&id)
	return id, err
}

const GallerySize = 12

func (s *Store) Images(ctx context.Context, before int64) ([]ImageEntry, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,created,prompt,model,size,quality,thumbnail FROM generated_images
		WHERE id<? ORDER BY id DESC LIMIT ?`, before, GallerySize+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []ImageEntry
	for rows.Next() {
		var row ImageEntry
		if err := rows.Scan(&row.ID, &row.Created, &row.Prompt, &row.Model, &row.Size, &row.Quality, &row.Thumbnail); err != nil {
			return nil, err
		}
		entries = append(entries, row)
	}
	return entries, rows.Err()
}

func (s *Store) Image(ctx context.Context, id int64) (workspace.Attachment, error) {
	var file workspace.Attachment
	err := s.db.QueryRowContext(ctx, "SELECT mime,data FROM generated_images WHERE id=?", id).Scan(&file.MIME, &file.Data)
	file.Name = "image." + map[string]string{"image/png": "png", "image/jpeg": "jpg", "image/webp": "webp"}[file.MIME]
	return file, err
}

func (s *Store) DeleteImage(ctx context.Context, id int64) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM generated_images WHERE id=?", id)
	return err
}
