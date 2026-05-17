---
title: Architecture
description: How picocrawl is put together internally.
---

picocrawl is one Go binary. Internally it is a small set of focused packages
behind a shared engine, with three thin command surfaces on top.

## The shape

```text
            CLI            REST            MCP
             \              |              /
              \             |             /
               +--------- engine ---------+
                            |
        +--------+----------+----------+--------+
        |        |          |          |        |
     fetcher   parser    markdown    storage   runs
```

The three surfaces (CLI, REST, MCP) all call the same **engine**. They differ
only in how they take a request and return a result; the crawl logic is shared.

## Packages

| Package | Responsibility |
|---|---|
| `engine` | Orchestrates a crawl: fetch, parse, convert, cache, deep-crawl, runs |
| `fetcher` | Retrieves a URL, plain HTTP or via a remote CDP browser |
| `parser` | Extracts the readable content from raw HTML |
| `markdown` | Converts parsed content to Markdown |
| `storage` | SQLite-backed cache and run tracking |
| `server` | The chi REST router and the MCP stdio server |

## The fetcher

Two implementations behind one interface:

- **HTTP fetcher.** A plain GET. Resolves and validates the target IP before
  dialing, dials the validated IP directly. This is the SSRF guard described in
  [Security & SSRF](/picocrawl/config/security/).
- **CDP fetcher.** Hands the URL to a remote Chrome DevTools Protocol browser
  for JavaScript rendering. Enables the Fetch domain and re-screens every
  request hop. There is no embedded browser; the CDP endpoint is remote.

## The engine

The engine owns the crawl lifecycle. For a single URL it fetches, parses,
converts, and optionally caches. For a deep crawl it maintains a queue, follows
links, applies the same-domain and page-cap limits, and records the work as a
**run**.

The deep-crawl loop checks context cancellation each iteration and caps queue
growth, so a hub page with thousands of links cannot balloon the in-memory
queue.

## Storage

A single SQLite database holds the cache and the run records. It opens in WAL
mode with a busy timeout and caps open connections at one, so concurrent batch
writes serialize cleanly instead of failing with lock errors. See
[Caching](/picocrawl/core/caching/).

## Delegated work

Two heavy concerns are deliberately kept out of the binary:

- **JavaScript rendering** goes to a remote CDP endpoint.
- **Structured extraction** goes to OpenAI-compatible HTTP providers.

This is what keeps the binary small and dependency-free.
