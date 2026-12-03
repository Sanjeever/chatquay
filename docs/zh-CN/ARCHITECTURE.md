# 架构

本文档描述 ChatQuay MVP 的架构，包括项目边界、领域模型、Provider 流式生成、持久化、消息渲染、本地化与安全决策。

## 目标

- 使用 WinUI 3 构建真正的 Windows 原生桌面应用，而不是网页外壳。
- 保持小型模块化单体，可在不重写的前提下扩展到工具调用、MCP、Agent 与多模态内容。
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

`Message` 的内容由 `ContentPart` 列表组成。MVP 只创建 `TextContentPart`，但抽象与 JSON 判别器为图片、音频和工具负载预留了扩展空间。消息以 JSON 持久化，新增内容类型不需要修改数据库结构。

`ChatMessage` 是持久化消息面向 Provider 的投影，只包含角色与内容。`ChatRequest` 增加模型与可选生成参数。`ChatStreamEvent` 是封闭的事件集合：

- `TextDelta`
- `UsageUpdated`
- `Completed`
- `Failed`

取消使用 `OperationCanceledException` 表示，而不是流事件，避免把用户停止误判为错误。

## Provider 处理流程

1. `ChatViewModel` 收集 Provider、模型与当前消息。
2. `ChatGenerationService` 通过 `ProviderRegistry` 解析适配器，并把消息映射为 `ChatMessage`。
3. `OpenAiCompatibleProvider` 向 `{baseUrl}/chat/completions` 发送 `stream: true`、`stream_options.include_usage: true` 的请求。
4. 使用 `HttpCompletionOption.ResponseHeadersRead` 读取响应，`SseParser` 增量解析。
5. 每个 JSON 块转换为 `ChatStreamEvent`，支持仅包含 Usage 的块与 `[DONE]`。
6. HTTP 状态码映射为 `ChatErrorKind`（`Authentication`、`RateLimit`、`InvalidRequest`、`Server`、`Network`、`InvalidResponse`），并解析 Provider 错误体用于诊断。
7. ViewModel 累积增量文本，最多每 80 毫秒向 WebView 推送一次渲染后的 HTML，最后持久化完整或部分助手消息。

注册表允许后续增加 Anthropic、Google 或使用其他协议的本地服务适配器，而无需改动 UI 或领域模型。

## 持久化

SQLite 数据库位于 `%LOCALAPPDATA%\ChatQuay\chatquay.db`，通过 `IDbContextFactory` 访问，每次操作使用短生命周期上下文。

表结构（snake_case）：

```text
providers(
  id TEXT PK, name, provider_type, base_url, default_model,
  models_json, created_at INTEGER, updated_at INTEGER)

conversations(
  id TEXT PK (GUID), title, created_at INTEGER, updated_at INTEGER)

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
- 禁用 Host Objects、Web Messages、脚本对话框、滑动导航、自动填充与浏览器快捷键，保留默认右键菜单用于复制。
- 拒绝权限请求、取消下载，并阻止虚拟主机之外的导航；HTTP(S) 链接交给默认浏览器打开。
- 使用严格 CSP：禁止远程资源、内联脚本、图片与网络连接。
- 暴露小型 JS API（`clear`、`addMessage`、`updateMessage`、`endMessage`、`removeMessage`、`scrollToBottom`、`setLanguage`）。

渲染器接收 `MarkdownRenderer` 生成的 HTML。Markdig 启用 `DisableHtml()`，危险链接协议被替换；与 CSP、导航拦截共同构成纵深防御。

流式更新在 ViewModel 中合并到约每秒 12 帧，避免每个 Token 都触发完整 Markdown 解析与 WebView 往返。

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
- 应用不进行后台网络请求，只有用户发送消息时才发起请求。

## 日志与故障处理

- `FileLoggerProvider` 写入 `%LOCALAPPDATA%\ChatQuay\logs\chatquay-YYYYMMDD.log`，逐条刷新，崩溃时尽量保留最后记录。
- `CrashDiagnostics` 独立于 DI 把致命异常追加到 `logs\crash.log`。
- WinUI 致命错误可能表现为原生 stowed exception（`0xC000027B`），优先检查崩溃日志与 Windows 应用程序事件日志。
- Provider 错误转换为本地化 InfoBar 信息，原始细节保留在日志中。

## 测试策略

- 单元测试使用 `MockHttpMessageHandler`，不依赖网络或真实凭据。
- SSE 解析测试覆盖多行 data、注释、CRLF 与 EOF 刷新。
- Provider 测试覆盖请求结构、流式顺序、Usage、错误映射、异常 JSON 与取消。
- 持久化测试使用内存 SQLite 并应用真实迁移。
- 本地化测试加载实际 resw 与链接的 XAML 文件。
- Markdown 测试验证 HTML 转义、URL 过滤、表格与代码块。

## 取舍与后续工作

- Provider/模型选择是全局的，不是会话级的。这简化了 MVP，后续可增加会话级快照。
- 尚未提供系统提示词与助手配置。
- 消息内容 JSON 已为多模态预留，但 UI 与 Provider 适配器目前只处理文本。
- 单个 WebView 渲染整个会话；超长会话依赖 HTML 滚动而非 UI 虚拟化。后续可做消息虚拟化或改为原生消息列表配合单条渲染器。
- 没有 MSIX 打包。当前为自包含 Windows App SDK 的非打包 x64 应用。
