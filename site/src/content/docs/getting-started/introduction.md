---
title: Introduction
description: What picocrawl is, what it does, and how it is built.
---

picocrawl is a single static Go binary that turns URLs into LLM-ready Markdown.
It ships three surfaces from one executable: a command-line tool, an HTTP REST
server, and an MCP stdio server.

## The idea

Crawling the web for an LLM pipeline usually means a Python environment, a
headless browser, and a stack of dependencies. picocrawl strips that down to a
single file you can copy onto any machine and run.

It does this by **not embedding the heavy parts**:

- **JavaScript rendering** is delegated to a remote Chrome DevTools Protocol
  (CDP) endpoint. There is no bundled Chromium. JS rendering is opt-in, per
  crawl, through a configured browser.
- **Structured extraction** is delegated to OpenAI-compatible HTTP providers.
  There are no embedded model weights. Point it at OpenAI, Ollama, or anything
  that speaks the same API.

What stays in the binary is the part that has to be fast and local: fetching,
HTML parsing, readability extraction, Markdown conversion, deep-crawl
orchestration, caching, and the three server surfaces.

## What you get

| Surface | Use it for |
|---|---|
| CLI | One-off crawls, scripted batch jobs, local experimentation |
| REST API | A long-running service other apps call over HTTP |
| MCP server | Exposing crawl tools to an MCP-capable LLM client |

## Design constraints

- **Single binary.** No install step beyond dropping the file somewhere on
  `PATH`. The project targets a ~15MB binary; that figure is a target, not a
  measured guarantee.
- **Safe by default.** The fetcher refuses loopback, private, and link-local
  addresses, so the REST and MCP surfaces cannot be turned into an SSRF proxy.
  `robots.txt` is respected by default.
- **Narrow surface.** picocrawl deliberately keeps the supported API to the
  CLI, REST, and MCP. It is not a Python library replacement.

Next: [install picocrawl](/picocrawl/getting-started/installation/).
