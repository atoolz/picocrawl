package engine_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/andreahlert/picocrawl/internal/engine"
	"github.com/andreahlert/picocrawl/internal/fetcher"
	"github.com/andreahlert/picocrawl/internal/markdown"
	"github.com/andreahlert/picocrawl/internal/parser"
	"github.com/andreahlert/picocrawl/internal/storage"
)

func TestEngine_RunBatch(t *testing.T) {
	var hits int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&hits, 1)
		_, _ = w.Write([]byte("<html><body><p>x</p></body></html>"))
	}))
	defer srv.Close()
	s, _ := storage.Open(filepath.Join(t.TempDir(), "b.db"))
	defer s.Close()
	e := engine.New(engine.Deps{
		HTTP:     fetcher.NewHTTP(fetcher.HTTPOptions{AllowPrivateHosts: true}),
		Parser:   parser.New(),
		Markdown: markdown.New(),
		Storage:  s,
	})
	urls := []string{srv.URL + "/a", srv.URL + "/b", srv.URL + "/c"}
	results, err := e.RunBatch(context.Background(), urls, engine.BatchOptions{Concurrency: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 3 {
		t.Fatalf("results=%d", len(results))
	}
	if hits != 3 {
		t.Fatalf("hits=%d", hits)
	}
}
