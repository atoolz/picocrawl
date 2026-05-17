package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/andreahlert/picocrawl/internal/config"
	"github.com/andreahlert/picocrawl/internal/fetcher"
	"github.com/andreahlert/picocrawl/internal/storage"
)

func configPath() string {
	if p := os.Getenv("PICOCRAWL_CONFIG"); p != "" {
		return p
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "picocrawl", "config.yaml")
}

func loadConfigOrEmpty() *config.Config {
	cfg, err := config.Load(configPath())
	if err != nil || cfg == nil {
		// A malformed config falls back to seeded defaults rather than a
		// bare zero value, so respect_robots stays true.
		cfg, _ = config.Load("")
	}
	return cfg
}

// httpOptions builds fetcher options from the config defaults block. Without
// this, the defaults section (user_agent, timeout, respect_robots) is parsed
// but never applied to the fetcher.
func httpOptions(cfg *config.Config, allowPrivate bool) fetcher.HTTPOptions {
	d := cfg.Defaults
	return fetcher.HTTPOptions{
		UserAgent:         d.UserAgent,
		Timeout:           d.Timeout,
		RespectRobots:     d.RespectRobots,
		AllowPrivateHosts: allowPrivate,
	}
}

// expandHome resolves a leading ~ in a path to the user's home directory.
func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, strings.TrimPrefix(strings.TrimPrefix(p, "~"), "/"))
		}
	}
	return p
}

// dbPath returns the SQLite path: storage.path from config when set,
// otherwise ~/.picocrawl/picocrawl.db.
func dbPath(cfg *config.Config) string {
	if p := cfg.Storage.Path; p != "" {
		return expandHome(p)
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".picocrawl", "picocrawl.db")
}

// openStorage opens the SQLite store at the configured path, applies the
// cache TTL, and prunes to the configured size budget.
func openStorage(cfg *config.Config) (*storage.Storage, error) {
	path := dbPath(cfg)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	st, err := storage.Open(path)
	if err != nil {
		return nil, err
	}
	st.SetCacheTTL(cfg.Storage.CacheTTL)
	if err := st.PruneToSize(context.Background(), cfg.Storage.MaxSizeMB); err != nil {
		st.Close()
		return nil, err
	}
	return st, nil
}

// isLoopbackBind reports whether a serve bind address is loopback-only.
// A public bind with no auth token warrants a warning.
func isLoopbackBind(bind string) bool {
	host := bind
	if i := strings.LastIndex(bind, ":"); i >= 0 {
		host = bind[:i]
	}
	host = strings.Trim(host, "[]")
	switch host {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}
