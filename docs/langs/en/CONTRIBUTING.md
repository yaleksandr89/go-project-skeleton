# Contributing

## Choose a language

| Русский | English | Español | 中文 | Français | Deutsch |
| --- | --- | --- | --- | --- | --- |
| [Русский](https://github.com/yaleksandr89/go-project-skeleton/blob/master/.github/CONTRIBUTING.md) | **English** | [Español](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/es/CONTRIBUTING.md) | [中文](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/zh/CONTRIBUTING.md) | [Français](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/fr/CONTRIBUTING.md) | [Deutsch](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/de/CONTRIBUTING.md) |

Report bugs in [Issues](https://github.com/yaleksandr89/go-project-skeleton/issues); for vulnerabilities follow the [security policy](https://github.com/yaleksandr89/go-project-skeleton/security/policy).

## Before opening a PR

- Discuss substantial API, compatibility, dependency and security changes before implementation.
- Create a task branch and use signed Conventional Commits with Russian descriptions.
- Review the full diff, run the checks below and report actual results and limitations.
- Sync all six locales; use synthetic data only.
- Do not disclose secrets or vulnerability details in public issues.

See [Development](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/en/development.md) for commands and coding requirements.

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

# Check for whitespace errors
git diff --check
```

`gofmt -l .` must print no files.
