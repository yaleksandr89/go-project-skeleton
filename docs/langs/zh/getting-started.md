# 开始使用

<!-- skeleton-only:start -->
## 创建项目

> [!IMPORTANT]
> 将本指南保存在新副本之外或在源仓库中打开：初始化会修改本地指南。选择一种创建方式和一种初始化模式。出现错误时停止。推送前确认 remote；Git 和 GitHub 默认分支必须与 `--branch` 一致。Git 和清理命令使用 Bash（Windows 使用 Git Bash）。

## Local-first

Local-first：下载 [master ZIP](https://github.com/yaleksandr89/go-project-skeleton/archive/refs/heads/master.zip)，解压到新目录 `my-project`。不要使用 Fork。建立独立历史；将原始文件加入索引以便比较更改。

```bash
cd my-project &&
git init -b master &&
git add -- .
```

## GitHub-first

GitHub-first：打开 [Use this template](https://github.com/yaleksandr89/go-project-skeleton/generate)，选择 Create a new repository，指定所有者、`my-project`、可见性并关闭 Include all branches。克隆新仓库；工作树必须干净，分支为 master。

```bash
git clone -o github git@github.com:example-owner/my-project.git &&
cd my-project &&
git status &&
git branch --show-current
```

```bash
git switch -c chore/initialize-project
```

## 初始化

从新副本根目录运行。必填参数：`--repo`（仓库名）和 `--description`（单行英文描述）。可选：`--owner`（默认 `yaleksandr89`）、`--display`（显示名称）、`--branch`（默认 `master`）。模块路径由 owner/repo 推导。名称采用 GitHub 和 Go 的安全子集，具体限制见 `--help`。初始化程序不调用 Git、外部程序或网络。

### 预览并应用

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

也可以使用交互模式：仅在回答 `yes` 后写入。

```bash
go run ./tools/initializer
```

## 初始化之后

> [!WARNING]
> 出现 `Initialization applied.` 后检查 diff。标识符已替换，README 中的模板封面链接（如有）已删除。若发生部分写入错误，检查报告中已修改的文件，不要在部分结果上重试。仅在派生项目中删除文件。更换所有者时检查许可证署名和赞助链接。

```bash
git diff --stat
git diff --check
git diff
```

### 删除模板专用文件

Local-first：原始文件已暂存且尚未首次提交：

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

GitHub-first：已有初始提交：

```bash
git rm -- tools/initializer/main.go tools/initializer/initializer.go \
  tools/initializer/initializer_test.go tools/initialization-map.json &&
git rm --ignore-unmatch -- docs/assets/go-project-skeleton-readme-cover.png
```

用业务逻辑替换示例，并按项目用途更新测试、元数据、文档及封面。运行“开发”中的检查。

```bash
# 检查 Go 版本
go version

# 列出需要格式化的文件
gofmt -l .

# 检查模块文件更改而不写入
go mod tidy -diff

# 运行测试
go test ./...

# 检查代码
go vet ./...

# 构建各包
go build ./...

# 检查空白错误
git diff --check
```

`gofmt -l .` 不应输出文件。

```bash
git add -u
git diff --cached --stat
git diff --cached --check
git diff --cached
```

## 首次提交和推送

Local-first：创建不含 README、LICENSE 和 .gitignore 的空 GitHub 仓库。推送前配置可用的 General、Actions 和 Security，然后连接已核实的 remote。

```bash
git commit -S -m "feat: инициализировать Go-проект"
git remote add github git@github.com:example-owner/my-project.git
git remote -v
```

```bash
git push -u github master
```

GitHub-first：remote 已存在；推送分支，创建指向 master 的 PR，等待 CI 并合并。不要重写 GitHub 初始提交。

```bash
git commit -S -m "feat: инициализировать Go-проект"
git remote -v
```

```bash
git push -u github chore/initialize-project
```
<!-- skeleton-only:end -->

克隆仓库或打开已有本地副本。安装 Go，确定用途、入口和业务逻辑。执行[开发](development.md)中的检查。

## GitHub 设置和首次 CI

GitHub Template Repository 复制文件，不复制设置、Secrets 或 Variables。首次推送前设置 General、Actions 和 Advanced Security；首次 CI 成功且检查名称已知后添加 Rulesets。设置可用性取决于可见性、套餐和权限。

设置保留 GitHub 界面的英文名称。Actions 中选择实际所有者；标签规则使用 Add target → Include by pattern → `v*`。

### General

| 设置 | 值 |
| --- | --- |
| Issues | ON |
| Discussions | ON |
| Sponsorships | ON (已配置赞助时) |
| Preserve this repository | ON |
| Enable release immutability | ON |
| Wikis | OFF |
| Projects | OFF |
| Allow merge commits | ON |
| Automatically delete head branches | ON |
| Allow squash merging | OFF |
| Allow rebase merging | OFF |
| Allow auto-merge | OFF |
| Template repository | ON (仅模板), OFF (派生项目) |
| Topics | 按项目设置 |
| Social preview | 按项目设置 |

### Actions → General

| 设置 | 值 |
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

| 设置 | Protect master | Protect release tags (使用时) |
| --- | --- | --- |
| Enforcement status | Active | Active |
| Bypass list | 空 | 空 |
| Target | 默认分支 | `v*` |
| Restrict creations | OFF | OFF |
| Restrict updates | OFF | ON |
| Restrict deletions | ON | ON |
| Block force pushes | ON | ON |
| Require signed commits | ON | — |
| Require a pull request before merging | ON | — |
| Required approvals (单一维护者) | 0 | — |
| Allowed merge methods | Merge | — |
| Require status checks to pass | 实际成功的检查 | — |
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

| 设置 | 值 |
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
| CodeQL analysis | 未配置 |
| Dependabot version updates | 未配置 |
| Check runs failure threshold | High or higher / Only errors |

使用 Actions → CI → Run workflow 手动运行。检查 PR 和 master CI。预期四项质量检查：两个 Go 版本、两个操作系统。不要将不存在的检查设为必需。不要为临时 smoke 项目创建标签或发布；真正发布需由所有者单独决定。
