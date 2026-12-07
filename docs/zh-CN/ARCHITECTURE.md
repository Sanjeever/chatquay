# 架构

| 位置 | 职责 |
| --- | --- |
| `src/desktop` | GPUI Kit 工作区、输入框、偏好设置、命令搜索和变高消息视口 |
| `src/store.rs` | SQLite 表结构、配置快照、事务、分支、分页、搜索和导出 |
| `src/protocol.rs`、`src/generation.rs`、`src/tools.rs` | 服务商协议适配、可取消 HTTP 流、工具调用和标题请求 |
| `src/rich.rs` | 离线公式、Mermaid 和带资源限制的附件解码 |

## 工作区与生成

界面线程处理布局和输入。SQLite 操作和富媒体准备在工作线程执行。独立的 Tokio 运行时处理 HTTP 和 stdio。发起生成时先保存模型、助手快照和用户消息，再开始流式回复。上下文从最新消息向前分页读取，遵守助手的 Token 预算。每次生成最多执行八轮工具调用，按服务商协议回传工具结果。

SSE 按字节分帧，UTF-8 字符可跨网络读取边界。文本和推理增量按时间或字节数合批，经有界通道传入界面。停止会取消正在进行的 HTTP 请求或工具请求，保存已收到的内容。生成期间关闭窗口也走同一取消和保存流程。

`workspace-v1.sqlite` 使用 WAL、外键和按对话及序号排列的主键。Windows 默认存放在 ChatQuay 的本地应用数据目录下，macOS 默认存放在 `~/Library/Application Support/ChatQuay`。可用 `CHATQUAY_DATA_DIR` 覆盖目录。早期 Qt 数据库保存在独立文件中。API 凭据使用 Windows 凭据管理器或 macOS 钥匙串下的 `ChatQuay Rust` 命名空间。

## 视口

视口每次读取 32 条消息，窗口最多保留 256 条历史，可向两侧加载分页。GPUI 变高列表测量可见区及附近少量行，缓存行高，并锚定当前消息及其内部偏移。向前插入分页时更新索引，当前可见消息保持原位置。用户离开底部后暂停跟随，跳回最新回复时恢复。

Markdown 增量交给 GPUI Kit 的文本视图。后台工作线程为可见行准备富媒体并解码图片附件。公式用 RaTeX 排版，Mermaid 在本地布局后由 resvg 栅格化。Markdown 禁止自动加载图片资源。复制和导出使用原消息文本。
