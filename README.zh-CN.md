# ChatQuay

ChatQuay 是面向 Windows 和 macOS 的原生 LLM 聊天客户端，使用 Go 和 MyGo。对话、草稿和服务商配置保存在本地 SQLite 工作区。API 密钥存放在系统凭据库。

[English](README.md) · [开发](docs/zh-CN/DEVELOPMENT.md) · [架构](docs/zh-CN/ARCHITECTURE.md)

## 构建和运行

仓库固定 Go 1.27.3 和 MyGo v1.0.0-beta.17。开发脚本需要 Node 22 或更高版本和 pnpm。Windows 与 macOS 使用相同命令。

```sh
pnpm dev     # 启动带热重载的应用
pnpm build   # 打包当前平台到 dist/mygo
pnpm verify  # 检查格式、测试、vet 和构建
pnpm smoke   # 验证打包后的应用
```

[构建和打包](docs/zh-CN/DEVELOPMENT.md)

## 聊天

在新增服务商表单中选择**预设**，可自动填写 OpenAI、Anthropic、Gemini、DeepSeek、OpenRouter、Ollama 或 LM Studio 的协议和地址。选择预设会重置未保存的表单。使用 **Azure OpenAI** 时，输入以 `/openai/v1` 结尾的资源地址，模型 ID 填部署名称。预设使用 Responses 和 `api-key` 请求头，也可按部署要求切换到 Chat Completions。

**测试模型**会向列表中的首个模型发送简短示例，服务商可能计费。发现模型会保留已填 ID 并追加新模型。更换基础地址后，请输入新地址的密钥或移除原密钥。

选择 **Google Gemini**，填写 Gemini API 基础地址（默认为 `https://generativelanguage.googleapis.com/v1beta`）和 API 密钥。可发现聊天模型或输入模型 ID。推理强度留空时使用模型默认值，支持推理等级的模型可填 `low` 等等级。

连接本地 Ollama 时，在服务商表单选择 **Ollama**，默认地址为 `http://127.0.0.1:11434`。**发现模型**会列出已安装的模型，不会下载权重。支持思考的模型可将推理强度设为 `true`、`false` 或模型支持的等级。

1. 在 **设置 → 服务商** 添加 OpenAI 兼容 Chat Completions、Responses 或 Anthropic Messages 端点。填写模型 ID 或选择 **发现模型**。支持匿名访问的服务商可留空 API 密钥。**高级请求选项** 可添加请求头、额外请求体字段、API 密钥请求头，并按模型配置上下文窗口和图片能力。
2. 从输入框右下角打开模型列表，选择模型即可切换。使用列表之外的模型时，选择 **输入模型 ID**。在 **设置 → 助手** 保存常用指令、首选模型和生成参数。
3. 输入消息，按 macOS 的 ⌘Enter 或 Windows 的 Ctrl+Enter 发送。支持 UTF-8 文本和 PNG、JPEG、WebP、GIF 附件。点击 **停止** 保留已接收内容。多个对话可独立生成。

回复支持可选中的 Markdown、代码块、表格、公式和 Mermaid。工具调用以可展开卡片显示参数、结果和来源链接。生成时可展开 **推理**，点击回复模型旁的信息图标，在右侧查看模型、令牌用量和上下文用量。点击环形箭头可重新生成。消息菜单支持编辑、换模型重试、切换回复版本和创建分支。对话菜单支持生成上下文摘要。上下文接近上限时，ChatQuay 会自动摘要较早的轮次。

在对话菜单选择**导出对话**，将当前分支保存为 Markdown、纯文本、离线 HTML 或 JSON。导出内容包含消息正文和附件名。要保留文件、推理、工具结果及其他分支，请备份工作区。

按 ⌘K 或 Ctrl+K 搜索对话、消息和命令。**快捷聊天** 在指针所在屏幕唤起小窗，与主窗口共享对话、草稿、模型和生成进度。macOS 默认 ⌘⇧Space，Windows 默认 Ctrl+Shift+Space。在 **设置 → 偏好** 可以重绑或停用快捷键，并选择语言、主题和发送方式。

## 工作区

在消息菜单中可引用到草稿，或删除单条消息、此前的全部消息、这条及之后的所有消息。删除作用于当前分支，并清除包含已删内容的摘要。其他分支保留原消息。

生成期间，使用发送快捷键或停止按钮旁的箭头，将后续消息和附件加入队列。打开输入框上方的队列可编辑或移除消息。回复成功后按顺序发送。停止、生成失败、编辑队列、切换分支或重启都会暂停发送。回到原分支，选择**恢复队列**，按当前对话设置继续发送。每个对话最多排队 16 条消息，每条正文上限 128 KiB。

在**设置 → 数据 → 导入 JSON** 中选择 ChatQuay 对话或 Chatbox 会话 JSON 文件。每个有正文的话题新建一条对话，导入选中分支的用户和助手正文。附件、其他分支、系统指令、工具调用和设置不会导入。每个文件上限为 32 MiB、256 个话题和 50,000 条消息。

使用 **项目** 归类对话，添加项目指令、记忆和 UTF-8 参考资料。在 **设置 → 工具** 配置网页搜索（Tavily、Brave、Exa、Perplexity 或 SearXNG）和一个或多个 MCP stdio 程序，再在对话中启用 **工具**。**设置 → 助手** 可选择助手可用的工具来源。**设置 → 记忆** 保存所有对话共享的长期记忆。助手和项目指令支持 `{{model}}`、`{{provider}}`、`{{date}}`、`{{time}}` 和 `{{timezone}}` 变量。

**设置 → 数据** 可创建 SQLite 备份、将备份恢复为新文件、打开已有的 Go 工作区，以及导入或导出服务商、助手、项目和工具配置。配置文件不包含 API 密钥。默认工作区文件名为 `chatquay-go.sqlite`。设置 `CHATQUAY_DATA_DIR` 使用隔离数据目录，或以 `--workspace <文件>` 启动。Go 版使用全新的工作区和凭据命名空间。 [存储说明](docs/zh-CN/ARCHITECTURE.md)

[MIT 许可证](LICENSE) · [第三方声明](THIRD-PARTY-NOTICES.md)
