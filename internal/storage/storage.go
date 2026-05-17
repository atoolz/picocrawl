package storage

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"net/url"
	"time"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

// Storage wraps a SQLite database and satisfies engine.Storage.
type Storage struct {
	db       *sql.DB
	cacheTTL time.Duration
}

// Open opens (or creates) the SQLite database at path and applies the schema.
// WAL mode plus a busy timeout let concurrent crawls write without hitting
// "database is locked" errors.
func Open(path string) (*Storage, error) {
	dsn := path + "?" + url.Values{
		"_pragma": {"busy_timeout(5000)", "journal_mode(WAL)"},
	}.Encode()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// A single connection serializes writes in-process; combined with WAL
	// and the busy timeout this keeps concurrent crawls off the "database
	// is locked" path.
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	return &Storage{db: db}, nil
}

// SetCacheTTL sets how long a cached page stays fresh. Zero disables expiry.
func (s *Storage) SetCacheTTL(d time.Duration) { s.cacheTTL = d }

// PruneToSize deletes the oldest pages until the stored page data is within
// maxMB. maxMB <= 0 disables pruning.
func (s *Storage) PruneToSize(ctx context.Context, maxMB int) error {
	if maxMB <= 0 {
		return nil
	}
	maxBytes := int64(maxMB) << 20
	for {
		var size sql.NullInt64
		var count int64
		err := s.db.QueryRowContext(ctx,
			`SELECT SUM(LENGTH(html)+LENGTH(COALESCE(markdown,''))+LENGTH(COALESCE(meta_json,''))), COUNT(*) FROM pages`).Scan(&size, &count)
		if err != nil {
			return err
		}
		if !size.Valid || count == 0 || size.Int64 <= maxBytes {
			return nil
		}
		// Drop the oldest rows in one batch sized from the average row
		// size, so a large overshoot clears in a pass or two instead of
		// rescanning the table for every 64 rows.
		avg := size.Int64 / count
		if avg < 1 {
			avg = 1
		}
		toDelete := (size.Int64-maxBytes)/avg + 1
		if toDelete > count {
			toDelete = count
		}
		res, err := s.db.ExecContext(ctx,
			`DELETE FROM pages WHERE url IN (SELECT url FROM pages ORDER BY fetched_at ASC LIMIT ?)`, toDelete)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil
		}
	}
}

// Close closes the underlying database connection.
func (s *Storage) Close() error { return s.db.Close() }

// DB exposes the underlying database handle for ad-hoc queries.
func (s *Storage) DB() *sql.DB { return s.db }
