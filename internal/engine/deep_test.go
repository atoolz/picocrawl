package engine_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andreahlert/picocrawl/internal/engine"
)

func TestEngine_DeepCrawl(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><a href="/a">a</a><a href="/b">b</a></body></html>`))
	})
	mux.HandleFunc("/a", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body><a href="/c">c</a></body></html>`))
	})
	mux.HandleFunc("/b", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body>leaf</body></html>`))
	})
	mux.HandleFunc("/c", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><body>leaf</body></html>`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	e := newTestEngine(t)
	_, rs, err := e.StartDeepRun(context.Background(), engine.Request{URL: srv.URL + "/", MaxDepth: 1, SameDomain: true, Cache: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) != 3 { // root + /a + /b, not /c
		t.Fatalf("results=%d", len(rs))
	}
}
