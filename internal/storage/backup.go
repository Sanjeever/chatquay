package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
)

func Validate(ctx context.Context, path string) error {
	path, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	db, err := connect(path, "ro")
	if err != nil {
		return err
	}
	defer db.Close()
	var id, version int
	if err := db.QueryRowContext(ctx, "PRAGMA application_id").Scan(&id); err != nil {
		return err
	}
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if err := checkVersion(id, version); err != nil {
		return err
	}
	var check string
	if err := db.QueryRowContext(ctx, "PRAGMA integrity_check(1)").Scan(&check); err != nil {
		return err
	}
	if check != "ok" {
		return errors.New("workspace integrity check failed")
	}
	return nil
}

func (s *Store) Backup(ctx context.Context, destination string) error {
	return snapshot(ctx, destination, func(path string) error {
		_, err := s.db.ExecContext(ctx, "VACUUM INTO ?", path)
		return err
	})
}

func Restore(ctx context.Context, source, destination string) error {
	source, err := filepath.Abs(source)
	if err != nil {
		return err
	}
	if err := Validate(ctx, source); err != nil {
		return err
	}
	db, err := connect(source, "ro")
	if err != nil {
		return err
	}
	defer db.Close()
	return snapshot(ctx, destination, func(path string) error {
		_, err := db.ExecContext(ctx, "VACUUM INTO ?", path)
		return err
	})
}

func snapshot(ctx context.Context, destination string, save func(string) error) error {
	path, err := filepath.Abs(destination)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".chatquay-backup-*.sqlite")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := save(tmp.Name()); err != nil {
		return err
	}
	if err := Validate(ctx, tmp.Name()); err != nil {
		return err
	}
	return os.Link(tmp.Name(), path)
}
