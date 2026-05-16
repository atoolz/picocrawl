package fetcher

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPFetcher_OK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html><body>hi</body></html>"))
	}))
	defer srv.Close()

	f := NewHTTP(HTTPOptions{UserAgent: "picocrawl-test"})
	page, err := f.Fetch(context.Background(), srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if page.Status != 200 {
		t.Fatalf("want 200, got %d", page.Status)
	}
	if string(page.Body) == "" {
		t.Fatal("empty body")
	}
}

func TestHTTPFetcher_BodySizeCap(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(make([]byte, 2048))
	}))
	defer srv.Close()

	f := NewHTTP(HTTPOptions{MaxBodyBytes: 1024})
	if _, err := f.Fetch(context.Background(), srv.URL, nil); err == nil {
		t.Fatal("expected error for oversized body")
	}

	f = NewHTTP(HTTPOptions{MaxBodyBytes: 4096})
	if _, err := f.Fetch(context.Background(), srv.URL, nil); err != nil {
		t.Fatalf("body within cap should succeed: %v", err)
	}
}

func TestHTTPFetcher_RespectsUserAgent(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("User-Agent")
	}))
	defer srv.Close()

	f := NewHTTP(HTTPOptions{UserAgent: "pico/1.0"})
	_, _ = f.Fetch(context.Background(), srv.URL, nil)
	if got != "pico/1.0" {
		t.Fatalf("ua=%q", got)
	}
}

func TestHTTPFetcher_UARotation(t *testing.T) {
	seen := map[string]bool{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen[r.Header.Get("User-Agent")] = true
	}))
	defer srv.Close()
	f := NewHTTP(HTTPOptions{UserAgents: []string{"a/1", "b/2", "c/3"}})
	ctx := context.Background()
	for i := 0; i < 9; i++ {
		_, _ = f.Fetch(ctx, srv.URL, nil)
	}
	if len(seen) < 2 {
		t.Fatalf("expected rotation, seen=%v", seen)
	}
}
