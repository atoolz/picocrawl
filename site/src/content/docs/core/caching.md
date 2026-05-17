---
title: Caching
description: How picocrawl caches crawl results on disk.
---

picocrawl can cache crawl results in a local SQLite database so a repeated
crawl of the same URL returns instantly instead of hitting the network again.

## Enabling the cache

The cache is controlled by `defaults.cache` in the
[config file](/picocrawl/config/config-file/) and by the `--cache` flag on
`crawl`. When enabled, a crawl first checks the cache; on a miss it fetches,
then stores the result.

## Storage

The cache lives in a SQLite database. Its location and limits are configured
under `storage`:

```yaml
storage:
  path: ~/.picocrawl/picocrawl.db
  cache_ttl: 24h
  max_size_mb: 500
```

| Key | Meaning |
|---|---|
| `path` | Where the SQLite database file lives |
| `cache_ttl` | How long a cached entry stays fresh |
| `max_size_mb` | Soft cap on the database size |

## TTL

`cache_ttl` sets how long a cached crawl is considered fresh. A read of an entry
older than the TTL is treated as a miss, so the URL is re-fetched. The default
is `24h`.

## Size cap

When the database grows past `max_size_mb`, picocrawl prunes the oldest entries
to bring it back under the cap. Pruning deletes in batches sized from the
average row size, so a large overshoot clears in one or two passes rather than
one row at a time.

## SQLite settings

The database opens in WAL mode with a busy timeout, so concurrent batch writes
do not hit "database is locked" errors. Open connections are capped at one to
serialize writes, which keeps the single-file database consistent under
concurrency.

## Cached reads over MCP

The MCP `get_cached` tool returns the cached Markdown for a URL if one is
present, without ever touching the network. See [MCP Server](/picocrawl/server/mcp/).
