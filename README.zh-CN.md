# ChatQuay

面向 Windows 的原生 LLM 聊天客户端，使用 C# 14、.NET 10、WinUI 3 与 Windows App SDK 构建。ChatQuay 的产品设计参考 [RikkaHub](https://github.com/re-ovo/rikkahub)，但代码为独立实现，采用 MIT 协议。

[English](README.md) · [架构文档](docs/zh-CN/ARCHITECTURE.md) · [开发指南](docs/zh-CN/DEVELOPMENT.md)

## 当前状态

仓库包含第一个可运行 MVP：WinUI 3 桌面外壳、Provider 配置、流式对话、会话持久化、Markdown 渲染以及中英双语界面。

## 功能

- 原生 WinUI 3 外壳：NavigationView、Mica 背景、浅色/深色/跟随系统主题、可调整大小的聊天布局。
- OpenAI 兼容 Chat Completions Provider：可配置 API 地址、API Key、默认模型和附加模型列表。
- 基于 SSE 的流式响应：增量文本、Token 用量、错误分类与取消。
- 使用 SQLite 和 EF Core 持久化会话：新建、重命名、删除、根据首条消息自动生成标题、重启后恢复。
- 生成过程中可随时停止，已生成的部分文本会保存而不是丢弃。
- Markdown 渲染：标题、列表、表格、引用、行内代码、代码块与本地语法高亮，运行时不依赖公共 CDN。
- 从第一天起支持英文和简体中文，首次启动跟随 Windows 显示语言。
- API Key 保存在 Windows 凭据管理器，不写入 SQLite 或日志。
- 结构化 JSON 行日志与崩溃诊断文件。

## 环境要求

- Windows 11 x64。项目目标最低版本为 Windows 10 1809，但本里程碑只在 Windows 11 上验证过。
- 构建需要 [.NET 10 SDK](https://dotnet.microsoft.com/download/dotnet/10.0)，运行框架依赖输出需要 .NET 10 Desktop Runtime。
- Microsoft Edge WebView2 Runtime（当前 Windows 11 通常已预装）。
- Windows App SDK 运行时随应用输出自包含部署。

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

使用解决方案构建时，可执行文件位于：

```text
src\ChatQuay.App\bin\x64\Debug\net10.0-windows10.0.26100.0\win-x64\ChatQuay.App.exe
```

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

- 数据库：`%LOCALAPPDATA%\ChatQuay\chatquay.db`
- 日志：`%LOCALAPPDATA%\ChatQuay\logs\chatquay-YYYYMMDD.log` 与 `crash.log`
- WebView2 配置：`%LOCALAPPDATA%\ChatQuay\WebView2`
- API Key：Windows 凭据管理器，目标名称为 `ChatQuay/provider:{providerId}`

应用只在向所选 Provider 发送消息时发起网络请求。消息渲染使用本地虚拟主机和严格的内容安全策略；模型返回的原始 HTML 被禁用，链接协议经过过滤。详细诊断写入日志，面向用户的错误信息均经过本地化。

## 架构

```text
ChatQuay.App（WinUI 3、MVVM）
    │
    ├── ChatQuay.Core（net10.0：领域模型、Provider 抽象、用例）
    └── ChatQuay.Infrastructure（Provider、EF Core SQLite、凭据、日志、Markdown）
```

- `ChatQuay.Core` 不依赖 WinUI，具备独立单元测试能力。
- `ChatQuay.Infrastructure` 负责 HTTP 适配、持久化、Windows 凭据管理器、本地 HTML 渲染与日志。
- `ChatQuay.App` 包含 XAML 视图、ViewModel、依赖注入组合，以及单个 WebView2 消息渲染控件。
- 流式生成使用 `IAsyncEnumerable<ChatStreamEvent>`；不同 Provider 的协议差异封装在 `ILlmProvider` 之后。

详细设计见 [docs/zh-CN/ARCHITECTURE.md](docs/zh-CN/ARCHITECTURE.md)。

## 测试

当前测试套件共 75 项，覆盖：

- SSE 解析，包括多行 data、注释与 EOF 刷新。
- OpenAI 兼容请求序列化与流式响应处理。
- HTTP 错误映射、异常响应与取消。
- EF Core 迁移下的 SQLite 持久化、消息顺序、重命名与删除。
- Provider 校验、密钥存储与 Endpoint 规则。
- Markdown HTML 安全与渲染。
- 资源键一致性、重复键检测、XAML `x:Uid` 覆盖、代码本地化调用与空翻译检测。

## 功能限制

- 尚未实现附件、工具调用/Function Calling、MCP、Agent、Skills 与媒体生成。
- Markdown 图片被主动阻止；未实现 LaTeX 与 Mermaid。
- 不支持消息编辑、重新生成与分支。
- 当前 Provider/模型选择是全局的，会话不保存独立的模型快照。
- 切换界面语言需要重启应用，因为 WinUI 不能可靠地重新本地化已加载的 XAML。
- 仅生成非打包 x64 版本，尚无 MSIX 安装包。
- 未接入模型发现接口，模型 ID 需手动填写。

## 许可证

ChatQuay 使用 [MIT 许可证](LICENSE)。第三方依赖许可证见 [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md)。

RikkaHub 仅作为产品与交互参考。其源代码和资源采用 AGPL-3.0，未复制到本仓库。
