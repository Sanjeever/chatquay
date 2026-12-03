# 架构

本文档描述 ChatQuay 当前架构，包括项目边界、领域模型、Provider 流式生成、工具调用、持久化、消息渲染、本地化与安全决策。

## 目标

- 使用 WinUI 3 构建真正的 Windows 原生桌面应用，而不是网页外壳。
- 保持小型模块化单体，分离 Provider、工具、MCP 与多模态内容。
- Provider 适配器相互独立，不强迫所有 API 使用完全相同的网络协议。
- 从架构层面处理国际化与安全，而不是后续补充。

## 系统概览

```text
┌──────────────────────────────────────────────────────────────┐
│ ChatQuay.App（WinUI 3）                                      │
│  MainWindow → NavigationView → ChatPage / SettingsPage       │
│  ChatViewModel / SettingsViewModel（CommunityToolkit.Mvvm）  │
│  ChatWebView（单个 WebView2）── 本地 HTML/CSS/JS 资源          │
└───────────────┬──────────────────────────────────────────────┘
                │ Core 定义接口，Infrastructure 提供实现
┌───────────────▼──────────────────────────────────────────────┐
│ ChatQuay.Core（net10.0，无 WinUI）                            │
│  Models · Abstractions · ProviderRegistry                    │
│  ConversationService · ChatGenerationService · 校验           │
└───────────────┬──────────────────────────────────────────────┘
                │
┌───────────────▼──────────────────────────────────────────────┐
│ ChatQuay.Infrastructure（net10.0）                            │
│  OpenAI 兼容适配器 · SSE 解析 · EF Core SQLite                 │
│  Windows 凭据管理器 · Markdig 渲染 · JSON 日志                 │
└──────────────────────────────────────────────────────────────┘
```

## 项目职责

### ChatQuay.Core

包含可移植的领域逻辑：

- `Models`：`Conversation`、`Message`、`ChatMessage`、`ContentPart`、`ChatRequest`、`ChatStreamEvent`、`ChatError`、`TokenUsage`、`ProviderConfig`、`AppSettings`。
- `Abstractions`：Provider、仓储、设置、密钥与 Markdown 接口。
- `Providers`：`ProviderRegistry` 按存储的 Provider 类型路由到工厂；`ProviderService` 负责校验与保存配置。
- `Conversations`：会话用例与自动标题。
- `Generation`：根据持久化消息构建 `ChatRequest` 并转发 Provider 流事件。
- `Validation`：API 地址规则。

Core 不依赖 WinUI、HTTP 或 EF Core，测试快速且与平台无关。

### ChatQuay.Infrastructure

包含具体实现：

- `Providers/OpenAiCompatible`：请求序列化、流式适配、HTTP 错误映射。
- `Providers/Sse`：遵循 SSE 规范的读取器。
- `Persistence`：EF Core `ChatQuayDbContext`、实体、仓储、迁移与数据库初始化。
- `Security`：基于 Windows 凭据管理器的 `ISecretStore`。
- `Markdown`：启用 `DisableHtml()` 与链接协议过滤的 Markdig 管道。
- `Logging`：异步结构化 JSON 行日志。
- `Storage`：`%LOCALAPPDATA%\ChatQuay` 下的应用路径。
- `DependencyInjection`：Host 的服务注册。

### ChatQuay.App

WinUI 3 应用：

- `MainWindow`：Mica 背景、自定义标题栏、NavigationView，通过 DI 解析页面。
- `Views/ChatPage`：会话列表、Provider/模型选择器、消息区域、输入区、错误 InfoBar。
- `Views/SettingsPage`：语言、主题、Provider CRUD、当前 Provider/模型、关于。
- `Dialogs/ProviderEditDialog`：Provider 字段编辑与校验。
- `Controls/ChatWebView`：唯一的 WebView2 实例及其 JS 桥。
- `ViewModels`：界面状态与命令，只调用 Core 服务，不直接访问仓储或 HTTP。
- `Services`：本地化、设置缓存、导航请求、重启与崩溃诊断。
- `Strings/{en-US,zh-CN}/Resources.resw`：全部界面文本。
- `Assets/Web`：本地渲染页、样式、脚本与随仓库分发的 highlight.js。

## 领域模型

`Message` 的内容由 `ContentPart` 列表组成：文本、推理、图片 data URI、提取后的文档文本，以及工具调用与工具结果。消息以 JSON 持久化，新增内容类型不需要修改数据库结构。

`Assistant` 保存可复用的系统提示词、可选的 Provider/模型默认值、生成参数和上下文中限。会话在首次发送时快照这些值，后续修改全局设置或助手不会改写历史。

`ChatMessage` 是持久化消息面向 Provider 的投影，包含角色与内容。`ChatRequest` 增加模型、可选生成参数和工具定义。`ChatStreamEvent` 是封闭的事件集合：

- `TextDelta`
- `ReasoningDelta`
- `ToolCallStarted`
- `ToolResultReady`
- `UsageUpdated`
- `Completed`
- `Failed`

取消使用 `OperationCanceledException` 表示，而不是流事件，避免把用户停止误判为错误。

## Provider 处理流程

1. `ChatViewModel` 收集 Provider、模型、当前消息与工具列表。
2. `ChatGenerationService` 通过 `ProviderRegistry` 解析适配器，把消息映射为 `ChatMessage`，并通过 `ContextWindow` 裁剪旧轮次。
3. `OpenAiCompatibleProvider` 向 `{baseUrl}/chat/completions` 发送 `stream: true`、`stream_options.include_usage: true` 的请求；`AnthropicProvider` 向 `{baseUrl}/messages` 发送带 `anthropic-version` 的 Messages API 请求。
4. 使用 `HttpCompletionOption.ResponseHeadersRead` 读取响应，`SseParser` 增量解析。
5. 每个块转换为 `ChatStreamEvent`，支持文本、推理、Usage、工具调用增量、`[DONE]` 与 Anthropic 停止事件。
6. HTTP 状态码映射为 `ChatErrorKind`（`Authentication`、`RateLimit`、`InvalidRequest`、`Server`、`Network`、`InvalidResponse`），并解析 Provider 错误体用于诊断。
7. 模型请求工具时，循环通过 `IChatTool` 执行工具，发出 `ToolCallStarted`/`ToolResultReady`，把助手工具调用与工具结果追加到消息列表，再发起后续补全。循环最多 8 步。
8. ViewModel 累积增量文本，最多每 80 毫秒向 WebView 推送一次渲染后的 HTML，最后持久化完整或部分助手消息。工具调用与结果会为展示而持久化，但在后续发送给 Provider 的历史中会被移除。

`OpenAiCompatibleProvider` 与 `AnthropicProvider` 通过 `ProviderRegistry` 注册；`ModelDiscoveryService` 为两种协议调用 `/models`。

## 持久化

SQLite 数据库位于 `%LOCALAPPDATA%\ChatQuay\chatquay.db`，通过 `IDbContextFactory` 访问，每次操作使用短生命周期上下文。

表结构（snake_case）：

```text
providers(
  id TEXT PK, name, provider_type, base_url, default_model,
  models_json, created_at INTEGER, updated_at INTEGER)

assistants(
  id TEXT PK (GUID), name, system_prompt, provider_id, model,
  temperature REAL, top_p REAL, max_output_tokens, context_token_limit,
  created_at INTEGER, updated_at INTEGER)

conversations(
  id TEXT PK (GUID), title, created_at INTEGER, updated_at INTEGER,
  assistant_id, provider_id, model_id, system_prompt,
  temperature REAL, top_p REAL, max_output_tokens, context_token_limit,
  is_configured INTEGER)

messages(
  id TEXT PK (GUID), conversation_id TEXT FK, sequence INTEGER,
  role INTEGER, content_json TEXT, created_at INTEGER,
  model_id, prompt_tokens, completion_tokens, total_tokens,
  UNIQUE(conversation_id, sequence))

settings(key TEXT PK, value TEXT)
```

- 时间字段使用 `DateTimeOffset → UTC ticks` 值转换器，因为 SQLite 无法直接排序 `DateTimeOffset`。
- 启动时由 `DatabaseInitializer` 应用 EF Core 迁移。
- 删除会话时在事务中删除其消息。
- API Key 不在上述结构中，保存在 Windows 凭据管理器。

## UI 与渲染

外壳遵循 MVVM：

- View 把界面事件转给命令，或使用少量 code-behind 处理对话框与焦点。
- ViewModel 持有状态，暴露 `ObservableCollection` 与 `AsyncRelayCommand`。
- 服务负责持久化、设置与密钥；ViewModel 不打开 `DbContext` 或 `HttpClient`。

整个聊天区域只有一个 `ChatWebView`。该控件：

- 从映射到 `Assets/Web` 的虚拟主机加载 `https://chatquay.local/chat.html`。
- 禁用 Host Objects、脚本对话框、滑动导航、自动填充与浏览器快捷键，保留默认右键菜单用于复制。
- 仅为一个经过来源校验的小型动作协议（`edit`、`regenerate`、`delete`）启用 Web Messages。
- 拒绝权限请求、取消下载，并阻止虚拟主机之外的导航；HTTP(S) 链接交给默认浏览器打开。
- 使用严格 CSP：禁止远程资源、内联脚本与网络连接。`img-src` 允许 `self` 与 `data:` 以显示本地附件；`style-src` 允许内联样式，因为 KaTeX 与 Mermaid 需要。
- 暴露小型 JS API（`clear`、`addMessage`、`updateMessage`、`endMessage`、`removeMessage`、`scrollToBottom`、`setLanguage`、`setActionLabels`）。

渲染器接收 `MarkdownRenderer` 生成的 HTML。Markdig 启用 `DisableHtml()`，危险链接协议被替换；KaTeX 渲染数学定界符，Mermaid 渲染 `language-mermaid` 代码块，资源全部本地打包。与 CSP、导航拦截共同构成纵深防御。

流式更新在 ViewModel 中合并到约每秒 12 帧，避免每个 Token 都触发完整 Markdown 解析与 WebView 往返。数学公式与 Mermaid 只在持久化消息和流式结束时渲染。

工具调用显示在独立的可折叠“工具调用”区域。调用与结果为展示而持久化，并在后续 Provider 请求中移除。

## 国际化

- 英文是源语言，简体中文同步维护。
- XAML 使用 `x:Uid`；代码使用基于 `Microsoft.Windows.ApplicationModel.Resources.ResourceLoader` 的 `ILocalizer`。
- 首次启动把任意 `zh-*` 系统区域映射到 `zh-CN`，其他区域回退到 `en-US`。
- 在创建任何窗口或本地化页面之前，应用设置 `Microsoft.Windows.Globalization.ApplicationLanguages.PrimaryLanguageOverride` 与线程 Culture。
- 切换语言会保存设置并提示重启。这是有意为之：WinUI 不能可靠刷新已加载的 XAML 资源。
- 测试解析两份 resw，比较键、重复项与空值，并扫描 XAML `x:Uid` 查找匹配资源。
- MRT 会把 `SaveButton.Content` 这类带点号的键存为层级路径 `SaveButton/Content`；`LocalizationService` 会重试斜杠形式，使代码可以复用 XAML 资源键。

## 安全

- Endpoint 校验：绝对 URL；仅 http/https；非回环主机必须 HTTPS；禁止用户信息、查询与片段。
- 只在创建 Provider 请求时读取 API Key；没有密钥时不发送 `Authorization`。
- 日志为 JSON 行且不包含密钥。Provider 错误细节截断后用于诊断。
- Markdown 视为不可信内容：禁用原始 HTML、替换危险协议、CSP 限制全部资源、WebView2 阻止导航/下载/权限请求。
- 工具执行只发生在当前轮次。内置时间工具无副作用；`web_search` 使用 Windows 凭据管理器中的 Tavily 或 Brave 密钥；MCP 只启动用户本地配置的 stdio 命令。工具输出按不可信模型输入处理。
- 应用不进行后台网络请求，只有用户发起生成时才进行 Provider、搜索或 MCP 调用。

## 日志与故障处理

- `FileLoggerProvider` 写入 `%LOCALAPPDATA%\ChatQuay\logs\chatquay-YYYYMMDD.log`，逐条刷新，崩溃时尽量保留最后记录。
- `CrashDiagnostics` 独立于 DI 把致命异常追加到 `logs\crash.log`。
- WinUI 致命错误可能表现为原生 stowed exception（`0xC000027B`），优先检查崩溃日志与 Windows 应用程序事件日志。
- Provider 错误转换为本地化 InfoBar 信息，原始细节保留在日志中。

## 测试策略

- 单元测试使用 `MockHttpMessageHandler`，不依赖网络或真实凭据。
- SSE 解析测试覆盖多行 data、注释、CRLF 与 EOF 刷新。
- Provider 测试覆盖 OpenAI 兼容与 Anthropic 两种协议的请求结构、流式顺序、推理、工具调用、Usage、错误映射、异常 JSON 与取消。
- 工具循环测试验证执行、结果回放与后续请求；上下文窗口测试验证裁剪顺序与图片成本。
- 持久化测试使用内存 SQLite 并应用真实迁移。
- 本地化测试加载实际 resw 与链接的 XAML 文件。
- Markdown 测试验证 HTML 转义、URL 过滤、表格与代码块。

## 取舍与后续工作

- 会话在首次发送时快照生成设置；新会话使用全局默认值与用户选中的助手。这样全局设置变化不会改写历史。
- 图片以 data URI 保存在消息 JSON 中；文本文档提取为纯文本。PDF/DOCX/PPTX/EPUB 解析属于后续工作。
- 工具调用与结果仅为展示而持久化，并在后续 Provider 请求中移除，因此工具上下文不会跨轮次回放。
- MCP 只支持一个本地 stdio 服务器，没有逐工具审批。HTTP 传输、OAuth 与多服务器属于后续工作。
- 上下文裁剪使用保守的字符估算，而不是模型专属 tokenizer。
- 单个 WebView 渲染整个会话；超长会话依赖 HTML 滚动而非 UI 虚拟化。后续可做消息虚拟化或改为原生消息列表配合单条渲染器。
- 没有 MSIX 打包。当前为自包含 Windows App SDK 的非打包 x64 应用。
