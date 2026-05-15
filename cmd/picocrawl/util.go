package main

import (
	"os"
	"path/filepath"

	"github.com/picocrawl/picocrawl/internal/config"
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
