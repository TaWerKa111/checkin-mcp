package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("record not found")

type Store struct {
	DB *sql.DB
}

// OpenReadOnly opens an initialized garage database for read-only queries.
func OpenReadOnly(ctx context.Context, path string) (*Store, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	db, err := openSQLite(path, "mode=ro")
	if err != nil {
		return nil, err
	}
	var ready bool
	err = db.QueryRowContext(ctx, `
		SELECT EXISTS (SELECT 1 FROM cars WHERE id = 1) AND (
			SELECT COUNT(*) FROM sqlite_schema WHERE type = 'table'
			AND name IN ('expenses', 'maintenance_items', 'car_issues', 'service_logs', 'attachments')
		) = 5`).Scan(&ready)
	if err != nil || !ready {
		db.Close()
		if err != nil {
			return nil, fmt.Errorf("inspect garage database: %w", err)
		}
		return nil, errors.New("garage database is not initialized; run checkin serve first")
	}
	return &Store{DB: db}, nil
}

func openSQLite(path, options string) (*sql.DB, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	dsn := url.URL{
		Scheme:   "file",
		Path:     filepath.ToSlash(absolute),
		RawQuery: "_pragma=busy_timeout(5000)&" + options,
	}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	// Serialize short repository transactions and session writes inside this process.
	db.SetMaxOpenConns(1)
	return db, nil
}
