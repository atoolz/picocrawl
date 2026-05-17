---
title: Batch Crawling
description: Crawl many independent URLs concurrently.
---

Batch crawling fetches a list of independent URLs in parallel. Unlike a
[deep crawl](/picocrawl/core/deep-crawling/), it does not follow links; it just
processes the URLs you give it.

## From the CLI

Pass a file of URLs and an output directory:

```sh
picocrawl crawl -f urls.txt -o ./out --concurrency 8
```

`urls.txt` has one URL per line. picocrawl fetches up to `--concurrency` URLs
at once and writes one Markdown file per URL into `./out`.

## From the REST API

`POST /v1/crawl/batch` crawls many URLs in one request:

```sh
curl -X POST http://localhost:8080/v1/crawl/batch \
  -H 'Content-Type: application/json' \
  -d '{"urls": ["https://a.example", "https://b.example"], "concurrency": 8}'
```

The response is **newline-delimited JSON** (`application/x-ndjson`): one JSON
result per line, streamed as each crawl finishes. This lets a client start
processing results before the whole batch is done.

### Limits

The batch endpoint is capped to keep a single request bounded:

| Limit | Value |
|---|---|
| URLs per request | 10000 |
| Concurrency | 64 |

A request over either cap is rejected.

## Choosing a concurrency

Higher concurrency finishes faster but puts more load on the target hosts and
your network. Start around 4 to 8 and raise it only if the targets tolerate it.
The config file sets a default under `defaults.concurrency`; see
[Config File](/picocrawl/config/config-file/).
