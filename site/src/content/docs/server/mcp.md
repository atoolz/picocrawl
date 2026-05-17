---
title: MCP Server
description: Expose picocrawl crawl tools to an MCP-capable LLM client.
---

picocrawl can run as a [Model Context Protocol](https://modelcontextprotocol.io)
server over stdio, exposing its crawl features as tools an LLM client can call.

## Starting the server

```sh
picocrawl mcp
```

The server speaks MCP over stdin/stdout. It takes no flags. Point your
MCP-capable client at the `picocrawl mcp` command.

## Tools

The server exposes three tools.

### crawl_url

Fetch a URL and return LLM-ready Markdown.

| Parameter | Required | Description |
|---|---|---|
| `url` | yes | The URL to crawl |
| `browser` | no | Browser config name for JS rendering |
| `depth` | no | Follow links up to N hops |

With `depth` > 0 it runs a tracked [deep crawl](/picocrawl/core/deep-crawling/)
and returns `{"run_id", "results"}`.

### get_cached

Return cached Markdown for a URL if one is present, without touching the
network.

| Parameter | Required | Description |
|---|---|---|
| `url` | yes | The URL to look up in the cache |

See [Caching](/picocrawl/core/caching/) for how entries get into the cache.

### list_runs

List recent tracked crawl runs, newest first. No parameters.

## Example client config

For an MCP client that launches servers by command:

```json
{
  "mcpServers": {
    "picocrawl": {
      "command": "picocrawl",
      "args": ["mcp"]
    }
  }
}
```

The same SSRF guard applies here: the fetcher refuses loopback, private, and
link-local targets. See [Security & SSRF](/picocrawl/config/security/).
