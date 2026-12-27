# ChatQuay 开发代理指南

同步维护本文件和 AGENTS.md。ChatQuay 是面向 Windows 和 macOS 的独立 MIT 授权项目。使用独立实现的代码和资源。依赖变更时核对许可证并更新 THIRD-PARTY-NOTICES.md。

## 模块边界

- 使用 go.mod 固定的 Go 1.27.3 和 MyGo v1.0.0-beta.17，提交 go.mod 和 go.sum。MyGo 界面和窗口适配位于 `internal/desktop`。存储、服务商协议、生成、工具会话和渲染各自放在对应的 Go 包中。
- SQLite、文件、网络和排版工作放在后台。历史消息分页读取。保留变高消息、可见滚动锚点、尾部跟随、取消和已接收的部分回复。
- 为 Go 工作区数据库设置版本，使用事务保持写入一致。使用全新数据库和 `com.chatquay.desktop.go` 凭据命名空间。
- 凭据保存在 macOS 钥匙串或 Windows 凭据管理器。诊断信息不得包含凭据、请求正文、对话或工具结果。
- 服务商端点支持用户配置的 HTTP 和 HTTPS 地址，拒绝重定向。界面从内存加载生成的富媒体和用户附件。用户主动点击后再打开 HTTP(S) 链接。
- 用户发起生成时才按配置启动 MCP 程序及参数。限制工具轮次、调用数、子进程 I/O 和结果大小。
- 首次启动使用英文。同步维护简体中文界面文字和双语文档。标识符、注释及提交信息使用英文。

## 构建与验证

开发脚本是零依赖的 Node 入口，需要 Node 22 或更高版本和 pnpm。脚本自行设置 `CGO_ENABLED` 和 Windows 的 `mygo_nowebview` 标签。

```sh
pnpm dev     # 启动带热重载的开发构建
pnpm verify  # 检查格式、测试、vet、macOS 竞态测试和构建
pnpm build   # 打包当前平台到 dist/mygo，可用 --platform 指定目标
pnpm smoke   # 对打包后的程序运行 --smoke-test
```

测试使用临时数据目录、回环 HTTP 和本地 MCP 测试进程。用 MyGo 测试器离屏运行，再在原生窗口核对平台行为。`pnpm smoke` 在新建的临时 `CHATQUAY_DATA_DIR` 中启动暂存程序。数据和打包产物留在 Git 之外。提交采用 Conventional Commits，按用户授权提交或发布。
