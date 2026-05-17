---
title: REST API
description: Run picocrawl as an HTTP server and call it over REST.
---

`picocrawl serve` runs an HTTP REST server. The server is built on a
[chi](https://github.com/go-chi/chi) router.

## Starting the server

```sh
picocrawl serve --bind :8080
```

| Flag | Description |
|---|---|
| `--bind` | Address to bind. Default `:8080`. |
| `--auth-token` | Bearer token protecting the `/v1` routes |
| `--browser` | Browser config name for JS rendering |
| `--tls-cert` | TLS certificate file (enables HTTPS) |
| `--tls-key` | TLS private key file |

## Authentication

When an auth token is set, via `--auth-token` or `server.auth_token` in the
[config file](/picocrawl/config/config-file/), every `/v1` route requires:

```
Authorization: Bearer <token>
```

With no token configured, the `/v1` routes are open. `serve` prints a warning
when it binds a non-loopback address without a token.

## TLS

`serve` speaks plain HTTP unless both `--tls-cert` and `--tls-key` are given, in
which case it serves HTTPS directly. Without TLS, run it behind a
TLS-terminating proxy so the bearer token is not sent in cleartext. `serve`
warns when a token is set but TLS is not and the bind address is not loopback.

## Routes

| Method | Path | Notes |
|---|---|---|
| `GET` | `/healthz` | Liveness check, returns `200` |
| `POST` | `/v1/crawl` | Crawl a URL |
| `POST` | `/v1/crawl/batch` | Crawl many URLs, streamed |
| `GET` | `/v1/runs` | List recent tracked crawl runs |
| `GET` | `/v1/runs/{id}` | Fetch a single run by id |
| `POST` | `/v1/runs/{id}/resume` | Resume a run from its pending URLs |

### POST /v1/crawl

Body: `{"url", "browser", "depth", "same_domain", "max_pages"}`.

With `depth` 0 the response is one crawl result. With `depth` > 0 it runs a
tracked [deep crawl](/picocrawl/core/deep-crawling/) and returns
`{"run_id", "results"}`.

### POST /v1/crawl/batch

Body: `{"urls", "concurrency"}`. The response is newline-delimited JSON
(`application/x-ndjson`), one result per line. Capped at 10000 URLs and
concurrency 64. See [Batch Crawling](/picocrawl/core/batch/).

## Safety

Request bodies are bounded with a max-bytes reader. The fetcher refuses
loopback, private, and link-local targets, so the server cannot be used as an
SSRF proxy. See [Security & SSRF](/picocrawl/config/security/).
