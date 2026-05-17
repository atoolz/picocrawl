package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/picocrawl/picocrawl/internal/config"
	"github.com/picocrawl/picocrawl/internal/fetcher"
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
		return &config.Config{}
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
