package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/andreahlert/picocrawl/internal/engine"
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

const runInfoSelect = `SELECT r.id, r.started_at, COALESCE(r.finished_at,0), COALESCE(r.status,''),
  (SELECT COUNT(*) FROM run_urls u WHERE u.run_id=r.id AND u.status='done'),
  (SELECT COUNT(*) FROM run_urls u WHERE u.run_id=r.id)
FROM runs r`

func scanRunInfo(rows interface{ Scan(...any) error }) (engine.RunInfo, error) {
	var ri engine.RunInfo
	err := rows.Scan(&ri.ID, &ri.StartedAt, &ri.FinishedAt, &ri.Status, &ri.Done, &ri.Total)
	return ri, err
}

func (s *Storage) ListRuns(ctx context.Context) ([]engine.RunInfo, error) {
	rows, err := s.db.QueryContext(ctx, runInfoSelect+` ORDER BY r.started_at DESC LIMIT 50`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []engine.RunInfo
	for rows.Next() {
		ri, err := scanRunInfo(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ri)
	}
	return out, rows.Err()
}

func (s *Storage) GetRun(ctx context.Context, runID string) (*engine.RunInfo, error) {
	ri, err := scanRunInfo(s.db.QueryRowContext(ctx, runInfoSelect+` WHERE r.id=?`, runID))
	if err != nil {
		return nil, err
	}
	return &ri, nil
}

func (s *Storage) RunConfigJSON(ctx context.Context, runID string) (string, error) {
	var cfg string
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE(config_json,'') FROM runs WHERE id=?`, runID).Scan(&cfg)
	return cfg, err
}

func (s *Storage) RunURLsByStatus(ctx context.Context, runID, status string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT url FROM run_urls WHERE run_id=? AND status=?`, runID, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}
