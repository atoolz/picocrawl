package engine_test

import (
	"path/filepath"
	"testing"

	"github.com/andreahlert/picocrawl/internal/engine"
	"github.com/andreahlert/picocrawl/internal/fetcher"
	"github.com/andreahlert/picocrawl/internal/markdown"
	"github.com/andreahlert/picocrawl/internal/parser"
	"github.com/andreahlert/picocrawl/internal/storage"
)

func newTestEngine(t *testing.T) *engine.Engine {
	t.Helper()
	s, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("storage.Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return engine.New(engine.Deps{
		HTTP:     fetcher.NewHTTP(fetcher.HTTPOptions{AllowPrivateHosts: true}),
		Parser:   parser.New(),
		Markdown: markdown.New(),
		Storage:  s,
	})
}
