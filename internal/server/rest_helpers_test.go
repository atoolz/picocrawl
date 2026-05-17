package server_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/andreahlert/picocrawl/internal/engine"
	"github.com/andreahlert/picocrawl/internal/markdown"
	"github.com/andreahlert/picocrawl/internal/parser"
	"github.com/andreahlert/picocrawl/internal/storage"
)

type fakeFetcher struct {
	body []byte
}

func (f *fakeFetcher) Fetch(_ context.Context, url string, _ map[string]string) (engine.FetchedPage, error) {
	return engine.FetchedPage{URL: url, Status: 200, ContentType: "text/html", Body: f.body}, nil
}

func newTestEngine(t *testing.T) *engine.Engine {
	t.Helper()
	body, err := os.ReadFile("../../testdata/blog-post.html")
	if err != nil {
		t.Fatal(err)
	}
	s, err := storage.Open(filepath.Join(t.TempDir(), "srv.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return engine.New(engine.Deps{
		HTTP:     &fakeFetcher{body: body},
		Parser:   parser.New(),
		Markdown: markdown.New(),
		Storage:  s,
	})
}
