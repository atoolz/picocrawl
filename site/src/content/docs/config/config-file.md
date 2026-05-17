---
title: Config File
description: The optional YAML config file and environment overrides.
---

picocrawl reads an optional YAML config file. If the file is absent, picocrawl
runs with built-in defaults; a missing config file is not an error.

## Location

The default path is `~/.config/picocrawl/config.yaml`. Override it with the
`PICOCRAWL_CONFIG` environment variable.

## Full example

```yaml
defaults:
  user_agent: "picocrawl/0.x (+https://github.com/andreahlert/picocrawl)"
  timeout: 30s
  concurrency: 4
  cache: true
  respect_robots: true

browsers:
  - name: local-chrome
    cdp: http://localhost:9222
  - name: browserless
    cdp: wss://chrome.browserless.io
    api_key: $BROWSERLESS_TOKEN

llms:
  - name: ollama
    base_url: http://localhost:11434/v1
    model: llama3.2:3b
  - name: openai
    base_url: https://api.openai.com/v1
    model: gpt-4o-mini
    api_key: $OPENAI_API_KEY

storage:
  path: ~/.picocrawl/picocrawl.db
  cache_ttl: 24h
  max_size_mb: 500

server:
  bind: ":8080"
  auth_token: $PICOCRAWL_TOKEN
  tls_cert: /etc/picocrawl/cert.pem
  tls_key: /etc/picocrawl/key.pem
```

## Sections

### defaults

Crawl behavior applied unless a flag overrides it. `respect_robots` defaults to
`true`; set it to `false` only for hosts you own.

### browsers

Named CDP endpoints for JavaScript rendering. Reference one by name with
`--browser` on `crawl` or in a REST/MCP request.

### llms

Named OpenAI-compatible providers for [`extract`](/picocrawl/core/extract/).
Reference one by name with `--llm`.

### storage

The SQLite cache database location and limits. See
[Caching](/picocrawl/core/caching/).

### server

Defaults for [`serve`](/picocrawl/server/rest-api/): bind address, auth token,
and TLS certificate paths.

## Secrets and environment overrides

Any value written as `$NAME` is resolved from the environment at load time, so
secrets stay out of the file. Settings can also be overridden directly with
`PICOCRAWL_`-prefixed environment variables, for example `PICOCRAWL_SERVER_BIND`.
