package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/picocrawl/picocrawl/internal/engine"
)

func TestSaveAndGetPage(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	r := &engine.Result{
		URL:       "https://example.com",
		Markdown:  "# hi",
		Status:    200,
		FetchedAt: time.Now(),
		Meta:      engine.PageMeta{Title: "hi"},
	}
	if err := s.SavePage(ctx, r, []byte("<html>hi</html>")); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetPage(ctx, "https://example.com")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Markdown != "# hi" {
		t.Fatalf("got=%+v", got)
	}
}
