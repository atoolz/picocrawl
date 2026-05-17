package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/andreahlert/picocrawl/internal/engine"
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

func TestRunsLifecycle(t *testing.T) {
	s := openTemp(t)
	defer s.Close()
	ctx := context.Background()
	id, err := s.CreateRun(ctx, `{"foo":1}`)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.AddRunURLs(ctx, id, []string{"https://a", "https://b"}, 0); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateRunURL(ctx, id, "https://a", "done", ""); err != nil {
		t.Fatal(err)
	}
	pending, err := s.PendingRunURLs(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].URL != "https://b" {
		t.Fatalf("pending=%v", pending)
	}
	if err := s.FinishRun(ctx, id, "done"); err != nil {
		t.Fatal(err)
	}
}

func openTemp(t *testing.T) *Storage {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}
