# ChatQuay

ChatQuay 是一款支持 macOS 和 Windows 的原生 LLM 桌面客户端，采用 C++20、Qt 6 和 Qt Quick。消息由 Qt 原生文本文档排版，对话、助手和服务商配置保存在本机 SQLite 数据库。

[English](README.md) · [架构](docs/zh-CN/ARCHITECTURE.md) · [开发指南](docs/zh-CN/DEVELOPMENT.md)

## 构建与运行

开发命令使用 Node.js 和 `package.json` 中指定的 pnpm 版本，CI 使用 Node.js 24。本机构建需要 C++20 编译器、带 Cargo 的 Rust 稳定版工具链、CMake 3.24+、Ninja 和 Qt 6.8+ 桌面动态库。macOS 可用 Homebrew 安装原生工具链和 Qt 模块。

```sh
brew install rust cmake ninja qtbase qtdeclarative qttools qtshadertools qttranslations qtimageformats qtsvg
```

Windows 使用 Visual Studio 2022 x64 开发者终端。将 `CMAKE_PREFIX_PATH` 设为匹配的 Qt MSVC 套件目录，并将其 `bin` 目录加入 `PATH`。Qt 组件需包含 Quick Controls、SVG、SQLite 驱动、Linguist Tools、Translations 和 Image Formats。

两个平台都在仓库根目录运行以下命令。

```sh
pnpm dev
```

首次运行会配置 `build/dev`，随后增量编译、部署到 `dist/` 并启动 ChatQuay。分步执行可用 `pnpm configure`、`pnpm build`、`pnpm test`、`pnpm stage` 和 `pnpm smoke`。冒烟测试运行已部署的程序。

首次配置会下载已锁定版本的 JKQTMathText、MD4C 和 Dagre。离线构建时，可将 `FETCHCONTENT_SOURCE_DIR_JKQTPLOTTER`、`FETCHCONTENT_SOURCE_DIR_MD4C` 和 `FETCHCONTENT_SOURCE_DIR_DAGRE` 指向解压后的对应源码目录，并预先运行 `cargo fetch --locked --manifest-path src/desktop/mermaid/Cargo.toml` 缓存渲染器依赖。移动程序时应保留整个安装目录。

## 对话

1. 首次使用时，可以先写问题，再从输入框点击「添加服务商」。保存后可继续发送草稿。已有连接可在「设置 → 服务商」中管理。选择 Chat Completions、Responses 或 Messages，填写 HTTP 或 HTTPS 端点、模型 ID 和可选的 API 密钥。端点可以是基础 URL 或对应协议的完整 URL。
2. 在新对话的输入区分别选择助手和模型。模型列表按服务商分组。在「设置 → 助手」中可以保存系统提示词、首选模型、生成参数和上下文预算。首次发送时，对话会保存一份配置快照。
3. 发送文字、UTF-8 文档或 PNG、JPEG、WebP、GIF 图片。回复以流式显示，停止后保留已收到的部分。消息菜单支持复制、编辑重发、重新生成和从当前位置删除。

思考内容、工具记录和词元用量随回复保存。原生 Markdown 支持列表、表格、标题、链接和围栏代码高亮。打开长对话时读取最近 32 条消息，可按需向前翻页。

助手回复支持离线排版 `$…$` 行内公式和用 `$$…$$` 或 `\[…\]` 标记的独立公式，包括分数、根式、求和与矩阵。标记为 `mermaid` 的代码块支持流程图、时序图、类图、状态图、实体关系图、甘特图、饼图、思维导图、Git 分支图、用户旅程图、时间线和象限图。右键公式或图表可复制源码。复制整条回复或导出 Markdown 也会保留原始写法。

- 按 `Ctrl+K`（macOS 为 `⌘K`）打开或关闭命令面板。侧栏隐藏时，搜索按钮位于工作区顶部。可以搜索对话标题和消息正文，或执行新建对话、切换侧栏（`Ctrl+B` / `⌘B`）、切换主题或动效偏好、选择模型、重命名、置顶、导出 Markdown 和打开设置（`Ctrl+,` / `⌘,`）等命令。用方向键选中结果，按回车执行。侧栏行菜单可置顶、重命名或删除对话。
- 新对话先显示首条消息的开头或附件名。首轮回复完成后，客户端会在后台向同一模型额外请求一次，根据问答片段生成标题。命名失败时保留临时标题。已有对话可在 **重命名 → 生成标题** 中预览模型建议，编辑后点 **保存**。
- 一次可生成一条回复。等待时可以切换对话、搜索或准备带附件的草稿。点击输入框中的「查看回复」按钮即可回到正在生成的对话，查看或停止回复。
- 在已有对话的输入区选择其他模型，可带上完整历史在新对话中继续。要从较早的位置创建分支，在该条消息的菜单选择「从这里新建对话」。从用户提问创建分支后，可点击「用所选模型回答」。
- 将本地文件拖入输入框，或粘贴剪贴板里的截图。将鼠标或文本光标移到代码块中即可看到复制按钮，也可以右键复制。在对话菜单中选择「导出 Markdown」，可保存整段对话的正文、文档附件和内嵌图片。推理和工具记录保留在本地数据库中。

## 工具和偏好设置

时间工具在本地运行。网页搜索支持 Tavily 和 Brave。使用 MCP 时，在偏好设置中填写本地可执行程序和参数，每行一个参数。发送消息后，客户端启动已启用的 stdio 服务，获取工具列表。单次生成最多进行八轮请求，模型可自动调用工具。工具结果参与本轮后续请求，后续对话使用消息正文和附件。

首次启动使用英文。偏好设置提供简体中文和跟随系统、浅色、深色主题，侧栏底部也提供浅色/深色快捷切换按钮。升级时沿用已保存的语言。开启「减少动态效果」可关闭 ChatQuay 的界面过渡动画。ChatQuay 也会遵循操作系统的动效偏好。

## 旧数据

客户端直接打开原有 `chatquay.db`。macOS 路径为 `~/Library/Application Support/ChatQuay`，Windows 路径为 `%LOCALAPPDATA%\ChatQuay`。原生实现识别旧版三次 EF 迁移、消息分段格式和助手配置快照。密钥继续保存在 macOS 钥匙串或 Windows 凭据管理器。设置 `CHATQUAY_DATA_DIR` 可单独指定数据库目录，凭据仍属于当前系统用户。

ChatQuay 源码采用 [MIT 许可证](LICENSE)。Qt 及其依赖使用各自的许可证。[第三方许可说明](THIRD-PARTY-NOTICES.md)
