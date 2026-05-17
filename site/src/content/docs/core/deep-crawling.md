---
title: Deep Crawling
description: Follow links across a site and track the crawl as a resumable run.
---

A deep crawl follows links out from a start URL. picocrawl tracks every deep
crawl as a **run**, so it can be listed, inspected, and resumed.

## Start a deep crawl

```sh
picocrawl crawl --depth 2 https://example.com
```

`--depth N` follows links up to N hops from the start URL. Depth 0 (the
default) crawls only the start URL.

## Staying on-domain

```sh
picocrawl crawl --depth 3 --same-domain https://example.com
```

`--same-domain` keeps the crawl on the start URL's domain. Without it, a deep
crawl can wander to any domain it finds a link to.

## Page cap

Every deep crawl is capped to keep it from running away. The default is **200
pages**:

```sh
picocrawl crawl --depth 5 --max-pages 50 https://example.com
```

Raise or lower the cap with `--max-pages`.

## Runs

A deep crawl is recorded as a run with an id, a status, and a set of pending
URLs. List recent runs:

```sh
picocrawl runs list
```

If a run stops before it finishes, resume it from its pending URLs:

```sh
picocrawl runs resume <run-id>
```

Resuming picks up the URLs that were still queued, so a crawl interrupted by a
network failure or a stopped process does not start over.

## Deep crawls on the other surfaces

Deep crawling is not CLI-only:

- **REST:** `POST /v1/crawl` with `depth` > 0 runs a tracked deep crawl and
  returns `{"run_id", "results"}`. See [REST API](/picocrawl/server/rest-api/).
- **MCP:** the `crawl_url` tool with `depth` > 0 does the same. See
  [MCP Server](/picocrawl/server/mcp/).
