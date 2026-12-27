package storage

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofrs/flock"
	_ "modernc.org/sqlite"
)

const (
	applicationID = 0x4351474f
	schemaVersion = 9
	PageSize      = 32
	MaxPage       = 256
)

//go:embed schema.sql
var schema string

type Store struct {
	db   *sql.DB
	lock *flock.Flock
}

var (
	ErrWorkspaceFormat = errors.New("unsupported workspace format")
	ErrWorkspaceOpen   = errors.New("workspace is already open")
)

func Open(ctx context.Context, path string, create bool) (*Store, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if create {
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return nil, err
		}
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			err = file.Close()
		} else if errors.Is(err, os.ErrExist) {
			create = false
			err = nil
		}
		if err != nil {
			return nil, err
		}
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("workspace must be a regular file")
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return nil, err
	}
	lock := flock.New(path + ".lock")
	locked, err := lock.TryLock()
	if err != nil {
		return nil, err
	}
	if !locked {
		return nil, ErrWorkspaceOpen
	}
	db, err := connect(path, "rw")
	if err != nil {
		lock.Close()
		return nil, err
	}
	db.SetMaxOpenConns(4)
	store := &Store{db: db, lock: lock}
	if err := store.initialize(ctx, create); err != nil {
		store.Close()
		return nil, err
	}
	return store, nil
}

func connect(path, mode string) (*sql.DB, error) {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	dsn := url.URL{Scheme: "file", Path: path, RawQuery: "mode=" + mode + "&_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"}
	return sql.Open("sqlite", dsn.String())
}

func (s *Store) initialize(ctx context.Context, create bool) error {
	err := s.write(ctx, func(tx *sql.Tx) error {
		var id, version int
		if err := tx.QueryRowContext(ctx, "PRAGMA application_id").Scan(&id); err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
			return err
		}
		if id == 0 && version == 0 && create {
			var tables int
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema").Scan(&tables); err != nil {
				return err
			}
			if tables == 0 {
				if _, err := tx.ExecContext(ctx, fmt.Sprintf("%s\nPRAGMA application_id=%d; PRAGMA user_version=2;", schema, applicationID)); err != nil {
					return err
				}
				version = 2
				return migrate(ctx, tx, &version)
			}
		}
		if err := checkFormat(id, version); err != nil {
			return err
		}
		if err := migrate(ctx, tx, &version); err != nil {
			return err
		}
		return checkVersion(id, version)
	})
	if err != nil {
		return err
	}
	var journal string
	if err := s.db.QueryRowContext(ctx, "PRAGMA journal_mode=WAL").Scan(&journal); err != nil {
		return err
	}
	if journal != "wal" {
		return errors.New("workspace requires SQLite WAL")
	}
	_, err = s.db.ExecContext(ctx, "UPDATE messages SET status='interrupted' WHERE status='generating'")
	return err
}

func migrate(ctx context.Context, tx *sql.Tx, version *int) error {
	for *version < schemaVersion {
		switch *version {
		case 1:
			if _, err := tx.ExecContext(ctx, "ALTER TABLE projects ADD COLUMN memory TEXT NOT NULL DEFAULT ''"); err != nil {
				return err
			}
			*version = 2
		case 2:
			if _, err := tx.ExecContext(ctx, queueSchema); err != nil {
				return err
			}
			*version = 3
		case 3:
			if _, err := tx.ExecContext(ctx, imageSchema); err != nil {
				return err
			}
			*version = 4
		case 4:
			if _, err := tx.ExecContext(ctx, knowledgeSchema); err != nil {
				return err
			}
			*version = 5
		case 5:
			if _, err := tx.ExecContext(ctx, embeddingSchema); err != nil {
				return err
			}
			*version = 6
		case 6:
			if _, err := tx.ExecContext(ctx, skillSchema); err != nil {
				return err
			}
			*version = 7
		case 7:
			if _, err := tx.ExecContext(ctx, organizationSchema); err != nil {
				return err
			}
			*version = 8
		case 8:
			if _, err := tx.ExecContext(ctx, `
				-- Local knowledge collections selected for all project conversations.
				ALTER TABLE projects ADD COLUMN libraries TEXT NOT NULL DEFAULT '[]'`); err != nil {
				return err
			}
			*version = 9
		default:
			return fmt.Errorf("unsupported ChatQuay workspace version %d", *version)
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version=%d", *version)); err != nil {
			return err
		}
	}
	if *version > schemaVersion {
		return fmt.Errorf("workspace version %d is newer than supported", *version)
	}
	return nil
}

func checkVersion(id, version int) error {
	if id != applicationID {
		return errors.New("file is not a ChatQuay Go workspace")
	}
	if version != schemaVersion {
		return fmt.Errorf("unsupported ChatQuay Go workspace version %d", version)
	}
	return nil
}

// checkFormat accepts workspaces that a restore can migrate on first open.
func checkFormat(id, version int) error {
	if id != applicationID {
		return ErrWorkspaceFormat
	}
	if version < 1 || version > schemaVersion {
		return fmt.Errorf("%w (version %d)", ErrWorkspaceFormat, version)
	}
	return nil
}

func (s *Store) Close() error { return errors.Join(s.db.Close(), s.lock.Close()) }

func (s *Store) write(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func encode[T any](v T) (string, error) {
	data, err := json.Marshal(v)
	return string(data), err
}

func (s *Store) Setting(ctx context.Context, name string) (string, error) {
	var value string
	err := s.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE name=?", name).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return value, err
}

func (s *Store) SetSetting(ctx context.Context, name, value string) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO settings VALUES (?,?) ON CONFLICT(name) DO UPDATE SET value=excluded.value", name, value)
	return err
}
