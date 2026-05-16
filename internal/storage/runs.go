package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/picocrawl/picocrawl/internal/engine"
)

func newRunID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Storage) CreateRun(ctx context.Context, configJSON string) (string, error) {
	id := newRunID()
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO runs(id, started_at, config_json, status) VALUES(?,?,?,?)`,
		id, time.Now().Unix(), configJSON, "running")
	return id, err
}

func (s *Storage) AddRunURLs(ctx context.Context, runID string, urls []string, depth int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, u := range urls {
		if _, err := tx.ExecContext(ctx,
			`INSERT OR IGNORE INTO run_urls(run_id, url, status, depth) VALUES(?,?, 'pending', ?)`,
			runID, u, depth); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Storage) UpdateRunURL(ctx context.Context, runID, url, status, errMsg string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE run_urls SET status=?, error=? WHERE run_id=? AND url=?`,
		status, errMsg, runID, url)
	return err
}

func (s *Storage) PendingRunURLs(ctx context.Context, runID string) ([]engine.RunURL, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT url, depth FROM run_urls WHERE run_id=? AND status='pending'`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []engine.RunURL
	for rows.Next() {
		var ru engine.RunURL
		if err := rows.Scan(&ru.URL, &ru.Depth); err != nil {
			return nil, err
		}
		out = append(out, ru)
	}
	return out, rows.Err()
}

func (s *Storage) FinishRun(ctx context.Context, runID, status string) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE runs SET finished_at=?, status=? WHERE id=?`,
		time.Now().Unix(), status, runID)
	return err
}
