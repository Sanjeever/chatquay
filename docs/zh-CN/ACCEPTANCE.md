# 桌面端验收清单

[English](../en/ACCEPTANCE.md) · [使用指南](GUIDE.md) · [验证命令](DEVELOPMENT.md)

起点为 ChatQuay `7b060f2`，对照 [Chatbox Community Edition 固定提交](https://github.com/chatboxai/chatbox/tree/1786dacffc7b6fee002c8616e4f293bebecfb5f2)。起始状态记录本轮改动前的能力。表格列出已实现的验收行为和通过的回归检查。后续行为变化时，同步更新检查项和下方待验证范围。

对照范围包括桌面设置和会话路由、输入区、消息操作、队列与导出测试、服务商定义、会话结构、本地索引、MCP、技能及桌面窗口生命周期。对照关注可观察行为。ChatQuay 使用独立的原生界面与实现。

## 本地检查

在仓库根目录运行 `pnpm verify`。表中测试名省略 `Test` 前缀。macOS 可用 `CGO_ENABLED=0 go test ./internal/desktop -run Queue -count=1` 单独检查队列。使用隔离工作区、回环 HTTP、本地测试程序和临时文件。

| 领域 | 起始状态 | 验收行为 | 已通过的检查 |
| --- | --- | --- | --- |
| 服务商协议 | 部分 | 流式与完整响应、工具调用、保留部分回复和缓存计数 | ProtocolStreams, BufferedTools, IncompleteStreamsKeepPartialText |
| 扩展模型 | 缺失 | Gemini 与 Ollama 发现和生成、工具续传签名、Azure v1 部署 | Gemini, OllamaChat, OllamaIncomplete, AzurePreset |
| 模型配置 | 部分 | 自定义请求头和参数、分页发现、独立测试请求、选择与收藏模型、任务默认值 | RequestCustomization, AnthropicDiscovery, ProviderProbe, ComposerModelPicker, DefaultModelSelection |
| 对话管理 | 部分 | 筛选、批量移动、归档、恢复，保留话题、草稿和项目设置 | Organizer, TopicHistory, ConversationSettings |
| 消息编辑 | 部分 | 引用与撤销、分支与重试、范围删除保留共享消息 | QuoteInDraft, DeleteMessageRange, WorkspaceHistoryAndSnapshot |
| 阅读 | 部分 | 搜索片段、定位提问、恢复阅读锚点和跨页返回实时回复 | TranscriptScrollSavesReadingPosition, ReadingDuringGeneration, WorkspaceHistoryAndSnapshot |
| 对话迁移 | 部分 | 四种格式或全路径导出，事务导入支持的 ChatQuay 和 Chatbox 会话正文 | Export, ExportAllPaths, ImportTopics |
| 输入 | 部分 | 跨窗口草稿、输入法、粘贴长文本、附件预览、语音录制与转写确认 | ComposerSharesDraftAcrossWindows, LongPaste, AttachmentPreview, VoiceDraft |
| 提示词 | 缺失 | 展开末尾指令和变量，应用写作结果前核对 | PromptLibrary, ExpandVariables, WritingReview |
| 发送队列 | 缺失 | 带附件排队，按顺序出队且避免重复，停止、截断、切换分支和重启时暂停 | ComposerQueue, QueueRecoveryAndBranchIsolation, QueueDrainsOnlyAfterCompletedTurn |
| 生成 | 已有 | 多对话独立生成，取消并保留部分回复 | IndependentTurnsAndPartialReply, ToolCallProgress |
| 上下文 | 部分 | 控制记忆范围和历史轮次，预留输出预算，摘要连续推进 | HistoryScope, ContextWindow, SummariesAdvanceWithoutGaps |
| 文件 | 部分 | 本地读取 PDF 和 OOXML，拒绝无效文档，分段读取长文本 | PDFWorker, OfficeAttachments, OfficeFailures, WorkspaceApproval |
| 知识库 | 缺失 | 管理和更新索引，隔离所选资料，向量索引续传、混合排序与保留引用 | KnowledgeRetrieval, LibrarySearch, SemanticRetrieval, SourceAgreement, ProjectLibraryScope |
| 搜索与 MCP | 部分 | 逐来源授权、拒绝重定向、确认后读取网页、stdio 与 Streamable HTTP、错误恢复避免重放 | PerChatTools, WebPage, SearXNGSession, ConfiguredMCP, StreamableHTTP, ContinueWithoutRepeatingTools |
| 技能与 Agent | 缺失 | 按需加载已授权指令，逐次确认文件访问、程序执行和结果分享 | SkillScope, AgentReview, WorkspaceApproval, AgentProgramReview |
| 图片 | 缺失 | 生成、编辑、停止、预览、复用和删除，拒绝仅返回外链的结果 | ImageStudio |
| 展示 | 部分 | 原生 Markdown、公式、Mermaid 和代码，折叠源代码并安全预览 HTML 正文 | MathMetricsAndInlineExtraction, PaddedTableFormulas, MermaidGallery, ArtifactHTML |
| 桌面 | 部分 | 快捷键配置与冲突检查、启动偏好持久化、托盘菜单双语 | ShortcutRecording, EmptyStartKeepsDraft, NativePreferences |
| 外观 | 部分 | 跨视图保留草稿，在 100%、125%、150%、200% 缩放下保留关键操作 | ReadingPreferences, NarrowComposerKeepsActionsVisible, SettingsPagesRender |
| 数据 | 部分 | 恢复备份，拒绝未知文件并保留原件，配置合并，用量去重和诊断内容限制 | ProjectMemoryMigration, PreserveUnsupportedWorkspace, ConfigRoundTrip, MergeLatestToolSettings, UsagePage |

## 平台与服务验收

| 环境 | 已验证 | 待验证 |
| --- | --- | --- |
| Apple 芯片 macOS | 原生主窗口与快捷聊天、共享草稿、隐藏后唤起同一进程、恢复窗口、临时钥匙串凭据往返、通用包、签名、DMG 和打包后冒烟测试 | 真实麦克风、系统通知投递、跨显示器、VoiceOver、Intel 真机 |
| Windows | 已交叉打包 amd64 和 arm64 可执行文件及 NSIS 安装器，构建元数据含 `mygo_nowebview` | Windows 原生安装、启动、升级和卸载，输入法、DPI、托盘、快捷键、通知、音频和凭据管理器 |
| 服务商 | 回环协议服务、模拟音源和本地 MCP 子进程 | 使用授权账户和真实本地模型检查各模型差异、网络故障、配额和计费，检查实际 Chatbox 安装导出的文件 |

使用 `BenchmarkHistoryPage`、`BenchmarkTextHistory` 和 `BenchmarkTranscriptStream` 复测 16,000 条记录中的分页、1,024 条文本上下文与 256 行流式窗口。记录硬件、构建参数和运行次数。离屏帧耗时不含实际屏幕呈现与网络延迟。

排除商业账号、订阅、支付、专有云服务、遥测、营销、商业团队服务、移动端和 Web 客户端。验收不涉及发版、创建标签或远程发布。
