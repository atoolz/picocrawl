package storage

import (
	"database/sql"
	_ "embed"
	"fmt"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

// Storage wraps a SQLite database and satisfies engine.Storage.
type Storage struct {
	db *sql.DB
}

// Open opens (or creates) the SQLite database at path and applies the schema.
func Open(path string) (*Storage, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	return &Storage{db: db}, nil
}

// Close closes the underlying database connection.
func (s *Storage) Close() error { return s.db.Close() }

// DB exposes the underlying database handle for ad-hoc queries.
func (s *Storage) DB() *sql.DB { return s.db }
