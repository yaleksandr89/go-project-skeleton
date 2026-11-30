# Development

## Development environment

Run commands from the repository root. Track `go.mod`; add `go.sum` when actual dependencies generate it. CI checks Go 1.26 and 1.27 on Linux and Windows. Automatic toolchain switching is disabled in CI.

## Commands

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

## Files and checks

`gofmt -w example` formats source files in the `example` directory. `go mod tidy -diff` reports needed module-file changes without writing them. Review `go.mod` and `go.sum` when adding dependencies. Do not commit `.build/` or secrets. Do not upload local coverage reports to external services.

### Local coverage

```bash
# Create the report directory and measure example coverage
mkdir -p .build
go test -coverprofile=.build/coverage.out ./example
go tool cover -func=.build/coverage.out
```

## Development rules

- Use idiomatic Go, `gofmt`, explicit error handling, English identifiers and clear package names.
- Prefer the standard library; introduce dependencies and architecture only as needed.
- Write deterministic tests for normal behavior, errors and regressions.
- Update the corresponding tests when replacing the example.
