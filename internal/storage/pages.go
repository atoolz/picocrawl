package storage

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/andreahlert/picocrawl/internal/engine"
)

// SavePage upserts a crawled page into the pages table.
// The raw HTML is stored gzip-compressed; all other fields are stored as-is.
func (s *Storage) SavePage(ctx context.Context, r *engine.Result, html []byte) error {
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, _ = zw.Write(html)
	_ = zw.Close()

	sum := sha256.Sum256(html)
	metaJSON, _ := json.Marshal(r.Meta)

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO pages(url, fetched_at, status, content_type, html, markdown, meta_json, hash)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(url) DO UPDATE SET
		  fetched_at=excluded.fetched_at,
		  status=excluded.status,
		  html=excluded.html,
		  markdown=excluded.markdown,
		  meta_json=excluded.meta_json,
		  hash=excluded.hash
	`,
		r.URL, r.FetchedAt.Unix(), r.Status, "text/html",
		buf.Bytes(), r.Markdown, string(metaJSON), hex.EncodeToString(sum[:]),
	)
	return err
}

// GetPage retrieves a previously crawled page by URL.
// Returns (nil, nil) when the URL is not found (cache miss).
func (s *Storage) GetPage(ctx context.Context, url string) (*engine.Result, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT fetched_at, status, html, markdown, meta_json
		FROM pages WHERE url = ?
	`, url)

	var fetched int64
	var status int
	var htmlGz []byte
	var md, metaJSON string

	if err := row.Scan(&fetched, &status, &htmlGz, &md, &metaJSON); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	_ = htmlGz // stored compressed; callers use Markdown; raw HTML not returned yet

	if s.cacheTTL > 0 && time.Since(time.Unix(fetched, 0)) > s.cacheTTL {
		return nil, nil
	}

	var meta engine.PageMeta
	_ = json.Unmarshal([]byte(metaJSON), &meta)

	return &engine.Result{
		URL:       url,
		Markdown:  md,
		Status:    status,
		FetchedAt: time.Unix(fetched, 0),
		Meta:      meta,
		FromCache: true,
	}, nil
}
