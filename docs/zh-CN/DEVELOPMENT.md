# 开发指南

本文档说明如何构建、运行、测试和扩展 ChatQuay。

## 环境要求

- Windows 10 1809+ x64，或 macOS 12+（Apple Silicon 与 Intel）。Windows 构建已在 Windows 11 验证；macOS 构建需要在 macOS 上验证。
- .NET 10 SDK。使用 `dotnet --list-sdks` 检查；解决方案的 `global.json` 允许前滚到最新的 .NET 10 功能带。
- Windows 上需要 Microsoft Edge WebView2 Runtime。Windows 11 通常已包含；WebView 初始化失败时请确认已安装运行时。
- 可访问 NuGet 的网络。如果使用代理，请在 restore 前为当前 shell 配置代理。
- 可选：安装支持 Avalonia 的 IDE 用于调试。使用 .NET CLI 即可完成还原、构建、测试和运行；Avalonia 应用不需要安装 Xcode。

应用是普通桌面可执行程序，不需要开发者模式或 MSIX 证书。

## 首次构建

```powershell
dotnet restore ChatQuay.sln
dotnet build ChatQuay.sln -c Debug
dotnet test tests\ChatQuay.Tests\ChatQuay.Tests.csproj -c Debug
```

App 项目目标框架为 `net10.0`。解决方案构建的 Windows 输出位于：

```text
src\ChatQuay.App\bin\x64\Debug\net10.0\
```

## 运行

```powershell
dotnet run --project src\ChatQuay.App\ChatQuay.App.csproj -c Debug
```

或运行解决方案构建生成的可执行文件：

```powershell
& .\src\ChatQuay.App\bin\x64\Debug\net10.0\ChatQuay.App.exe
```

`dotnet run` 的输出目录可能是 `bin\Debug\...` 而不是 `bin\x64\Debug\...`；只要同目录存在 `Assets\Web` 即可。

首次启动时应用会：

1. 在平台应用数据目录创建 SQLite 数据库并应用迁移。
2. 读取持久化设置，根据系统区域选择 `zh-CN` 或 `en-US`。
3. 如果没有会话，创建第一个空会话。
4. 打开聊天页并初始化原生 WebView 渲染器。

## 配置并验证 Provider

打开 **设置 → Provider → 添加 Provider**：

- 名称：任意显示名称。
- API 地址：例如 `https://api.openai.com/v1`、`https://api.deepseek.com/v1` 或 `http://localhost:11434/v1`。
- API Key：可选。编辑时留空表示保留现有密钥；本地服务可能不需要密钥。
- 默认模型：例如 `gpt-4o-mini`、`deepseek-chat` 或 Ollama 模型名。
- 模型列表：可选，每行一个。

返回聊天页，在顶部选择 Provider/模型并发送消息。预期行为：

- 用户消息立即显示。
- 助手文本流式输出；可使用 **停止** 取消。
- 完整或部分助手消息写入数据库。
- 重启应用后会话与消息恢复。

没有云端密钥时可用 Ollama 做本地测试：启动 Ollama，使用 `http://localhost:11434/v1` 和类似 `llama3.2` 的模型名。明文 HTTP 仅允许回环地址。

## 数据库与迁移

EF Core 工具固定在 `dotnet-tools.json`：

```powershell
dotnet tool restore

dotnet tool run dotnet-ef migrations add <Name> ^
  --project src\ChatQuay.Infrastructure ^
  --startup-project src\ChatQuay.Infrastructure ^
  --output-dir Persistence\Migrations
```

注意：

- `ChatQuayDesignTimeDbContextFactory` 提供设计时 SQLite 连接。
- 不要手工修改生成的迁移文件，除非确有必要。
- 新增时间列时必须沿用 UTC ticks 的 `DateTimeOffset` 转换器，因为 SQLite 无法直接排序 `DateTimeOffset`。
- 应用启动时自动应用迁移，用户无需单独操作。
- 可使用 `sqlite3` 或 SQLite 查看器检查应用数据目录下的 `chatquay.db`，不要提交数据库文件。

## 国际化流程

1. 在 `src/ChatQuay.App/Strings/Resources.resx` 添加英文文本。
2. 在 `src/ChatQuay.App/Strings/Resources.zh-CN.resx` 添加相同键和中文值。
3. XAML 使用 `{loc:Tr MyKey}` 设置文本、占位符、Tooltip 或无障碍属性。键沿用 `SaveButton.Content` 这类带点号的形式。
4. C# 使用 `ILocalizer.Get(key)` 或 `ILocalizer.Format(key, args)`。
5. 运行测试。`LocalizationTests` 会检查键一致性、重复键、空值与 XAML `{loc:Tr}` 覆盖。

测试项目会链接两份 resx 和全部 App `.axaml` 文件，因此这些检查无需启动 UI。

## 日志与诊断

- 结构化日志：应用数据目录下 `logs/chatquay-YYYYMMDD.log`。
- 致命 UI 异常：同一目录下的 `logs/crash.log`。
- WebView 用户数据：Windows 上为应用数据目录下的 `WebView`；删除可重置渲染器配置。
- Debug 构建启用 WebView 开发者工具，可用于检查聊天页。Release 中不要开启。
- API Key 不会写入日志。不要新增打印请求头或凭据内容的日志。

## 常见问题

| 现象 | 原因与处理 |
| --- | --- |
| `dotnet build` 报 XAML `WMC0001` 未知类型 | 通常是同项目存在 C# 编译错误。先修复 C# 错误再构建，XAML 编译器依赖项目程序集。 |
| 应用启动后立即退出或提示缺少运行时 | 安装 .NET 10 Desktop Runtime，或使用 .NET 10 SDK 自带的运行时。检查 `dotnet --list-runtimes`。 |
| 出现 `ErrorWebViewFailed` InfoBar | Windows 上缺少 WebView2 Runtime，或 `Assets\Web` 未复制到可执行文件旁。检查运行时和输出目录。 |
| Provider 校验拒绝 URL | 远程地址使用 HTTPS。HTTP 只允许 `localhost`、`127.0.0.1` 或 `[::1]`；移除查询参数、片段与用户信息。 |
| 模型列表为空 | 在 Provider 对话框中填写默认模型；默认模型始终会加入列表。 |
| 切换语言后界面未立即变化 | 预期行为。应用会提示重启；新语言已持久化并在下次启动应用。 |
| 新增日期列后 SQLite 排序异常 | 为列应用与现有时间列相同的 `DateTimeOffset` 转换器。 |
| 新增 `{loc:Tr}` 后本地化测试失败 | 在两份 resx 中添加匹配资源键。 |

## 手工验证清单

完成 UI 改动前应执行：

1. 启动应用，窗口正常打开（系统窗口边框），无未处理异常。
2. 会话列表显示初始会话；新建、重命名、删除均正常。
3. 添加 Provider，保存并重启，确认配置仍在。
4. 发送消息，确认流式输出、停止、错误 InfoBar，以及 Provider 返回时的 Usage 信息。
5. 重启应用，确认会话与消息恢复。
6. 切换主题，确认原生外壳与聊天渲染器同步变化。
7. 切换语言并确认重启提示；重启后检查所有界面文本与日期格式使用新语言。
8. 确认 SQLite 和日志中没有 API Key。
9. 确认助手消息中的链接在默认浏览器打开，聊天渲染器阻止未知导航、下载与权限请求。

## 代码审查要求

- Core 不得引用 UI、HTTP 与 EF Core 类型。
- ViewModel 不得直接使用仓储或 `HttpClient`。
- 流式生成与数据库操作必须传递取消令牌。
- 未经威胁模型讨论，不得削弱 Markdown 或 WebView 安全设置。
- 行为变更需要补充测试，而不是只为新类添加测试。
- 约定变化时同步更新两种语言和两份 AGENTS 文件。
