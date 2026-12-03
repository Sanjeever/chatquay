# ChatQuay

面向 Windows 和 macOS 的原生 LLM 聊天客户端，使用 C# 14、.NET 10、Avalonia 12 与 MVVM 构建，采用 MIT 协议，独立实现。

[English](README.md) · [架构文档](docs/zh-CN/ARCHITECTURE.md) · [开发指南](docs/zh-CN/DEVELOPMENT.md)

## 当前状态

仓库包含第二个里程碑：可用的 Avalonia 桌面聊天客户端，支持 Windows 和 macOS，提供助手、多种 Provider 协议、推理展示、附件、工具调用、网页搜索、MCP 以及本地数学公式和 Mermaid 渲染。

## 功能

- 桌面外壳：紧凑导航栏、浅色/深色/跟随系统主题、可调整大小的聊天布局。
- Provider：OpenAI 兼容 Chat Completions 与原生 Anthropic Messages，可配置 API 地址、API Key、默认模型，并支持通过 `/models` 发现模型。
- 助手：可复用的系统提示词、默认 Provider/模型、temperature、Top P、最大输出 Token 和上下文中限。会话在首次发送时快照所选设置。
- 基于 SSE 的流式响应：增量文本、推理内容、Token 用量、错误分类、取消，以及部分回复保存。
- 消息操作：复制、编辑并重新发送用户消息、重新生成助手回复，或删除该消息及之后的内容。
- 附件：支持图片（视觉模型）和文本文件。图片以 data URI 保存，便于重放和在本地渲染。
- 使用 SQLite 和 EF Core 持久化会话：新建、重命名、删除、根据首条消息自动生成标题、重启后恢复。
- Markdown 渲染：标题、列表、表格、引用、行内代码、代码块、本地语法高亮、KaTeX 数学公式和 Mermaid 图表，运行时不依赖公共 CDN。
- 工具调用循环：内置 `get_current_time` 与 `web_search`，并支持一个本地 MCP stdio 服务器。网页搜索支持 Tavily 和 Brave，密钥保存在系统凭据存储中。
- 上下文窗口管理：保守估算 Token，裁剪最旧消息，保留系统提示词和最新一轮对话。
- 支持英文和简体中文，首次启动跟随系统显示语言。
- API Key 保存在 Windows 凭据管理器或 macOS Keychain，不写入 SQLite 或日志。
- 结构化 JSON 行日志与崩溃诊断文件。

## 环境要求

- Windows 10 1809 或更高版本（x64），已在 Windows 11 验证。macOS 12 或更高版本，支持 Apple Silicon 和 Intel。
- 构建需要 [.NET 10 SDK](https://dotnet.microsoft.com/download/dotnet/10.0)。
- Windows 需要 Microsoft Edge WebView2 Runtime（当前 Windows 11 通常已预装）。macOS 使用系统 WKWebView，无需额外运行时。
- 构建 macOS 版本需要 macOS；Avalonia 应用构建和运行不需要安装 Xcode。

## 构建与测试

```powershell
dotnet restore ChatQuay.sln
dotnet build ChatQuay.sln -c Debug
dotnet test tests\ChatQuay.Tests\ChatQuay.Tests.csproj -c Debug
```

启动应用：

```powershell
dotnet run --project src\ChatQuay.App\ChatQuay.App.csproj -c Debug
```

使用解决方案构建时，Windows 可执行文件位于：

```text
src\ChatQuay.App\bin\x64\Debug\net10.0\ChatQuay.App.exe
```

macOS 输出位于：

```text
src/ChatQuay.App/bin/Debug/net10.0/ChatQuay.App
```

在 Mac 上发布独立版本：

```bash
dotnet publish src/ChatQuay.App/ChatQuay.App.csproj -c Release -r osx-arm64 --self-contained
```

Intel Mac 使用 `-r osx-x64`。分发前需要签名和 notarization。

## 配置 Provider

1. 打开 **设置 → Provider → 添加 Provider**。
2. 填写名称、API 地址、API Key（本地服务可留空）和默认模型。
3. 可选填写更多模型 ID，每行一个。
4. 在聊天页顶部选择 Provider 和模型。

常见 API 地址：

| 服务 | API 地址 |
| --- | --- |
| OpenAI | `https://api.openai.com/v1` |
| DeepSeek | `https://api.deepseek.com/v1` |
| Ollama | `http://localhost:11434/v1` |

远程地址必须使用 HTTPS。仅回环主机（`localhost`、`127.0.0.1`、`::1`）允许 HTTP，避免 API Key 以明文发送到远程主机。ChatQuay 会在配置的地址后追加 `/chat/completions`。

## 数据、日志与隐私

- 数据库：Windows 为 `%LOCALAPPDATA%\ChatQuay\chatquay.db`，macOS 为 `~/Library/Application Support/ChatQuay/chatquay.db`。
- 日志：同一目录下的 `logs/`（`chatquay-YYYYMMDD.log` 与 `crash.log`）。
- WebView 数据：Windows 上位于应用数据目录下的 `WebView` 文件夹。
- API Key：Windows 凭据管理器或 macOS Keychain，目标名称为 `ChatQuay/provider:{providerId}`。

应用只在向所选 Provider 发送消息时发起网络请求。消息渲染由仅监听回环地址的本地资源服务提供，并启用严格的内容安全策略；模型返回的原始 HTML 被禁用，链接协议经过过滤。详细诊断写入日志，面向用户的错误信息均经过本地化。

## 架构

```text
ChatQuay.App（Avalonia、MVVM）
    │
    ├── ChatQuay.Core（net10.0：领域模型、Provider 抽象、用例）
    └── ChatQuay.Infrastructure（Provider、EF Core SQLite、凭据、日志、Markdown）
```

- `ChatQuay.Core` 不依赖 UI，具备独立单元测试能力。
- `ChatQuay.Infrastructure` 负责 HTTP 适配、持久化、平台凭据存储、本地 HTML 渲染与日志。
- `ChatQuay.App` 包含 Avalonia XAML 视图、ViewModel、依赖注入组合，以及单个原生 WebView 消息渲染控件。
- 流式生成使用 `IAsyncEnumerable<ChatStreamEvent>`；不同 Provider 的协议差异封装在 `ILlmProvider` 之后。

详细设计见 [docs/zh-CN/ARCHITECTURE.md](docs/zh-CN/ARCHITECTURE.md)。

## 测试

当前测试套件共 130 项，覆盖：

- SSE 解析，包括多行 data、注释与 EOF 刷新。
- OpenAI 兼容与 Anthropic 请求序列化、流式文本、推理、工具调用、用量与完成事件。
- HTTP 错误映射、异常响应与取消。
- 工具循环执行、工具结果回放、上下文裁剪与行内 `think` 标签解析。
- EF Core 迁移下的 SQLite 持久化、助手、会话配置快照、推理、附件、消息顺序、重命名/删除与截断。
- Provider 校验、密钥存储选择、Endpoint 规则、模型发现与网页搜索请求格式。
- Markdown HTML 安全与渲染。
- 资源键一致性、重复键检测、XAML 本地化标记覆盖、代码本地化调用与空翻译检测。

## 功能限制

- 文档附件目前只提取纯文本；尚未实现 PDF、DOCX、PPTX 和 EPUB 解析。图片支持视觉模型。
- 尚未实现消息分支与多版本保存。编辑会截断后续消息，重新生成会替换上一条回复。
- 工具调用与结果会为展示而持久化，但不会回放给 Provider；MCP 上下文不会持久化。工具执行没有审批对话框。
- MCP 一次只支持一个本地 stdio 服务器，通过命令和参数配置。尚未实现 HTTP MCP、OAuth 和逐工具审批。
- 网页搜索需要 Tavily 或 Brave 的 API Key，并使用用户自己的账户。
- 上下文预算使用保守的字符估算，而不是模型专属的 tokenizer。
- 远程 Markdown 图片仍会被渲染器阻止；本地附加图片可以正常显示。
- 尚未实现 Agent、Skills、媒体生成或图片生成。
- 切换界面语言需要重启应用，因为资源文化在启动时确定。
- 当前环境已验证 Windows 构建。macOS 版本需要在 macOS 上编译并测试后再分发。
- 尚未提供安装包，应用以框架依赖或独立发布方式运行。

## 许可证

ChatQuay 使用 [MIT 许可证](LICENSE)。第三方依赖许可证见 [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md)。
