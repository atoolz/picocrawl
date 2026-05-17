---
title: Installation
description: Install picocrawl with go install or build it from source.
---

picocrawl is distributed as a single static binary. There is no runtime to
install alongside it.

## Go install

If you have Go 1.26 or newer:

```sh
go install github.com/andreahlert/picocrawl/cmd/picocrawl@latest
```

This builds and places the `picocrawl` binary in `$(go env GOPATH)/bin`. Make
sure that directory is on your `PATH`.

## Build from source

```sh
git clone https://github.com/andreahlert/picocrawl
cd picocrawl
make build
```

`make build` produces the binary at `bin/picocrawl`.

## Homebrew / Scoop

Package-manager installs land with the first tagged release. The intended form:

```sh
brew install andreahlert/tap/picocrawl   # planned
```

Until then, use `go install` or a source build.

## Verify

```sh
picocrawl --help
picocrawl crawl https://example.com
```

The first command lists the available subcommands; the second prints the
example page as Markdown to stdout.

## Optional: a CDP browser

picocrawl renders JavaScript only when you point it at a remote Chrome
DevTools Protocol endpoint. That is optional and only needed for JS-heavy
sites. See [Configuration](/picocrawl/config/config-file/) for how to register
a browser, and [crawl](/picocrawl/core/crawl/) for the `--browser` flag.
