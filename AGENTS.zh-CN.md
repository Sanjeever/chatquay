# ChatQuay 开发代理指南

同步维护本文件和 AGENTS.md。ChatQuay 是面向 Windows 和 macOS 的独立 MIT 授权项目。使用独立实现的代码和资源。依赖变更时核对许可证并更新 THIRD-PARTY-NOTICES.md。

## 模块边界

- 使用 rust-toolchain.toml 固定的 Rust 工具链，提交 Cargo.lock。GPUI Kit 和平台界面适配位于 `src/desktop` 和 `src/main.rs`。存储、服务商协议、生成、工具和离线渲染位于库中。
- SQLite、文件、网络和排版工作放在后台。历史消息分页读取。保留变高消息、可见滚动锚点、尾部跟随、取消和已接收的部分回复。
- 为 Rust 工作区数据库设置版本，使用事务保持写入一致。Qt 版工作区和凭据保留独立文件及命名空间。
- 凭据保存在 macOS 钥匙串或 Windows 凭据管理器。诊断信息不得包含凭据、请求正文、对话或工具结果。
- 服务商端点支持用户配置的 HTTP 和 HTTPS 地址，拒绝重定向。界面从内存加载生成的富媒体和用户附件。用户主动点击后再打开 HTTP(S) 链接。
- 用户发起生成时才按配置启动 MCP 程序及参数。限制工具轮次、调用数、子进程 I/O 和结果大小。
- 首次启动使用英文。同步维护简体中文界面文字和双语文档。标识符、注释及提交信息使用英文。

## 构建与验证

```sh
cargo fmt --all -- --check
cargo test --locked --all-targets --features desktop-test
cargo build --locked --release --bin chatquay
```

测试使用临时数据目录、回环 HTTP 和本地 MCP 测试进程。GPUI 测试平台离屏运行。使用打包脚本验证暂存的可执行文件。数据和打包产物留在 Git 之外。提交采用 Conventional Commits，按用户授权提交或发布。
