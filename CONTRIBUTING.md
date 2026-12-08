# Contributing to the Numspot Packer Plugin

Thank you for your interest in contributing! This document covers how to build,
test, and submit changes to this repository.

## Code of Conduct

Contributions are governed by our
[Code of Conduct](.github/CODE_OF_CONDUCT.md). By participating, you are
expected to uphold it.

## Getting started

Requirements:

- [Packer](https://developer.hashicorp.com/packer/downloads) >= 1.7 (to use the plugin)
- [Go](https://golang.org/doc/install) >= 1.24 (to build it)

```sh
git clone https://github.com/numspot/packer-plugin-numspot.git
cd packer-plugin-numspot
go build ./...
```

## Development workflow

- `go build ./...` and `go vet ./...` — must pass cleanly.
- `go test -race ./...` — run the test suite.
- `golangci-lint run` — lint with the repository configuration (`.golangci.yml`).

## Committing and opening a pull request

1. Fork the repository (or create a branch) and open a **draft PR** early if
   the change is substantial.
2. **Conventional Commits** are enforced on every commit and on the PR title:
   `feat:`, `fix:`, `chore:`, `docs:`, `test:`, `ci:`, `refactor:`, …
   Dependency bumps are committed as `fix(deps):` (gomod) or `chore(deps):`
   (GitHub Actions).
3. Keep PRs focused; squash-merge is used on `main`.
4. The CI runs the same gates as local development: `go vet`, `go build`,
   `go test -race`, golangci-lint, govulncheck, gosec, gitleaks, and
   Conventional Commits.

Releases are managed by
[release-please](https://github.com/googleapis/release-please): a release PR
accumulates Conventional Commits, and merging it cuts the next `v*` tag, which
triggers the Release workflow.

## Reporting issues

Please search the existing issues before opening a new one. For security
vulnerabilities, do **not** open a public issue — follow
[SECURITY.md](SECURITY.md) instead.
