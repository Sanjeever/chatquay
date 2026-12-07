# ChatQuay

ChatQuay 是面向 Windows 和 macOS 的原生 LLM 聊天客户端，使用 Rust 和 GPUI Kit，采用 MIT 许可证。对话、助手和服务商设置存放在本地 SQLite 工作区，API 密钥保存在系统凭据存储。

[English](README.md) · [开发指南](docs/zh-CN/DEVELOPMENT.md) · [架构](docs/zh-CN/ARCHITECTURE.md)

## 构建和运行

通过 rustup 安装 Rust。仓库固定使用 Rust 1.100.1。安装 Node.js 22 或更高版本，以及 `package.json` 指定版本的 pnpm。Windows 需要 Visual Studio C++ 构建工具和 Windows SDK。macOS 需要 Xcode 或其命令行开发工具。

```sh
pnpm run dev
pnpm run test
```

`pnpm run package` 生成免安装的 Windows x64 ZIP，或按架构生成 macOS 应用 ZIP。测试使用离屏界面和本地测试数据。[构建和打包说明](docs/zh-CN/DEVELOPMENT.md)

Windows 程序需要 x64 Visual C++ v14 Redistributable。[Microsoft 下载](https://learn.microsoft.com/zh-cn/cpp/windows/latest-supported-vc-redist)

## 聊天

1. 在输入区选择**添加服务商…**，或打开**设置 → 服务商**。选择 Chat Completions、Responses 或 Messages，填写 HTTP(S) 基础地址或完整端点、模型 ID 和可选 API 密钥。可通过**发现模型**从服务商获取模型列表。
2. 在输入区按服务商选择模型。点击**输入模型 ID**可以试用现有服务商尚未列出的模型。新建对话时，在输入区上方选择助手。在**设置 → 助手**保存常用提示词、首选模型、采样参数和上下文预算。ChatQuay 会把助手设置保存在对话中。
3. Windows 按 Ctrl+Enter 发送，macOS 按 ⌘Enter 发送。支持 UTF-8 文档及 PNG、JPEG、WebP、GIF 图片。可拖入文件或粘贴剪贴板图片。点击**停止**会保留已收到的回复。

在输入区切换模型会应用到后续消息。在回复菜单选择**重新生成**或**换模型重试**可创建新版本。用回复下方的箭头切换版本及各自的后续消息。消息菜单也支持编辑提问、另建对话和删除后续消息。

Windows 按 **Ctrl+K**，macOS 按 **⌘K**，可搜索标题、消息正文和命令。选择搜索结果可跳转并高亮消息。**Ctrl+Shift+M** 或 **⌘⇧M** 打开模型选择，**Ctrl+B** 或 **⌘B** 切换侧栏，**Ctrl+,** 或 **⌘,** 打开设置。两个对话可以同时生成，并各自停止。切换对话会恢复阅读位置，草稿和草稿附件可在重启后恢复。

回复支持可选中的 Markdown、代码高亮、表格、HTTP(S) 链接、公式和 Mermaid 图。右键点击公式或图形可复制源文本。生成时可展开**推理**查看实时内容。**详情**显示模型、请求参数、推理、工具结果和 Token 用量。Markdown 导出包含当前对话分支的模型来源与用户附件。

在**设置 → 偏好设置**调整语言、主题和动态效果，也可配置 Tavily、Brave 搜索和本地 MCP stdio 服务。在输入区的**工具**菜单设置当前对话的搜索、MCP 和推理强度。点击**摘要截至此回复的内容**可压缩后续请求使用的上下文。对话菜单可查看或移除摘要，历史正文保留在时间线中。

## 数据

侧栏**项目**可组织对话，添加项目指令和 UTF-8 资料。点击输入区的项目名称，可查看随项目对话发送的资料。

通过**设置 → 工作区文件**创建备份或恢复到独立数据库。备份包含 SQLite 工作区，API 密钥仍保存在系统凭据存储。默认文件名为 `workspace-v1.sqlite`。用 `CHATQUAY_DATA_DIR` 指定数据目录，或用 `--workspace <文件>` 打开已有工作区。 [存储细节](docs/zh-CN/ARCHITECTURE.md)

[MIT 许可证](LICENSE) · [第三方声明](THIRD-PARTY-NOTICES.md)
