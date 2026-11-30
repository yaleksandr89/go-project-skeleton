# Getting started

<!-- skeleton-only:start -->
## Creating a project

> [!IMPORTANT]
> Keep this guide outside the new copy or open it in the source repository: initialization changes the local guide. Choose one creation scenario and one initialization mode. Stop on errors. Verify the remote before pushing; the Git and GitHub default branch must match `--branch`. Git and cleanup commands use Bash (Git Bash on Windows).

## Local-first

Local-first: download the [master ZIP](https://github.com/yaleksandr89/go-project-skeleton/archive/refs/heads/master.zip), extract it into a new `my-project` directory. Do not use Fork. Start an independent history; staging the original files allows you to review changes.

```bash
cd my-project &&
git init -b master &&
git add -- .
```

## GitHub-first

GitHub-first: open [Use this template](https://github.com/yaleksandr89/go-project-skeleton/generate), choose Create a new repository, select the owner, `my-project`, visibility and turn off Include all branches. Clone the new repository; the working tree must be clean and the branch master.

```bash
git clone -o github git@github.com:example-owner/my-project.git &&
cd my-project &&
git status &&
git branch --show-current
```

```bash
git switch -c chore/initialize-project
```

## Initialization

Run from the root of the new copy. Required options: `--repo` (repository name) and `--description` (single-line English description). Optional: `--owner` (default `yaleksandr89`), `--display` (display name), `--branch` (default `master`). The module path is derived from owner/repo. Names use a safe subset of GitHub and Go names; `--help` gives the exact restrictions. The initializer does not invoke Git, external programs or the network.

### Preview and apply

```bash
go run ./tools/initializer --help

go run ./tools/initializer \
  --owner=example-owner \
  --repo=my-project \
  --description="My Go project."

go run ./tools/initializer \
  --owner=example-owner \
  --repo=my-project \
  --description="My Go project." \
  --apply
```

Interactive mode instead of command-line options: writes occur only after `yes`.

```bash
go run ./tools/initializer
```

## After initialization

> [!WARNING]
> After `Initialization applied.`, review the diff. Identifiers have been replaced and template cover links, if present, removed from README files. If a partial write fails, inspect the reported changed files; do not retry over a partial result. Remove files only in the derived project. When changing owners, review license attribution and funding.

```bash
git diff --stat
git diff --check
git diff
```

### Removing template-only files

Local-first with original files staged and no first commit:

```bash
git rm --cached -- tools/initializer/main.go tools/initializer/initializer.go \
  tools/initializer/initializer_test.go tools/initialization-map.json &&
rm -- tools/initializer/main.go tools/initializer/initializer.go \
  tools/initializer/initializer_test.go tools/initialization-map.json &&
git rm --cached --ignore-unmatch -- docs/assets/go-project-skeleton-readme-cover.png &&
if [ -f docs/assets/go-project-skeleton-readme-cover.png ]; then
  rm -- docs/assets/go-project-skeleton-readme-cover.png
fi
```

GitHub-first with an existing initial commit:

```bash
git rm -- tools/initializer/main.go tools/initializer/initializer.go \
  tools/initializer/initializer_test.go tools/initialization-map.json &&
git rm --ignore-unmatch -- docs/assets/go-project-skeleton-readme-cover.png
```

Replace the example with domain logic and update tests, metadata, documentation and covers for the project. Run the checks in Development.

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

```bash
git add -u
git diff --cached --stat
git diff --cached --check
git diff --cached
```

## First commit and push

Local-first: create an empty GitHub repository without README, LICENSE or .gitignore. Configure available General, Actions and Security settings before pushing; then connect the verified remote.

```bash
git commit -S -m "feat: инициализировать Go-проект"
git remote add github git@github.com:example-owner/my-project.git
git remote -v
```

```bash
git push -u github master
```

GitHub-first: the remote exists; push the branch, open a PR to master, wait for CI and merge. Do not rewrite the initial GitHub commit.

```bash
git commit -S -m "feat: инициализировать Go-проект"
git remote -v
```

```bash
git push -u github chore/initialize-project
```
<!-- skeleton-only:end -->

Clone the repository or open an existing local copy. Install Go, choose the purpose, entry point and domain logic. Run the checks in [Development](development.md).

## GitHub settings and first CI

GitHub Template Repository copies files, not settings, Secrets or Variables. Configure General, Actions and Advanced Security before the first push; add Rulesets after the first successful CI when check names are known. Available settings depend on visibility, plan and permissions.

Settings use English GitHub UI labels. In Actions select the actual owner; for the tag ruleset use Add target → Include by pattern → `v*`.

### General

| Setting | Value |
| --- | --- |
| Issues | ON |
| Discussions | ON |
| Sponsorships | ON (when funding is configured) |
| Preserve this repository | ON |
| Enable release immutability | ON |
| Wikis | OFF |
| Projects | OFF |
| Allow merge commits | ON |
| Automatically delete head branches | ON |
| Allow squash merging | OFF |
| Allow rebase merging | OFF |
| Allow auto-merge | OFF |
| Template repository | ON (template only), OFF (derived project) |
| Topics | Project-specific |
| Social preview | Project-specific |

### Actions → General

| Setting | Value |
| --- | --- |
| Allow OWNER, and select non-OWNER, actions and reusable workflows | ON |
| Allow actions created by GitHub | OFF |
| Allow actions by Marketplace verified creators | OFF |
| Require actions to be pinned to a full-length commit SHA | ON |
| Check, workflow run, status, artifact and log retention | 90 days |
| Require approval for all external contributors | ON |
| Read repository contents and packages permissions | ON |
| Allow GitHub Actions to create and approve pull requests | OFF |

Allow or block specified actions and reusable workflows:

```text
actions/checkout@*,
actions/setup-go@*
```

### Rulesets

| Setting | Protect master | Protect release tags (if used) |
| --- | --- | --- |
| Enforcement status | Active | Active |
| Bypass list | Empty | Empty |
| Target | Default branch | `v*` |
| Restrict creations | OFF | OFF |
| Restrict updates | OFF | ON |
| Restrict deletions | ON | ON |
| Block force pushes | ON | ON |
| Require signed commits | ON | — |
| Require a pull request before merging | ON | — |
| Required approvals (solo maintainer) | 0 | — |
| Allowed merge methods | Merge | — |
| Require status checks to pass | Actual successful checks | — |
| Require branches to be up to date before merging | ON | — |
| Require extra approval for unattributed changes | OFF | — |
| Require linear history | OFF | — |
| Require merge queue | OFF | — |
| Require review from Code Owners | OFF | — |

```text
ubuntu-latest / Go 1.26.x / Quality checks
ubuntu-latest / Go 1.27.x / Quality checks
windows-latest / Go 1.26.x / Quality checks
windows-latest / Go 1.27.x / Quality checks
```

### Advanced Security

| Setting | Value |
| --- | --- |
| Private vulnerability reporting | ON |
| Dependency graph | ON |
| Dependabot alerts | ON |
| Secret Protection | ON |
| Push protection | ON |
| Automatic dependency submission | Disabled |
| Dependabot security updates | OFF |
| Grouped security updates | OFF |
| Malware alerts | OFF |
| AI Scan for repositories | OFF |
| AI Scan for pull requests | OFF |
| Scan for AI applications | OFF |
| Copilot Autofix | OFF |
| Agentic autofix | OFF |
| CodeQL analysis | Not configured |
| Dependabot version updates | Not configured |
| Check runs failure threshold | High or higher / Only errors |

Use Actions → CI → Run workflow to run checks manually. Verify PR and master CI. Expect four quality checks: two Go versions on two operating systems. Do not require nonexistent checks. Do not tag or release temporary smoke projects. A real release requires a separate owner decision.
