# 开发

[English](../en/DEVELOPMENT.md) · [桌面端验收清单](ACCEPTANCE.md)

使用 Go 1.27.3，以及 Node 22 或更高版本和 pnpm。`go tool mygo` 按 go.mod 选择 MyGo v1.0.0-beta.17。macOS 构建使用命令行开发工具，目标为 macOS 13 或更高版本。Windows 构建启用 `mygo_nowebview` 标签，目标为 x64。

脚本在运行 Go 命令时设置 `CGO_ENABLED`，Windows 上追加该标签，两个系统使用相同命令。

| 命令 | 作用 |
| --- | --- |
| `pnpm dev` | 启动带热重载的开发构建 |
| `pnpm verify` | 检查格式、运行测试、vet、MyGo vet、macOS 竞态测试和构建 |
| `pnpm build` | 打包当前平台到 `dist/mygo` |
| `pnpm smoke` | 对打包后的程序运行 `--smoke-test` |
| `pnpm format` / `pnpm format:check` | 格式化已跟踪的 Go 文件，或只检查不写入 |

`pnpm verify` 对已跟踪的 Go 文件运行 gofmt，依次执行 `go test ./...`、`go vet ./...`、`go tool mygo vet .`，在 macOS 上运行 storage、generation、provider 和 tools 的竞态测试，最后执行 `go build ./...`。Go 测试使用离屏 MyGo 测试器、回环 HTTP 和本地 MCP 子进程。

## 打包

`pnpm build` 打包当前平台。macOS 生成采用临时签名的通用应用和磁盘映像。Windows 生成可执行文件与 NSIS 安装包。用 `--platform` 指定其他目标，例如：

```sh
pnpm build -- --platform darwin/arm64
pnpm build -- --platform windows/amd64
```

其他 MyGo 参数放在 `--` 之后，例如 `pnpm build -- -skip-dmg`。

各构建主机面向 Windows 打包时都会启用 `mygo_nowebview`。用 `pnpm build -- --platform windows/amd64 -skip-installer` 验证可执行文件。在 macOS 上交叉生成 Windows 安装包需要 PATH 中有 `makensis`。产物位于 `dist/mygo`。

## 暂存程序验证

`pnpm smoke` 在 `dist/mygo` 中查找打包程序，校验 macOS 签名和磁盘映像，再用新建的临时 `CHATQUAY_DATA_DIR` 以 `--smoke-test` 启动。冒烟检查会打开原生窗口并捕获一帧。运行前需要先用 `pnpm build` 生成暂存程序。

离屏测试、交叉编译和暂存程序启动分别记录。在可交互桌面上验证 IME 候选确认、辅助技术、DPI 和快捷键冲突。在没有安装 WebView2 的 Windows 环境检查安装包启动。
