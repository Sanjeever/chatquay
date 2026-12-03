# AGENTS.zh-CN.md

本文档供在此仓库工作的 Coding Agent 使用，与 `AGENTS.md` 保持同步。

## 项目

ChatQuay 是一款 Windows 原生 LLM 聊天客户端，采用 MIT 协议，独立实现。

禁止复制、移植或改编其他项目的源代码、资源、图片及其他受版权保护的内容，只能参考产品层面的设计。

## 技术栈

- C# 14、.NET 10、WinUI 3、Windows App SDK 2.7（非打包、x64、Windows App SDK 自包含）。
- MVVM 使用 CommunityToolkit.Mvvm，依赖注入使用 Microsoft.Extensions.Hosting。
- EF Core 10 + SQLite；Markdig 1.6；ModelContextProtocol 1.4.2；WebView2；本地打包的 KaTeX/Mermaid；xUnit 测试。
- 包版本统一由 `Directory.Packages.props` 管理，不引入预览版本。
- App 目标框架 `net10.0-windows10.0.26100.0`；Core、Infrastructure 与测试目标 `net10.0`。

## 目录

```text
src/ChatQuay.App/            WinUI 3 外壳、Views、ViewModels、Controls、Services、Strings、Assets/Web
src/ChatQuay.Core/           领域模型、Provider 抽象、会话与生成用例
src/ChatQuay.Infrastructure/ Provider、EF Core 持久化、Windows 凭据管理器、日志、Markdig
tests/ChatQuay.Tests/        单元测试；链接 App 的 .resw 与 XAML 做本地化检查
docs/en, docs/zh-CN/         双语架构与开发文档
```

## 命令

```powershell
dotnet restore ChatQuay.sln
dotnet build ChatQuay.sln -c Debug
dotnet test tests\ChatQuay.Tests\ChatQuay.Tests.csproj -c Debug

dotnet run --project src\ChatQuay.App\ChatQuay.App.csproj -c Debug
```

解决方案构建输出：

```text
src\ChatQuay.App\bin\x64\Debug\net10.0-windows10.0.26100.0\win-x64\ChatQuay.App.exe
```

EF Core 工具使用本地清单（`dotnet-tools.json`）：

```powershell
dotnet tool restore
dotnet tool run dotnet-ef migrations add <Name> --project src\ChatQuay.Infrastructure --startup-project src\ChatQuay.Infrastructure --output-dir Persistence\Migrations
```

## 架构约束

- `ChatQuay.Core` 不得引用 WinUI 或 Windows 专属 API。
- `ChatQuay.Infrastructure` 不得引用 WinUI。各 Provider 的协议差异封装在 `ILlmProvider` 适配器中，通过 `ProviderRegistry` 注册。
- ViewModel 不直接访问数据库或 HTTP，只调用 Core/Infrastructure 服务。
- 工具执行统一走 `IChatTool` 与 `ChatGenerationService` 的循环。ViewModel 不得直接调用工具 HTTP 接口或启动进程。
- MCP 服务器是用户配置的本地进程。不得替用户自动安装、自动批准或运行未知命令。
- 网页搜索密钥通过 `ISecretStore` 保存，禁止写入 SQLite 或日志。
- 所有 I/O 使用异步 API；可能长时间运行的操作接收 `CancellationToken`。禁止阻塞 UI 线程。
- 流式生成使用 `IAsyncEnumerable<ChatStreamEvent>`，禁止等完整响应结束后再显示。
- 整个会话只使用一个 WebView2 实例（`ChatWebView`），不要为每条消息创建 WebView2。
- 聊天 HTML 只来自本地 `Assets/Web`。禁止引入 CDN 或远程脚本/样式。
- 持久化统一走 EF Core；表和列名使用 snake_case。`DateTimeOffset` 列使用 `ChatQuayDbContext` 中的 UTC ticks 转换器，新增时间列时必须沿用。
- 新服务在 `App.BuildHost` 或 Infrastructure 的 DI 扩展中注册，不使用静态服务定位器。

## 国际化

- 英文（`en-US`）是源语言，简体中文（`zh-CN`）同步维护。
- 所有用户可见文本放在 `src/ChatQuay.App/Strings/{culture}/Resources.resw`。禁止在 XAML 或 C# 中硬编码界面文本。
- XAML 使用 `x:Uid`，代码使用 `ILocalizer`。
- 两份 resw 的键必须同步。测试会检查键一致性、重复键、空值以及 XAML `x:Uid` 覆盖情况。
- MRT 会把 `SaveButton.Content` 这类带点号的键存为层级路径 `SaveButton/Content`。`LocalizationService` 在代码查询时会自动重试斜杠形式；新增仅代码使用的文本时优先使用无点号的扁平键，或依赖该回退逻辑。
- 禁止拼接翻译片段构造句子。使用 `TokenUsageFormat` 这类带占位符的格式字符串。
- 语言设置持久化，并在创建主窗口前通过 `Microsoft.Windows.Globalization.ApplicationLanguages.PrimaryLanguageOverride` 应用。切换语言后需要重启，界面会提示。
- 日期和数字按当前 `CultureInfo` 格式化。

## 安全

- API Key 只通过 `ISecretStore`（Windows 凭据管理器）保存，禁止写入 SQLite、日志、崩溃报告或 UI 状态。
- 使用 `EndpointValidator` 校验用户提供的 Endpoint：只允许绝对 http/https 地址；远程主机必须 HTTPS；禁止凭据、查询参数和片段。
- 只有存在密钥时才发送 `Authorization`。
- 模型输出视为不可信内容。`MarkdownRenderer` 禁用原始 HTML 并过滤危险 URL 协议；WebView2 页面额外使用严格 CSP，并阻止导航、下载和权限请求。CSP 仅为 KaTeX 和 Mermaid 放开内联样式，脚本仍只允许本地文件，`connect-src` 仍为 `none`。未经审查不得削弱这些防护。
- 日志为结构化 JSON 行。记录错误状态与诊断信息，禁止记录密钥。
- 面向用户的错误必须本地化；Provider 原始错误细节只写入日志。

## 代码规范

- 标识符、注释、XML 文档、Commit Message 与文档使用英文。
- 启用 Nullable，使用文件作用域命名空间，C# 缩进 4 个空格。
- 使用 CommunityToolkit.Mvvm 的 partial 属性（`[ObservableProperty] public partial X Y { get; set; }`），不要使用字段；字段会触发 WinUI AOT 警告。
- 改动保持聚焦。没有明确需求时，不新增抽象、依赖或配置。
- SQL 标识符（包括别名）使用全小写下划线命名。
- 除非是完成必需交付物，不主动新增面向用户的文档或脚本。

## 测试

- SSE 解析、Provider 请求/响应、持久化、Endpoint 校验、Markdown 安全与本地化资源变更都需要补充测试。
- Provider 测试使用 `MockHttpMessageHandler`，不得依赖真实 API Key 或网络。
- 持久化测试使用内存 SQLite 连接，并应用真实 EF 迁移。
- 测试项目链接 App 的 XAML 与 resw；新增 `x:Uid` 时必须补充资源，否则 `EveryXamlUidHasMatchingResources` 会失败。

## 依赖与许可证

- 仅使用与 MIT 兼容的许可证。未经明确批准不得引入 GPL 或 AGPL 依赖。
- 新增包前检查许可证，并更新 `THIRD-PARTY-NOTICES.md`。
- 随仓库分发的第三方资源必须保留许可证声明；highlight.js 使用 BSD-3-Clause，KaTeX 与 Mermaid 使用 MIT，均存放在 `Assets/Web`。
- 包版本统一固定在 `Directory.Packages.props`。

## Git

- 使用 Conventional Commits，英文提交信息。示例：`feat: add streaming generation`、`fix: persist partial replies`。
- 未经用户明确要求，不要提交、推送、强制推送或重置。
- 保留用户已有修改；外部修改文件后先重新读取再编辑。

## 已知限制

- 仅提供非打包 x64 构建，尚无 MSIX 打包或安装程序。
- 切换语言后需重启。
- Provider 与模型选择在会话首次发送时快照；新会话使用全局默认值和用户选中的助手。
- 文档附件只提取纯文本；尚未实现 PDF/DOCX/PPTX/EPUB 解析。
- 工具调用与结果为展示而持久化，但在发送给 Provider 的历史中会被移除；MCP 上下文不会持久化。工具执行没有审批对话框。
- MCP 仅支持一个本地 stdio 服务器，没有 HTTP MCP 传输或逐工具审批。
- 远程 Markdown 图片被阻止。本地附加图片通过 data URI 渲染，KaTeX/Mermaid 资源随应用本地打包。
- 会话、Provider 与助手列表使用 `ChatQuayListViewItemStyle`，规避 WinUI 3.3 在鼠标悬停时更新选择指示器导致的访问冲突。除非 Windows App SDK 已包含上游修复，否则保留自定义 Item 模板。
- 运行需要 WebView2 Runtime；Windows App SDK 运行时随应用自包含。
- WinUI 致命异常可能表现为原生 stowed exception（`0xC000027B`）。优先检查 `%LOCALAPPDATA%\ChatQuay\logs\crash.log` 与 `chatquay-*.log`。
