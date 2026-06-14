---
title: "Installation"
description: "Get the douyin binary."
weight: 20
---

## Homebrew

```bash
brew install tamnd/tap/douyin
```

## Pre-built binaries

Download the archive for your platform from
[Releases](https://github.com/tamnd/douyin-cli/releases), extract it, and place
`douyin` on your `$PATH`. Each release carries archives for Linux, macOS,
Windows, and FreeBSD across amd64 and arm64, with a signed `checksums.txt` you
can verify with keyless [cosign](https://docs.sigstore.dev/).

## Go

```bash
go install github.com/tamnd/douyin-cli/cmd/douyin@latest
```

That puts `douyin` in `$(go env GOPATH)/bin`, which is `~/go/bin` unless you
moved it. Make sure that directory is on your `$PATH`.

## Docker

```bash
docker run --rm ghcr.io/tamnd/douyin:latest hot
```

## Linux packages

`deb`, `rpm`, and `apk` packages are available on the
[Releases](https://github.com/tamnd/douyin-cli/releases) page.

## Shell completion

```bash
douyin completion bash    # or zsh, fish, powershell
```

Run `douyin completion <shell> --help` for where to install the script.

## Checking the install

```bash
douyin version
```

prints the version and exits.
