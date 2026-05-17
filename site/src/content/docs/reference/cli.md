---
title: CLI Reference
description: Every picocrawl command and its key flags.
---

The `picocrawl` binary is a single executable with a set of subcommands. Run
`picocrawl <command> --help` for the full flag list of any command.

## Commands

| Command | Description | Key flags |
|---|---|---|
| `crawl [url]` | Fetch a URL and print LLM-ready Markdown | `-f, --file`, `-o, --out`, `--browser`, `--cache`, `--concurrency`, `--timeout`, `--user-agent`, `--depth`, `--same-domain`, `--max-pages`, `--allow-private` |
| `extract <url>` | Crawl a URL then extract structured JSON via an LLM and schema | `--schema` (required), `--llm` (default `openai`) |
| `serve` | Run the REST API server | `--bind` (default `:8080`), `--auth-token`, `--browser`, `--tls-cert`, `--tls-key` |
| `mcp` | Run the MCP server over stdio | none |
| `runs list` | List recent crawl runs | none |
| `runs resume <run-id>` | Resume a tracked run from its pending URLs | none |

## crawl

Fetches one or many URLs and emits Markdown. With `--depth N` it becomes a
tracked deep crawl, capped at 200 pages by default. See
[crawl](/picocrawl/core/crawl/) and
[Deep Crawling](/picocrawl/core/deep-crawling/).

## extract

Crawls a URL, then sends the content plus a JSON Schema to an LLM provider and
prints the structured JSON. `--schema` is required. See
[extract](/picocrawl/core/extract/).

## serve

Runs the HTTP REST server. Speaks plain HTTP unless both `--tls-cert` and
`--tls-key` are given. See [REST API](/picocrawl/server/rest-api/).

## mcp

Runs the MCP server over stdio. No flags. See
[MCP Server](/picocrawl/server/mcp/).

## runs

`runs list` shows recent tracked crawl runs. `runs resume <run-id>` continues a
run from its still-pending URLs, so an interrupted deep crawl does not start
over.

## SSRF note

The HTTP fetcher refuses loopback, private, and link-local addresses. Pass
`--allow-private` to `crawl` to crawl local services during development. See
[Security & SSRF](/picocrawl/config/security/).
