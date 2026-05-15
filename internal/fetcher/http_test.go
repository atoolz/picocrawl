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
