---
title: extract
description: Crawl a URL then extract structured JSON via an LLM and a JSON Schema.
---

`extract` crawls a URL, then asks an LLM to turn the page content into
structured JSON that conforms to a JSON Schema you supply.

## Usage

```sh
picocrawl extract --schema product.json https://example.com/product
```

1. picocrawl crawls the URL (the same path as [`crawl`](/picocrawl/core/crawl/)).
2. The resulting Markdown plus your schema is sent to an LLM provider.
3. The provider returns JSON that matches the schema, printed to stdout.

## Flags

| Flag | Description |
|---|---|
| `--schema` | Path to a JSON Schema file. Required. |
| `--llm` | LLM provider name from config. Default `openai`. |

## The schema

`--schema` points at a standard JSON Schema file. It describes the shape you
want back. For a product page:

```json
{
  "type": "object",
  "properties": {
    "name":  { "type": "string" },
    "price": { "type": "number" },
    "in_stock": { "type": "boolean" }
  },
  "required": ["name", "price"]
}
```

## LLM providers

`--llm` selects a provider defined under `llms` in your
[config file](/picocrawl/config/config-file/). Providers are
OpenAI-compatible HTTP endpoints, so the same flag works for OpenAI, Ollama, or
any compatible gateway:

```yaml
llms:
  - name: ollama
    base_url: http://localhost:11434/v1
    model: llama3.2:3b
  - name: openai
    base_url: https://api.openai.com/v1
    model: gpt-4o-mini
    api_key: $OPENAI_API_KEY
```

With no `--llm`, picocrawl uses the provider named `openai`.

There are no embedded model weights in the binary. Extraction always goes out
to a provider over HTTP.
