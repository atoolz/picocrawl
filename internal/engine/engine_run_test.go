package engine_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/andreahlert/picocrawl/internal/engine"
	"github.com/andreahlert/picocrawl/internal/fetcher"
	"github.com/andreahlert/picocrawl/internal/markdown"
	"github.com/andreahlert/picocrawl/internal/parser"
	"github.com/andreahlert/picocrawl/internal/storage"
)

func TestEngine_Run_HTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`<html><head><title>x</title></head><body><p>hi</p></body></html>`))
	}))
	defer srv.Close()

	s, _ := storage.Open(filepath.Join(t.TempDir(), "e.db"))
	defer s.Close()
	e := engine.New(engine.Deps{
		HTTP:     fetcher.NewHTTP(fetcher.HTTPOptions{AllowPrivateHosts: true}),
		Parser:   parser.New(),
		Markdown: markdown.New(),
		Storage:  s,
	})
	res, err := e.Run(context.Background(), engine.Request{URL: srv.URL, Cache: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.Markdown == "" {
		t.Fatal("no markdown")
	}
	if res.Meta.Title != "x" {
		t.Fatalf("title=%q", res.Meta.Title)
	}
}
