package engine_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"

	"github.com/andreahlert/picocrawl/internal/engine"
	"github.com/andreahlert/picocrawl/internal/fetcher"
	"github.com/andreahlert/picocrawl/internal/markdown"
	"github.com/andreahlert/picocrawl/internal/parser"
	"github.com/andreahlert/picocrawl/internal/storage"
)

func TestEngine_ResumeRun(t *testing.T) {
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	defer srv.Close()

	var mu sync.Mutex
	hits := map[string]int{}
	count := func(p string) { mu.Lock(); hits[p]++; mu.Unlock() }

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		count("/")
		_, _ = w.Write([]byte(`<html><body><a href="` + srv.URL + `/a">a</a></body></html>`))
	})
	mux.HandleFunc("/a", func(w http.ResponseWriter, r *http.Request) {
		count("/a")
		_, _ = w.Write([]byte(`<html><body>leaf</body></html>`))
	})

	st, err := storage.Open(filepath.Join(t.TempDir(), "resume.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	e := engine.New(engine.Deps{
		HTTP:     fetcher.NewHTTP(fetcher.HTTPOptions{AllowPrivateHosts: true}),
		Parser:   parser.New(),
		Markdown: markdown.New(),
		Storage:  st,
	})
	ctx := context.Background()
	runID, err := st.CreateRun(ctx, "{}")
	if err != nil {
		t.Fatal(err)
	}

	req := engine.Request{URL: srv.URL + "/", MaxDepth: 1, SameDomain: true, Cache: true}
	if err := e.RunDeepTracked(ctx, runID, req); err != nil {
		t.Fatal(err)
	}
	pending, err := st.PendingRunURLs(ctx, runID)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("pending after run = %d, want 0", len(pending))
	}
	// resume: second call finds nothing pending, does no new work
	if err := e.RunDeepTracked(ctx, runID, req); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if hits["/"] != 1 || hits["/a"] != 1 {
		t.Fatalf("URL fetched twice across resume: hits=%v", hits)
	}
}

func TestEngine_RunDeepTracked_RespectsMaxDepth(t *testing.T) {
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	defer srv.Close()

	var mu sync.Mutex
	hits := map[string]int{}
	count := func(p string) { mu.Lock(); hits[p]++; mu.Unlock() }

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		count("/")
		_, _ = w.Write([]byte(`<html><body><a href="` + srv.URL + `/a">a</a></body></html>`))
	})
	mux.HandleFunc("/a", func(w http.ResponseWriter, r *http.Request) {
		count("/a")
		_, _ = w.Write([]byte(`<html><body><a href="` + srv.URL + `/b">b</a></body></html>`))
	})
	mux.HandleFunc("/b", func(w http.ResponseWriter, r *http.Request) {
		count("/b")
		_, _ = w.Write([]byte(`<html><body>leaf</body></html>`))
	})

	st, err := storage.Open(filepath.Join(t.TempDir(), "depth.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	e := engine.New(engine.Deps{
		HTTP:     fetcher.NewHTTP(fetcher.HTTPOptions{AllowPrivateHosts: true}),
		Parser:   parser.New(),
		Markdown: markdown.New(),
		Storage:  st,
	})
	ctx := context.Background()
	runID, err := st.CreateRun(ctx, "{}")
	if err != nil {
		t.Fatal(err)
	}
	req := engine.Request{URL: srv.URL + "/", MaxDepth: 1, SameDomain: true, Cache: true}
	if err := e.RunDeepTracked(ctx, runID, req); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if hits["/"] != 1 || hits["/a"] != 1 {
		t.Fatalf("depth-1 URLs not crawled exactly once: hits=%v", hits)
	}
	if hits["/b"] != 0 {
		t.Fatalf("MaxDepth=1 must not crawl depth-2 URL /b: hits=%v", hits)
	}
}
