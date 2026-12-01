# Go Project Skeleton

[![Source](https://img.shields.io/badge/source-GitHub-blue?style=flat-square)](https://github.com/yaleksandr89/go-project-skeleton)
[![Go](https://img.shields.io/badge/Go-1.26%20%7C%201.27-00ADD8?style=flat-square)](https://go.dev/)
[![CI](https://github.com/yaleksandr89/go-project-skeleton/actions/workflows/ci.yml/badge.svg)](https://github.com/yaleksandr89/go-project-skeleton/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/license-MIT-brightgreen?style=flat-square)](../../../LICENSE)

![Go 项目模板封面](../../assets/go-project-skeleton-readme-cover.png)

## 选择语言

| Русский | English | Español | 中文 | Français | Deutsch |
| --- | --- | --- | --- | --- | --- |
| [Русский](../../../README.md) | [English](../en/README.md) | [Español](../es/README.md) | **中文** | [Français](../fr/README.md) | [Deutsch](../de/README.md) |

独立 Go 项目的初始代码，包含 Go Modules、测试、格式检查和 GitHub Actions。开发时选择项目类型（HTTP、CLI 或其他）；不提供应用入口。

## 要求

- Go 1.26 或 1.27；开发使用 Go 1.27 最新稳定补丁版本。
- 使用 Git 管理仓库。
- 初始项目没有外部模块，无需单独安装依赖。

## 快速开始

<!-- skeleton-only:start -->
从模板创建项目？请阅读[分步指南](getting-started.md)：Local-first 或 GitHub-first、预览、初始化和清理。
<!-- skeleton-only:end -->

克隆仓库或打开已有本地副本。在根目录执行命令。

```bash
# 克隆仓库
git clone https://github.com/yaleksandr89/go-project-skeleton.git

# 进入项目目录
cd go-project-skeleton
```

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
```

`gofmt -l .` 不应输出文件。

## 示例 API

`example.Repeat(value, count)` 将字符串重复 0 到 10 次（含端点）。超出范围时返回空字符串和错误。这是可替换的示例，而不是项目的业务逻辑。

```bash
# 检查示例
go test ./example -run TestRepeat -v
```

预期结果：测试通过。

## 文档

- [开始使用](getting-started.md)
- [开发](development.md)
- [参与贡献](CONTRIBUTING.md)
- [安全策略](SECURITY.md)

## 反馈

- 可复现的错误: [GitHub Issues](https://github.com/yaleksandr89/go-project-skeleton/issues).
- 问题和想法: [GitHub Discussions](https://github.com/yaleksandr89/go-project-skeleton/discussions).

---

<p align="center">
  如果这个项目对您有帮助，请在 GitHub 上点亮星标，方便其他开发者找到它。🤘
</p>
