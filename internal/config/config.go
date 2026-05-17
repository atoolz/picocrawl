package config

import "time"

type Config struct {
	Defaults Defaults  `koanf:"defaults"`
	Browsers []Browser `koanf:"browsers"`
	LLMs     []LLM     `koanf:"llms"`
	Storage  Storage   `koanf:"storage"`
	Server   Server    `koanf:"server"`
}

type Defaults struct {
	UserAgent     string        `koanf:"user_agent"`
	Timeout       time.Duration `koanf:"timeout"`
	Concurrency   int           `koanf:"concurrency"`
	Cache         bool          `koanf:"cache"`
	RespectRobots bool          `koanf:"respect_robots"`
}

type Browser struct {
	Name   string `koanf:"name"`
	CDP    string `koanf:"cdp"`
	APIKey string `koanf:"api_key"`
}

type LLM struct {
	Name    string `koanf:"name"`
	BaseURL string `koanf:"base_url"`
	Model   string `koanf:"model"`
	APIKey  string `koanf:"api_key"`
}

type Storage struct {
	Path      string        `koanf:"path"`
	CacheTTL  time.Duration `koanf:"cache_ttl"`
	MaxSizeMB int           `koanf:"max_size_mb"`
}

type Server struct {
	Bind      string `koanf:"bind"`
	AuthToken string `koanf:"auth_token"`
	TLSCert   string `koanf:"tls_cert"`
	TLSKey    string `koanf:"tls_key"`
}
