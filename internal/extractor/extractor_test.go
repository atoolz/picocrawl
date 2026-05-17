package extractor_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/andreahlert/picocrawl/internal/extractor"
)

type fakeLLM struct{ out string }

func (f *fakeLLM) Complete(ctx context.Context, system, user string) (string, error) {
	return f.out, nil
}

// scriptedLLM returns each queued reply in order, repeating the last one.
type scriptedLLM struct {
	replies []string
	calls   int
}

func (s *scriptedLLM) Complete(ctx context.Context, system, user string) (string, error) {
	i := s.calls
	if i >= len(s.replies) {
		i = len(s.replies) - 1
	}
	s.calls++
	return s.replies[i], nil
}

func TestExtract_RetriesOnBadOutput(t *testing.T) {
	schema := []byte(`{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}`)
	llm := &scriptedLLM{replies: []string{"not json at all", `{"name":"foo"}`}}
	e := extractor.New(llm)
	out, err := e.Extract(context.Background(), "# Foo", schema)
	if err != nil {
		t.Fatal(err)
	}
	if llm.calls != 2 {
		t.Fatalf("expected 2 LLM calls, got %d", llm.calls)
	}
	var got map[string]any
	_ = json.Unmarshal(out, &got)
	if got["name"] != "foo" {
		t.Fatalf("got=%+v", got)
	}
}

func TestExtract_FailsAfterMaxAttempts(t *testing.T) {
	schema := []byte(`{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}`)
	e := extractor.New(&fakeLLM{out: "never valid json"})
	if _, err := e.Extract(context.Background(), "# Foo", schema); err == nil {
		t.Fatal("expected error after exhausting attempts")
	}
}

func TestExtract_Product(t *testing.T) {
	schema := []byte(`{"type":"object","properties":{"name":{"type":"string"},"price":{"type":"number"}},"required":["name","price"]}`)
	e := extractor.New(&fakeLLM{out: `{"name":"foo","price":10}`})
	out, err := e.Extract(context.Background(), "# Foo\nprice: 10", schema)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	_ = json.Unmarshal(out, &got)
	if got["name"] != "foo" || got["price"].(float64) != 10 {
		t.Fatalf("got=%+v", got)
	}
}
