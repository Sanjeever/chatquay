# ChatQuay

[English](README.md) · [使用指南](docs/zh-CN/GUIDE.md) · [开发](docs/zh-CN/DEVELOPMENT.md) · [架构](docs/zh-CN/ARCHITECTURE.md) · [更新日志](CHANGELOG.zh-CN.md)

ChatQuay 是面向 Windows 和 macOS 的原生桌面 AI 客户端，使用 Go 和 MyGo 开发。对话、草稿、知识库和生成的图片保存在本地 SQLite 工作区。可连接本地模型或自行配置服务商。API 密钥存放在 macOS 钥匙串或 Windows 凭据管理器。

## 本地运行

仓库固定 Go 1.27.3 和 MyGo v1.0.0-beta.17。开发脚本需要 Node 22 或更高版本及 pnpm。

```sh
pnpm dev     # 启动带热重载的应用
pnpm verify  # 检查格式、测试、vet 和构建
pnpm build   # 打包当前平台到 dist/mygo
pnpm smoke   # 在临时配置目录中验证打包后的应用
```

目标平台和环境要求见[构建和打包](docs/zh-CN/DEVELOPMENT.md)。

## 开始对话

1. 点击**添加首个服务商**，或打开**设置 → 服务商**。选择预设或手动填写协议与基础地址，按需填写密钥。
2. 输入模型 ID 或点击**发现模型**。**测试模型**会向首个模型发送简短示例，可能产生费用。完成后保存服务商。
3. 在输入框底部选择模型。macOS 按 ⌘Enter、Windows 按 Ctrl+Enter 发送。点击**停止**保留已收到的内容。生成期间再次使用发送快捷键可将后续消息加入队列。

按 ⌘K 或 Ctrl+K 搜索消息、对话和命令。按 ⌘⇧Space 或 Ctrl+Shift+Space 在指针所在屏幕打开快捷聊天。小窗与主窗口共享草稿和生成进度。

## 使用工作区

- [对话与写作](docs/zh-CN/GUIDE.md#对话与写作)介绍话题、分支、提示词、语音和翻译。
- [文件与知识库](docs/zh-CN/GUIDE.md#文件与知识库)介绍本地文档解析、可选向量索引和引用来源。
- [搜索、工具与 Agent](docs/zh-CN/GUIDE.md#搜索工具与-agent)说明数据去向和各项授权的范围。
- [图片与产物](docs/zh-CN/GUIDE.md#图片与产物)介绍图库、参考图和原生预览。
- [数据与恢复](docs/zh-CN/GUIDE.md#数据与恢复)说明如何备份、导入以及导出文件包含哪些信息。

默认数据库是 `chatquay-go.sqlite`。可设置 `CHATQUAY_DATA_DIR` 使用隔离配置目录，或通过 `--workspace <文件>` 打开现有工作区。

[MIT 许可证](LICENSE) · [第三方声明](THIRD-PARTY-NOTICES.md)
