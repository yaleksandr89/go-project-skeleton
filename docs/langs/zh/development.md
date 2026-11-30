# 开发

## 开发环境

从仓库根目录执行命令。跟踪 `go.mod`；当实际依赖生成 `go.sum` 时将其加入 Git。CI 在 Linux 和 Windows 上检查 Go 1.26 和 1.27。CI 禁用自动工具链切换。

## 命令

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

## 文件和检查

`gofmt -w example` 格式化 `example` 目录中的源文件。`go mod tidy -diff` 显示模块文件所需更改而不写入。添加依赖时检查 `go.mod` 和 `go.sum`。不要提交 `.build/` 或秘密，不要将本地覆盖率报告上传至外部服务。

### 本地覆盖率

```bash
# 创建报告目录并测量示例覆盖率
mkdir -p .build
go test -coverprofile=.build/coverage.out ./example
go tool cover -func=.build/coverage.out
```

## 开发规则

- 使用惯用 Go、`gofmt`、显式错误处理、英文标识符和清晰的包名。
- 优先使用标准库，仅在需要时增加依赖和架构。
- 为正常行为、错误和回归编写确定性测试。
- 替换示例时更新相应测试。
