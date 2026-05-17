---
title: Installation
description: Install picocrawl with go install or build it from source.
---

picocrawl is distributed as a single static binary. There is no runtime to
install alongside it. Pick whichever method below fits your setup.

## Install script (recommended)

On Linux or macOS, the install script does everything for you: it detects your
OS and architecture, downloads the matching release binary, verifies its
checksum, and installs it.

```sh
curl -fsSL https://raw.githubusercontent.com/andreahlert/picocrawl/master/install.sh | sh
```

The binary goes to `/usr/local/bin` when that directory is writable, otherwise
to `~/.local/bin`. Two environment variables tune the behavior:

| Variable | Effect |
|---|---|
| `PICOCRAWL_INSTALL_DIR` | Install to this directory instead |
| `PICOCRAWL_VERSION` | Install a specific release tag instead of the latest |

If the target directory is not on your `PATH`, the script prints a note.

## Prebuilt binary

Prefer to do it by hand, or on Windows? Download the archive for your platform
from the [releases page](https://github.com/andreahlert/picocrawl/releases):

- Linux and macOS: `picocrawl_<os>_<arch>.tar.gz`
- Windows: `picocrawl_windows_<arch>.zip`

Extract it and put the `picocrawl` binary somewhere on your `PATH`. Each
release also ships a `checksums.txt` you can verify the archive against.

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

## Homebrew

A Homebrew tap is planned. The intended form:

```sh
brew install andreahlert/tap/picocrawl   # planned
```

Until then, use the install script or a prebuilt binary.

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
