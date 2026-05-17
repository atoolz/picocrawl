---
title: Security & SSRF
description: How picocrawl defends its network surfaces against SSRF.
---

picocrawl exposes network surfaces (the REST server, the MCP server) that take
a URL from a caller and fetch it. Without care, that is a textbook
**Server-Side Request Forgery (SSRF)** primitive. picocrawl is built to refuse
that abuse by default.

## The threat

If a server fetches any URL a caller hands it, the caller can aim it at
internal targets: `http://localhost:...`, private RFC 1918 ranges, link-local
addresses, or a cloud metadata endpoint. The server becomes a proxy into the
network it runs on.

## The HTTP fetcher guard

The plain HTTP fetcher resolves the target hostname and validates the resolved
IP **before dialing**. It refuses:

- loopback addresses
- private (RFC 1918) addresses
- link-local addresses

picocrawl dials the validated IP directly. That closes two common bypasses: a
DNS name that resolves to a private IP (DNS rebinding) and an HTTP redirect
that points at a private target after the first check.

To crawl a local service during development, pass `--allow-private` to `crawl`.
This flag is opt-in and never the default.

## The CDP fetcher guard

A remote CDP browser does its own DNS resolution and follows its own redirects,
so screening only the initial URL is not enough. The CDP fetcher enables the
Fetch domain and **re-screens every paused request**: the initial navigation,
every redirect hop, and every subresource. A request to a blocked host fails.
A blocked subresource does not abort the page render.

The host screener caches the DNS result per host, so a page with many
subresources on the same host does not trigger a lookup per request.

## Server authentication

The REST server's `/v1` routes are protected by a bearer token when one is set
(`--auth-token` or `server.auth_token`). With no token, the routes are open and
`serve` prints a warning when it binds a non-loopback address. See
[REST API](/picocrawl/server/rest-api/).

## TLS

Without TLS, a bearer token travels in cleartext. Either pass `--tls-cert` and
`--tls-key` to serve HTTPS directly, or run `serve` behind a TLS-terminating
proxy. `serve` warns when a token is set but TLS is not on a non-loopback bind.

## robots.txt

`respect_robots` defaults to `true`. robots matching uses the active user
agent, not only the wildcard group. Set it to `false` only for hosts you own.
