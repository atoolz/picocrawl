package config

import (
	"os"
	"strings"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

func Load(path string) (*Config, error) {
	k := koanf.New(".")
	// The config file is optional: a missing path is not an error, only a
	// malformed one is. This keeps the seeded defaults in effect when no
	// config exists.
	if path != "" {
		if _, err := os.Stat(path); err == nil {
			if err := k.Load(file.Provider(path), yaml.Parser()); err != nil {
				return nil, err
			}
		}
	}
	_ = k.Load(env.Provider("PICOCRAWL_", ".", func(s string) string {
		return strings.ReplaceAll(strings.ToLower(strings.TrimPrefix(s, "PICOCRAWL_")), "_", ".")
	}), nil)
	for _, key := range k.Keys() {
		v := k.String(key)
		if strings.HasPrefix(v, "$") {
			_ = k.Set(key, os.Getenv(strings.TrimPrefix(v, "$")))
		}
	}
	// Seed defaults before unmarshalling: koanf only overwrites keys the
	// config file or env actually set, so an omitted respect_robots stays
	// true while an explicit `respect_robots: false` still wins.
	cfg := Config{
		Defaults: Defaults{RespectRobots: true},
	}
	if err := k.Unmarshal("", &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
