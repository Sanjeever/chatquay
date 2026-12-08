# ChatQuay MyGo 迁移交接

## 1. 任务摘要

将 ChatQuay 重建为 Go + MyGo Native UI 的 macOS 和 Windows 桌面 LLM 聊天客户端。延续现有多服务商和本地工作区能力，重新设计聊天、搜索和设置，并新增用户已确认的全局快捷聊天小窗。实现按可验证的小步提交，停在本地交付。

## 2. 背景

基线提交为 `fa28bacdfff32c535e1b4703026bd82f9a028031`。仓库已移动到 `~/code/go/chatquay`。原客户端使用 Rust、GPUI Kit、SQLite 和系统凭据存储，旧源码、测试与文档可用来核对行为。项目级 GPUI Kit 技能和对应技能锁已移除，已从 MyGo 官方模板安装 `mygo-maintenance` 和 `mygo-native-modules`。应用代码从本次实现会话开始迁移。

## 3. 目标与范围

- **核心聊天。** OpenAI 兼容 Chat Completions、Responses、Anthropic Messages，支持自定义 HTTP(S) 端点、模型发现、临时模型 ID、助手、流式正文和推理、用量、图片与文本附件。支持两个对话独立生成、停止并保留部分回复、编辑、换模型重试、回复版本、对话分支与 Markdown 导出。
- **本地工作区。** 保留草稿和草稿附件、阅读位置、项目指令与资料、标题生成、显式上下文摘要、标题和正文搜索、应用命令、工作区备份和恢复。保留 Tavily、Brave 和用户配置的 MCP stdio，以及会话层工具开关。
- **新桌面体验。** 重做主窗口、服务商与偏好设置、命令与模型选择器、消息详情。加入可配置全局快捷键唤起的小窗，通过同一个会话和草稿打开主窗口。系统、浅色、深色主题和英语、简体中文完整覆盖。
- **交付边界。** Go 版以全新工作区开始。旧数据、旧凭据和旧备份兼容均免除，已有历史版说明可由 Git 追溯。功能范围为本地多服务商客户端，ChatGPT 的账户、云同步、语音、Work 和 Codex 服务不在本期范围。保留本地打包验证。禁止推送、创建 Tag 或发布。

## 4. 技术上下文

- 以 `github.com/egoist/mygo v1.0.0-beta.6` 和 Go 1.27.3 为开始版本，提交 `go.mod` 和 `go.sum`。从同版本官方 `native` 模板取配置，在仓库外生成模板并选取必要文件。按该版本的信号 API 编写 `ui.View`，以 `go tool mygo` 调用固定版本 CLI。现有构建目标为 macOS arm64、macOS amd64 和 Windows amd64。
- 两个窗口均使用 MyGo 原生 `ui` 和 `style`。主窗口和小窗在同一个进程中共享应用服务和会话状态，窗口各自保留焦点与滚动。用 `mygo.GlobalShortcut.Register` 和 `Unregister` 管理小窗快捷键。使用 `ui.List` 处理变高列表，`ui/markdown` 处理可选中且可复制的流式回复，`ui/command` 或同等原生控件承载命令选择器。先验证上游 API，再决定哪些控件需要补充。
- UI 信号仅在主线程写入。启动后台任务前在主线程捕获 `ui.Current()`，通过该上下文的 `Post` 或 `Window.Update` 回到主线程交付结果。网络、SQLite、文件、搜索、附件解码和富内容排版离开界面线程。按会话、分支和生成 ID 路由事件，合并高频更新，保持侧栏和输入可响应。
- SQLite 采用 `database/sql` + `modernc.org/sqlite`，先验证目标平台的 FTS5、WAL 和一致性备份。API 密钥用系统钥匙串或凭据管理器，使用新的 `com.chatquay.desktop.go` 服务命名空间。首选经验证的库或 Go 平台 API，保持应用正常构建可用 `CGO_ENABLED=0`。原生模块技能用于评估必须调用的平台接口。
- 版本和 API 以固定标签为准。主分支示例可能采用其他版本的 API。 [Native UI](https://github.com/egoist/mygo/blob/v1.0.0-beta.6/docs/ui/README.md) · [CLI](https://github.com/egoist/mygo/blob/v1.0.0-beta.6/docs/cli.md) · [Markdown](https://github.com/egoist/mygo/blob/v1.0.0-beta.6/docs/ui/markdown.md) · [虚拟列表](https://github.com/egoist/mygo/blob/v1.0.0-beta.6/docs/ui/list.md) · [SQLite Go 驱动](https://pkg.go.dev/modernc.org/sqlite)

同版本官方 Native 模板已在仓库外生成。macOS arm64 上的 `CGO_ENABLED=0 go test -v ./...` 和 `go tool mygo vet .` 通过，使用 `mygo_nowebview` 标签成功交叉编译出 Windows amd64 PE。项目自身的窗口、系统交互和双平台打包由实现阶段验证。

## 5. 当前实现分析

| 路径 | 可用于迁移的内容 |
| --- | --- |
| `README.zh-CN.md`、`docs/zh-CN/ARCHITECTURE.md` | 用户可见功能、快捷键、工作区的数据和时序约定 |
| `src/model.rs`、`src/store.rs`、`src/store/` | 服务商和助手模型、会话和版本语义、分页、搜索、摘要、备份、草稿及凭据接口 |
| `src/protocol.rs`、`src/generation.rs`、`src/tools.rs` | 三种协议的请求与流事件、取消、模型发现、标题和摘要、工具约束 |
| `src/desktop/` | 搜索跳转、焦点恢复、按对话固定阅读位置、设置和本地化的验收参照 |
| `src/rich.rs`、`tests/rich.rs`、`tests/fixtures/mermaid-gallery.md` | 离线行内与块级公式、Mermaid、可见行图片解码和尺寸上限的行为及测试素材 |
| `tests/workspace.rs`、`tests/fixtures/mcp.rs`、`src/desktop/smoke.rs` | 现有本地测试轨迹、MCP fixture 和打包后冒烟检查 |
| `assets/`、`.github/workflows/desktop.yml`、`scripts/package.mjs` | 原图标和授权字体、现有平台矩阵、打包产物和验证入口 |

## 6. 实现方案

### 界面与交互

这是本地桌面阅读和写作工具。参考 ChatGPT 桌面的连续会话、搜索和小窗，参考 Vercel 的密度、细分隔线和控件状态。按 Refero 的方式定义表面、文字、重点色和交互角色。视觉采用 ChatQuay 灯塔图标、灰绿中性色和独立的工作区布局。 [Refero 设计方法](https://styles.refero.design/design-md/ai-readable-design-systems) · [Refero Vercel 参考](https://styles.refero.design/style/f24daf3a-d43f-4dec-85a9-8ac1d5148a03) · [Vercel Geist](https://vercel.com/geist/introduction) · [ChatGPT 桌面工作区](https://help.openai.com/en/articles/20001276-moving-to-the-new-chatgpt-desktop-app) · [快捷聊天参考](https://help.openai.com/en/articles/9295241-accessing-the-launcher-chatgpt-macos-app)

```text
┌────────────────────┬────────────────────────────────────────────────┐
│ 系统窗口控件       │ 项目 / 对话标题                   详情  ⋯      │
│ ＋ 新对话   搜索  │                                                │
│                    │             本轮提问与附件                     │
│ 项目               │                                                │
│ 置顶               │             可选中的回复正文                   │
│ 最近对话           │             代码、表格、公式、图表             │
│                    │             复制  版本  ⋯                      │
│                    │                                                │
│                    │           ┌────────────────────────┐           │
│                    │           │ 输入和附件预览         │           │
│ 设置               │           │ 模型  附件  工具   发送 │           │
└────────────────────┴───────────┴────────────────────────┴───────────┘
```

| 界面 | 布局和状态 |
| --- | --- |
| **主窗口** | 默认约 1160×790 DIP，最小 620×480。侧栏约 232 DIP，依次放新对话、搜索、项目、置顶和最近会话，设置在底部。阅读列最大约 740 DIP，输入区与阅读列对齐。低于约 900 DIP 时侧栏改为可切换浮层。保留系统标题栏控件、窗口拖动和键盘操作。 |
| **聊天** | 用户提问用窄的右对齐浅底块，助手回复以独立左对齐阅读列呈现。推理折叠，生成时可展开。正文下面在悬停或键盘聚焦时出现复制、版本和菜单，键盘焦点或正在切换时保持可见。模型、用量与工具详情按需打开。新建对话聚焦输入区，选择助手或项目后直接发送，保留空白以容纳输入。 |
| **输入区** | 多行输入随内容增高，到上限后内部滚动。底排有模型选择、添加附件、工具配置、发送或停止。设置中可改发送习惯，默认沿用 macOS ⌘Enter 和 Windows Ctrl+Enter。IME 组字期间提交候选词优先。无服务商时模型入口提供添加动作，发送失败在原处给出恢复动作。 |
| **命令与设置** | ⌘K / Ctrl+K 打开居中的搜索窗口，分组显示对话、正文命中和命令。方向键选中，Enter 执行，Esc 回到原焦点。模型选择按服务商分组，保留最近选择与手输 ID。设置为独立工作区，使用左侧分类和行式表单，覆盖服务商、助手、工具、偏好、数据。 |
| **快捷小窗** | 在当前屏幕唤起约 580 DIP 宽的原生窗口，带模型和简版消息时间线。暂定 macOS ⌘⇧Space、Windows Ctrl+Shift+Space，可重绑或关停，注册冲突时在设置内反馈。默认唤起后焦点在输入区。提供「在主窗口打开」，以相同会话或草稿继续。Esc 先关闭小窗内的菜单或对话框，再隐藏小窗。关闭小窗不取消生成。仅在快捷键功能启用时保持应用可后台唤起，显式退出取消任务并保存草稿。 |

设计令牌集中在 `internal/desktop/theme.go`。颜色是起始值，按真实渲染对比度校验。

| 角色 | 浅色 | 深色 |
| --- | --- | --- |
| 阅读画布 | `#FCFCFA` | `#171C1A` |
| 导航底色 | `#F2F3EF` | `#1C2320` |
| 输入区与浮层 | `#FFFFFF` | `#222A26` |
| 选中与弱背景 | `#E9ECE7` | `#2A342E` |
| 分隔线 | `#D9DDD7` | `#36423B` |
| 主要文字 | `#1B231F` | `#E8EEE9` |
| 次要文字 | `#58635D` | `#ADBAB1` |
| 主要操作及其文字 | `#225F56` / `#FFFFFF` | `#A0DFCA` / `#132821` |
| 焦点环 | `#28796A` | `#82D4BA` |
| 错误及危险操作 | `#A83932` | `#FFA59E` |

- 使用现有授权 Geist 和 Geist Mono。中文回退到各平台系统字体。正文 16/26 DIP，界面文字 13/18 DIP，代码 13/20 DIP。导航行约 32 DIP，工具栏按钮约 32 DIP，输入区行动作约 36 DIP。间距使用 4、8、12、16、24、32 DIP，控件圆角 6–8 DIP，浮层 12 DIP，输入区 14 DIP。使用 1 DIP 分隔线，阴影用于浮层。
- 悬停与按压约 100 ms，菜单和搜索浮层约 140 ms，侧栏约 180 ms，快速减速。动效响应当前操作，可中断。正常输入和工具切换保持布局稳定。流式正文按帧更新，用户离开末尾时保持可见锚点并显示「跳到最新」。跟随系统减少动态效果，关闭位移、缩放和平滑滚动，保留即时状态反馈。
- 主要与次要文字验证至少 4.5:1，对理解必需的控件轮廓和焦点验证至少 3:1。图标按钮有可访问名称，状态有文本或形状可辨，重绘与会话切换不抢焦点。用键盘、VoiceOver、Windows Narrator 和中文 IME 在原生窗口检查核心流程。对宽、窄窗口，深浅主题和常见 DPI 保留本地对照截图。

### 应用结构与数据

| 新路径 | 职责 |
| --- | --- |
| `main.go`、`go.mod`、`go.sum`、`mygo.json` | 配置模块、CLI 工具和平台资源，建立事件循环与窗口生命周期。模块路径沿用仓库 `github.com/Sanjeever/chatquay`。 |
| `internal/desktop/{app,workspace,composer,transcript,search,settings,companion,theme,i18n}.go` | 窗口和视图、绑定与焦点、可见行渲染、设计令牌与本地化。可按实际规模归并文件。 |
| `internal/workspace/` | 业务模型、服务接口、准备生成、切换会话及版本、摘要、草稿、项目、搜索、导出和备份流程。 |
| `internal/storage/` | SQLite schema、事务、分页、FTS 索引及备份。 |
| `internal/provider/`、`internal/generation/` | 协议适配和事件解码，按对话并发、停止、持久化、上下文构造和工具循环。 |
| `internal/tools/`、`internal/credentials/`、`internal/rich/` | 已配置工具的边界，系统凭据实现，附件和原生富内容。 |

新的数据库用独立应用数据目录、`chatquay-go.sqlite` 文件和 `PRAGMA application_id` 区分产品代际，以 `user_version=1` 起步。保留隔离工作区入口 `CHATQUAY_DATA_DIR` 和 `--workspace <文件>`，后者验证应用 ID 和版本。规范化保存会话、分支、对话内容、附件、项目和资料、助理、服务商、草稿、摘要与设置。消息版本共享已有历史，通过分支和消息关系记录顺序。备份输出到暂存位置，验证完整性后移入目标，恢复创建独立文件。凭据和备份分开处理。

读取历史优先按消息位置或 ID 做有界分页，起始预算参考旧版的 32 条每页、每视口最多 256 条。翻页、切换版本和异步改高后以消息 ID 与视口内偏移恢复位置；尾部跟随以用户实际位置为准。搜索用 FTS5 三元组与适合短查询的路径，确保中文单字和双字能检索。附件正文和像素按需加载。以调用取消、部分回复和事务边界为先，保存本轮实际使用的模型、参数、工具配置和分支。失败持久化使用可恢复状态。

用 MyGo Markdown 的原生扩展点接入离线行内与块级公式及 Mermaid。公式先验证 `github.com/go-tex/math` 的字形、基线和旧 fixture 覆盖，图形先以 `github.com/zkrebbekx/go-mermaid` 验证现有 Mermaid gallery、中文标签及资源上限。两者是评估候选，依照许可证、用例实测和平台构建选型。保留源码复制，图片与渲染产物由内存加载。缺少上游能力时，用小型原生扩展解决实际差距。 [公式候选](https://pkg.go.dev/github.com/go-tex/math) · [Mermaid 候选](https://pkg.go.dev/github.com/zkrebbekx/go-mermaid)

### 迁移与提交顺序

1. 提交技能与交接准备。以 `main` 为基础继续，推荐工作分支 `codex/mygo-migration`。生成原生骨架，固定版本，先用临时 profile 验证窗口、中文输入、两窗口状态、快捷键、Markdown 和变高列表。随新入口更新双语项目 AGENTS，使其描述 Go 实现和迁移期间的实际验证命令。
2. 建立 Go 工作区和凭据适配，做完服务商设置 → 新建会话 → 发送 → 停止 → 重启恢复的纵向链路。按工作区、协议/生成、原生交互分别提交。用 loopback fixture 验证三协议的流、边界、取消和失败。
3. 完成主窗口设计、命令与模型选择、设置、小窗。按焦点导航、共享草稿与两个窗口交互拆分提交。用 `ui.NewTester` 覆盖关键交互。
4. 逐项完成项目、工具、分支和回复版本、搜索、备份、导出与富文本。每项通过使用场景及回归测试后单独提交。旧 Rust 栈在此阶段作为行为参照。
5. 统一到 Go 入口后移除 Rust、GPUI Kit、Cargo 与 Node 打包入口，切换双平台 CI、本地打包验证和双语文档。每次提交用 Conventional Commits，暂存前检查改动范围。CI 构建和本地产物验证属于完成条件，交付停在本地提交。

## 7. 文件影响范围

- 迁移期间修改 `AGENTS.md`、`AGENTS.zh-CN.md`，最终同步 `README.md`、`README.zh-CN.md`、`docs/en/`、`docs/zh-CN/`、`.gitignore`、`THIRD-PARTY-NOTICES.md` 和 `.github/workflows/desktop.yml`。
- 新增 Go 模块、MyGo 配置和业务包。测试随包放置，共用材料从 `tests/fixtures/` 移到合适的 Go `testdata/`。保留原创灯塔和所用授权字体，按 MyGo 打包需要转换资源。
- 切换后通过独立提交移除 `src/` 中的 Rust 实现、Rust 构建和测试入口、`package.json`、`pnpm-lock.yaml` 和 `scripts/package.mjs`。Git 历史、MIT 许可证和现有本地用户文件按原位置保留。

## 8. 约束条件

- 标识符、代码注释、提交用英语。英语默认，简体中文同步。第三方依赖选定时审查许可证和字体授权。
- 保留 HTTP(S) 自定义服务商和拒绝跳转的语义。链接由用户主动打开，Markdown 禁止自动取网络或本地资源。认证信息、请求内容、会话和工具结果不得进入诊断或 CI 日志。
- 工具限于用户已配置并在生成中启用的命令与参数。限制工具轮数、调用数、进程输入输出和结果大小。关闭窗口、切换工作区或退出时，按任务所属关系收尾。
- 目标为两个平台均使用 Native UI。macOS 按原生程序检查。Windows CI 和打包启用 `mygo_nowebview` 构建标签，验证产物在未安装 WebView2 的环境启动。通过 `GOFLAGS=-tags=mygo_nowebview` 向 MyGo 打包传递标签。迁移应用保持单进程、本地 SQLite 和有界后台任务。 [MyGo 窗口文档](https://github.com/egoist/mygo/blob/v1.0.0-beta.6/docs/ui/windows.md#no-webview)

## 9. 验收标准

- [ ] 在全新工作区配置三种协议、发现和临时选模型、发送文本及图片、处理流和推理、停止并保留部分回复。两个对话可独立生成，并能重启查看历史、草稿和版本。
- [ ] 项目、助手、编辑、重试、分支、导出、摘要、搜索、工具、备份恢复按真实流程运行。损坏或过期工作区有明确错误，代码验证事务行为及 API 密钥未进入数据库。
- [ ] 主窗口和快捷小窗共享会话，快捷键冲突、窗口关闭、焦点恢复、重开草稿、同一请求的取消及两窗口同时显示的情况均有验证。
- [ ] 长历史分页期间保留阅读锚点，流式跟随可暂停和恢复，慢服务商不阻塞输入。用长历史和大回复记录首窗口、长列表及流式增高的体验和资源成本。
- [ ] 代码、表格、图片、行内及块级公式、Mermaid gallery 和长行滚动可正常阅读与复制。用 loopback 或拒绝网络的场景验证离线富内容。
- [ ] Go 格式统一，`go test ./...` 和 `go vet ./...` 通过，`go tool mygo vet .` 通过。并发关键包在线程检测可用的环境检查。跨平台构建与 CI 上的目标平台检查通过。
- [ ] 在 macOS 和 Windows 实机或可交互图形环境运行原生产物，核对深浅主题、窄窗、缩放、IME、屏幕阅读器和全局快捷键。分开记录离屏验证、交叉编译和实际平台运行。
- [ ] 双语文档、项目规则和第三方声明与 Go 入口一致。本地历史由小步提交组成。

## 10. Agent 注意事项

- 新会话先读本文件、仓库中两项 MyGo 技能和项目指南。后续原生 UI 实作按 Refero 设计参考和这里的视觉规则评审。
- MyGo 版本固定后，优先读同版本源码和文档。双窗口、IME、虚拟列表和富内容先验证实现路径，再确定组件拆分。离屏测试支持输入和状态回归，原生窗口用于验收系统集成与视觉。
- 保留可重复的本地 fixture 和低层行为测试。真实 provider 请求使用用户明确配置，开发和 CI 使用临时 profile、loopback 和本地 MCP fixture。
- 完成每个纵向功能再提交。必要的技术取舍及时告知用户。保留其他工作区改动，发布另行授权。
