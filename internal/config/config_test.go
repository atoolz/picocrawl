package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/andreahlert/picocrawl/internal/config"
)

func TestLoad_YAML(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "c.yaml")
	_ = os.WriteFile(p, []byte(`
defaults:
  timeout: 10s
browsers:
  - name: a
    cdp: http://x:9222
llms:
  - name: l
    base_url: https://api
    model: m
`), 0o644)
	cfg, err := config.Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Browsers) != 1 || cfg.Browsers[0].Name != "a" {
		t.Fatalf("browsers=%+v", cfg.Browsers)
	}
	if len(cfg.LLMs) != 1 || cfg.LLMs[0].Model != "m" {
		t.Fatalf("llms=%+v", cfg.LLMs)
	}
}
