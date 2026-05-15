# Contributing to picocrawl

Thanks for helping out. picocrawl is a single static Go binary with no heavy
runtime dependencies, and contributions should keep it that way.

## Build and test

```sh
make build        # build bin/picocrawl
go test ./...     # run the full test suite
make lint         # go vet
```

A Go 1.26+ toolchain is required (see `go.mod`).

## Test-driven development

This project is built test-first. Write a failing test before the
implementation, then make it pass. New behavior should arrive with tests in the
same change. `go test ./...` must stay green.

## Code layout

```
cmd/picocrawl    CLI surfaces: root, crawl, extract, serve, mcp, runs
internal/engine  single orchestrator used by every surface (CLI, REST, MCP)
internal/fetcher HTTP and CDP fetchers
internal/parser  readability + metadata extraction
internal/markdown HTML to Markdown conversion
internal/extractor JSON-Schema-validated LLM extraction
internal/llm     OpenAI-compatible chat client
internal/storage SQLite persistence (pages, runs, run_urls, extractions)
internal/config  YAML + env configuration loader
internal/server  REST and MCP wrappers around the engine
```

Each `internal/*` package has a single responsibility. New surfaces go through
`internal/engine` rather than re-implementing the crawl pipeline.

## Commit messages

Use [Conventional Commits](https://www.conventionalcommits.org/), matching the
existing git history: `feat(scope):`, `fix(scope):`, `docs:`, `chore:`. Keep the
subject line short and imperative, for example:

```
feat(fetcher): UA rotation, per-host rate limit, robots.txt
fix(parser): handle empty body
docs: README, LICENSE, CONTRIBUTING
```

## Dependencies

picocrawl is a zero-(heavy-)dependency Go binary. There is no embedded Chromium
and no embedded model weights: JavaScript rendering goes to a remote CDP
endpoint, and structured extraction goes to an OpenAI-compatible provider.
Avoid pulling in dependencies that break the single-static-binary promise.
