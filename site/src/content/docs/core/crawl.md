---
title: crawl
description: Fetch a URL and print LLM-ready Markdown.
---

`crawl` is the core command. It fetches one or many URLs, extracts the readable
content, and emits Markdown.

## Single URL

```sh
picocrawl crawl https://example.com
```

The Markdown is printed to stdout.

## Many URLs

Pass a file with one URL per line and an output directory:

```sh
picocrawl crawl -f urls.txt -o ./out
```

picocrawl writes one Markdown file per URL into `./out`. URLs are fetched
concurrently; control the parallelism with `--concurrency`.

## Flags

| Flag | Description |
|---|---|
| `-f, --file` | Read URLs from a file, one per line |
| `-o, --out` | Write one Markdown file per URL into this directory |
| `--browser` | Render JavaScript via a configured CDP browser by name |
| `--cache` | Use the on-disk cache for reads and writes |
| `--concurrency` | Number of URLs fetched in parallel |
| `--timeout` | Per-request timeout, e.g. `30s` |
| `--user-agent` | Override the User-Agent header |
| `--depth` | Follow links up to N hops (see [Deep Crawling](/picocrawl/core/deep-crawling/)) |
| `--same-domain` | During a deep crawl, stay on the start URL's domain |
| `--max-pages` | Cap the number of pages in a deep crawl (default 200) |
| `--allow-private` | Allow crawling loopback, private, and link-local hosts |

Run `picocrawl crawl --help` for the full list.

## Plain fetch vs rendered fetch

Without `--browser`, picocrawl does a plain HTTP GET. This is fast and covers
most documentation, articles, and server-rendered pages.

With `--browser <name>`, the URL is handed to a remote CDP browser that runs
JavaScript before the HTML is captured. Use this only for sites that need it.
See [Configuration](/picocrawl/config/config-file/) to register a browser.

## Private addresses

By default the fetcher refuses loopback, private, and link-local addresses.
This is a deliberate SSRF guard. To crawl a local service during development,
pass `--allow-private`. See [Security & SSRF](/picocrawl/config/security/) for
the full reasoning.
