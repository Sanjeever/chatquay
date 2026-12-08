# 开发

使用 Go 1.27.3。`go tool mygo` 按 go.mod 选择 MyGo v1.0.0-beta.6。macOS 构建使用命令行开发工具，目标为 macOS 13 或更高版本。Windows 构建启用 `mygo_nowebview` 标签，目标为 x64。

```sh
go fmt ./...
CGO_ENABLED=0 go test ./...
go vet ./...
go tool mygo vet .
go test -race ./internal/storage ./internal/generation ./internal/provider ./internal/tools
```

在 Windows PowerShell 中设置 `$env:CGO_ENABLED = '0'` 和 `$env:GOFLAGS = '-tags=mygo_nowebview'` 再执行检查。Go 测试使用离屏 MyGo 测试器、回环 HTTP 和本地 MCP 子进程。

## 打包

在 macOS 上生成采用临时签名的通用应用和磁盘映像。

```sh
CGO_ENABLED=0 go tool mygo build -platform darwin/universal -skip-notarize .
```

在 Windows 上生成可执行文件与 NSIS 安装包。

```powershell
$env:CGO_ENABLED = '0'
$env:GOFLAGS = '-tags=mygo_nowebview'
go tool mygo build -platform windows/amd64 .
```

在 macOS 上，将 `makensis` 加到 PATH 后也可交叉生成 Windows 程序及安装包。产物位于 `dist/mygo`。CI 构建并检查各目标平台产物。

## 暂存程序验证

将 `CHATQUAY_DATA_DIR` 指向新建的临时目录，然后用 `--smoke-test` 启动暂存程序。冒烟检查会打开原生窗口并捕获一帧。macOS 使用 `ChatQuay.app/Contents/MacOS` 中的程序。Windows 可直接执行暂存程序，也可先安装 NSIS 包。

离屏测试、交叉编译和暂存程序启动分别记录。在可交互桌面上验证 IME 候选确认、辅助技术、DPI 和快捷键冲突。在没有安装 WebView2 的 Windows 环境检查安装包启动。
