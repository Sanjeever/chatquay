# ChatQuay

ChatQuay 是面向 Windows 和 macOS 的原生 LLM 聊天客户端，使用 Rust 和 GPUI Kit，采用 MIT 许可证。对话、助手和服务商设置存放在本地 SQLite 工作区，API 密钥保存在系统凭据存储。

[English](README.md) · [开发指南](docs/zh-CN/DEVELOPMENT.md) · [架构](docs/zh-CN/ARCHITECTURE.md)

## 构建和运行

通过 rustup 安装 Rust。仓库固定使用 Rust 1.100.1。Windows 需要 Visual Studio C++ 构建工具和 Windows SDK。macOS 需要 Xcode 或其命令行开发工具。

```sh
cargo run --locked
cargo test --locked --all-targets --features desktop-test
```

打包脚本生成免安装的 Windows x64 ZIP，或按架构生成 macOS 应用 ZIP。测试使用离屏界面和本地测试数据。[构建和打包说明](docs/zh-CN/DEVELOPMENT.md)

Windows 程序需要 x64 Visual C++ v14 Redistributable。[Microsoft 下载](https://learn.microsoft.com/zh-cn/cpp/windows/latest-supported-vc-redist)

## 聊天

1. 输入消息后选择**添加服务商**。选择 Chat Completions、Responses 或 Messages，填写 HTTP(S) 基础地址或完整端点、模型 ID 和可选 API 密钥。可通过**发现模型**从服务商获取模型列表。
2. 新对话可以选择模型和助手。在模型选择器中点击**输入模型 ID**，可试用现有服务商尚未列出的模型。在**设置 → 助手**保存常用系统提示词、首选模型、采样参数和上下文预算。首次发送时会为该对话保存模型和助手配置快照。
3. Windows 按 Ctrl+Enter 发送，macOS 按 ⌘Enter 发送。支持 UTF-8 文档及 PNG、JPEG、WebP、GIF 图片。可拖入文件或粘贴剪贴板图片。点击**停止**会保留已收到的回复。

消息菜单支持复制 Markdown、编辑提问、重新生成、创建分支和删除后续消息。在已有对话中切换模型会创建带历史的分支。若分支末尾是用户消息，可用所选模型回答。对话菜单支持置顶、重命名、生成标题预览、导出 Markdown 和删除。

Windows 按 **Ctrl+K**，macOS 按 **⌘K**，可搜索标题、消息正文和命令。选择消息命中项会打开附近的历史，并短暂高亮命中的消息。**Ctrl+B** 或 **⌘B** 切换侧栏，**Ctrl+,** 或 **⌘,** 打开设置。切换对话时会保留草稿，回复继续在后台生成。

回复显示生成时使用的服务商和模型，支持可选中的 Markdown、代码高亮、表格、可点击的 HTTP(S) 链接、行内公式、独立公式及 Mermaid 图。右键点击公式或图形可复制源文本。生成期间可展开**推理**查看实时内容。回复详情显示推理、工具结果和 Token 用量。导出 Markdown 保留模型来源和回复标记，并附带用户文档和图片。

生成过程中可以使用本地时间工具。可在**设置 → 偏好设置**启用 Tavily、Brave 搜索和本地 MCP stdio 服务。程序和参数均来自用户配置。偏好设置还提供英文、简体中文、系统主题、浅色、深色及减少动态效果。

## 数据

Rust 版本使用 `workspace-v1.sqlite`。可通过 `CHATQUAY_DATA_DIR` 指定独立数据目录。数据库文件和系统凭据命名空间与早期 Qt 版分开。[存储细节](docs/zh-CN/ARCHITECTURE.md)

[MIT 许可证](LICENSE) · [第三方声明](THIRD-PARTY-NOTICES.md)
