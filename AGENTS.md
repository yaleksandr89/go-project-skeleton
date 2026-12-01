# Repository agent contract

## Purpose and compatibility

- Standalone Go project, initially with a replaceable sample package `example`; no application entry point is supplied at the root. The runnable demonstration in `examples/repeat` is replaceable example code. Read actual code, tests and canonical Russian docs before changing the project.
- Minimum Go 1.26 (`go 1.26.0`); CI tests Go 1.26 and 1.27 on Linux and Windows. Development target Go 1.27, latest stable patch. Verify upstream before changing the target; support floor changes need owner approval.
- Follow idiomatic Go and `gofmt`, explicit error handling, small packages, English identifiers and useful documentation. Exported identifiers use conventional Go doc comments. Prefer standard library and explicit dependencies; no speculative interfaces or framework integrations. No runtime dependencies by default. New dependencies need owner approval and evidence of necessity, source, maintenance, compatibility and security.
- Choose HTTP/CLI, storage, queues, Docker, architecture and deployment only for actual project requirements. No hypothetical abstractions.

## Checks and dependencies

- Run `gofmt -l .` (must print no files), `go mod tidy -diff`, `go test ./...`, `go vet ./...`, `go build ./...`. `go.mod` is tracked; track `go.sum` when real dependencies generate it, not an empty placeholder. Keep compatibility with the minimum version and do not silently download another toolchain in CI.
- Deterministic tests for normal behavior, errors and regressions; no production data, credentials or unexpected network calls. Local diagnostic coverage only, no Codecov, external uploads or coverage badges. Ignore `.build/` and secrets. Before writes check entrypoint, effective user, ownership and side effects; isolate synthetic fixtures. No broad chmod/chown/delete; consume full shell output before assertions with pipefail.

<!-- skeleton-only:start -->
## Template lifecycle

- `go-project-skeleton` is a GitHub template, not a published application or library. The local initializer transforms current files from an explicit allowlist. Ordinary documentation edits require no checksum updates. Reject invalid or repeated initialization, unsafe paths and links; compare the planned file contents and permissions before publishing to avoid overwriting changes made during initialization. No network, subprocesses, Git mutations or automatic self-removal. Support ZIP and Git checkout, preview/apply and explicit interactive confirmation. Report partial writes; do not claim batch atomicity. Remove initializer tooling and optional template cover through reviewed Git changes in derived projects only.
- `go test ./tools/initializer` runs initializer behavior tests; CI runs them as part of `go test ./...` and verifies the derived fixture. No additional CI job is required. No release or tag is required for template acceptance.
<!-- skeleton-only:end -->

## Documentation and Git

- Canonical RU `README.md`, `.github/CONTRIBUTING.md`, `.github/SECURITY.md`, thematic `docs/langs/ru/`; complete EN/ES/ZH/FR/DE counterparts in `docs/langs/<lang>/`. Keep examples, warnings and links consistent. Source/Go/CI/license badges; no package registry badges. Light README cover and separate dark Social preview require owner approval. Centered final star CTA with 🤘 only.
- Read before write; exact scope, focused risk triage, meaningful tests and full diff review. Run `git diff --check` before acceptance. Do not claim unexecuted checks passed. Stop only the dependent part for new product, dependency or security decisions.
- Remote READ_ONLY_FOR_AI: no commit, push, PR creation/merge, settings mutations, tags, releases, publication, gh, reset, restore, clean, stash, rebase, force or deletion without separate owner authorization. Owner uses signed commits, merge commits and protected default branch; verify relevant CI on exact merged SHA. No production operations.
