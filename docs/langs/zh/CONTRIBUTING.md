# 参与贡献

## 选择语言

| Русский | English | Español | 中文 | Français | Deutsch |
| --- | --- | --- | --- | --- | --- |
| [Русский](https://github.com/yaleksandr89/go-project-skeleton/blob/master/.github/CONTRIBUTING.md) | [English](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/en/CONTRIBUTING.md) | [Español](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/es/CONTRIBUTING.md) | **中文** | [Français](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/fr/CONTRIBUTING.md) | [Deutsch](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/de/CONTRIBUTING.md) |

通过 [Issues](https://github.com/yaleksandr89/go-project-skeleton/issues) 报告错误；漏洞请遵循[安全策略](https://github.com/yaleksandr89/go-project-skeleton/security/policy)。

## 提交 PR 前

- 在实施前讨论重要的 API、兼容性、依赖和安全变更。
- 创建任务分支，使用带俄语描述的签名 Conventional Commits。
- 检查完整 diff，执行以下检查并报告真实结果和限制。
- 同步六种语言，只使用合成数据。
- 不要在公开 issue 中披露秘密或漏洞细节。

命令及编码要求见[开发](https://github.com/yaleksandr89/go-project-skeleton/blob/master/docs/langs/zh/development.md)。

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
