---
title: Quick Start
description: Run your first crawl, batch job, and server in under a minute.
---

This page walks the common picocrawl workflows. Each block is a complete,
runnable command.

## Crawl one URL

```sh
picocrawl crawl https://example.com
```

The page is fetched, parsed, and printed as Markdown to stdout. Redirect it to
a file or pipe it straight into another tool.

## Crawl many URLs from a file

```sh
picocrawl crawl -f urls.txt -o ./out
```

`urls.txt` holds one URL per line. picocrawl writes one Markdown file per URL
into `./out`.

## Render JavaScript

```sh
picocrawl crawl --browser local-chrome https://example.com
```

`local-chrome` is a browser name from your [config file](/picocrawl/config/config-file/).
Without `--browser`, picocrawl does a plain HTTP fetch and never runs
JavaScript.

## Follow links (deep crawl)

```sh
picocrawl crawl --depth 2 --same-domain https://example.com
```

This follows links two hops deep, staying on the same domain. Deep crawls are
[tracked as runs](/picocrawl/core/deep-crawling/) and capped at 200 pages by
default.

## Extract structured JSON

```sh
picocrawl extract --schema product.json https://example.com/product
```

picocrawl crawls the URL, then asks an LLM to fill the JSON Schema in
`product.json`. See [extract](/picocrawl/core/extract/).

## Run the REST API

```sh
picocrawl serve --bind :8080
```

Starts the [HTTP server](/picocrawl/server/rest-api/). Add `--auth-token` to
protect the `/v1` routes.

## Run the MCP server

```sh
picocrawl mcp
```

Speaks [MCP over stdio](/picocrawl/server/mcp/) for an MCP-capable LLM client.
