# Go Project Skeleton

[![Source](https://img.shields.io/badge/source-GitHub-blue?style=flat-square)](https://github.com/yaleksandr89/go-project-skeleton)
[![Go](https://img.shields.io/badge/Go-1.26%20%7C%201.27-00ADD8?style=flat-square)](https://go.dev/)
[![CI](https://github.com/yaleksandr89/go-project-skeleton/actions/workflows/ci.yml/badge.svg)](https://github.com/yaleksandr89/go-project-skeleton/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-MIT-brightgreen?style=flat-square)](../../../LICENSE)

![Go project template cover](../../assets/go-project-skeleton-readme-cover.png)

## Choose a language

| Русский | English | Español | 中文 | Français | Deutsch |
| --- | --- | --- | --- | --- | --- |
| [Русский](../../../README.md) | **English** | [Español](../es/README.md) | [中文](../zh/README.md) | [Français](../fr/README.md) | [Deutsch](../de/README.md) |

Starter code for a standalone Go project with Go Modules, tests, formatting checks and GitHub Actions. Choose the project type (HTTP, CLI or other) during development; no application entry point is supplied.

## Requirements

- Go 1.26 or 1.27; use the latest stable Go 1.27 patch for development.
- Git for repository work.
- The starter project has no external modules; no separate dependency installation is needed.

## Quick start

<!-- skeleton-only:start -->
Creating a project from this template? Follow the [step-by-step guide](getting-started.md): Local-first or GitHub-first, preview, initialization and cleanup.
<!-- skeleton-only:end -->

Clone the repository or open your existing local copy. Run commands from the root.

```bash
# Clone the repository
git clone https://github.com/yaleksandr89/go-project-skeleton.git

# Enter the project directory
cd go-project-skeleton
```

```bash
# Check the Go version
go version

# List files that need formatting
gofmt -l .

# Check module-file changes without writing
go mod tidy -diff

# Run tests
go test ./...

# Analyse code
go vet ./...

# Build packages
go build ./...
```

`gofmt -l .` must print no files.

## Example API

`example.Repeat(value, count)` repeats a string 0 to 10 times inclusive. Counts outside that range return an empty string and an error. This is a replaceable example, not project domain logic.

Run the demonstration from the repository root. The first argument is the string; the second is the repetition count.

```bash
# Repeat the string three times
go run ./examples/repeat "Hi" 3
```

```text
HiHiHi
```

```bash
# Repeat the string nine times
go run ./examples/repeat "Hi" 9
```

```text
HiHiHiHiHiHiHiHiHi
```

```bash
# Check an out-of-range count
go run ./examples/repeat "Hi" 99
```

Expected error (exit code 1):

```text
Error: count must be between 0 and 10
exit status 1
```

Without exactly two arguments, the program prints `Usage: repeat <value> <count>`. If the count is not an integer, it prints `Error: count must be an integer`. Both cases exit with code 1.

```bash
# Check the example
go test ./example -run TestRepeat -v
```

Expected result: the tests pass.

## Documentation

- [Getting started](getting-started.md)
- [Development](development.md)
- [Contributing](CONTRIBUTING.md)
- [Security policy](SECURITY.md)

## Feedback

- Reproducible bugs: [GitHub Issues](https://github.com/yaleksandr89/go-project-skeleton/issues).
- Questions and ideas: [GitHub Discussions](https://github.com/yaleksandr89/go-project-skeleton/discussions).

---

<p align="center">
  If the project was useful, star it on GitHub so other developers can find it more easily. 🤘
</p>
