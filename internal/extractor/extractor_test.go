package extractor_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/picocrawl/picocrawl/internal/extractor"
)

type fakeLLM struct{ out string }

func (f *fakeLLM) Complete(ctx context.Context, system, user string) (string, error) {
	return f.out, nil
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
