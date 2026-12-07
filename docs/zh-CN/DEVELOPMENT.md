# 开发指南

使用 rustup 安装 rust-toolchain.toml 固定的工具链。Windows x64 使用 MSVC 工具链和 Windows SDK。macOS 使用系统开发工具，最低目标版本为 macOS 13。请在对应架构上构建安装包。

```sh
cargo fmt --all -- --check
cargo check --locked --all-targets --features desktop-test
cargo test --locked --all-targets --features desktop-test
cargo build --locked --release --bin chatquay
```

## Windows 和 macOS 打包

先用 `cargo install cargo-about --version 0.9.3 --locked --features cli` 安装许可证生成器，再从仓库根目录运行平台脚本。

| 平台 | 命令 | 产物 |
| --- | --- | --- |
| Windows x64，PowerShell 7 | `pwsh -File scripts/package-windows.ps1` | `dist/ChatQuay-win-x64.zip` |
| macOS，Apple Silicon | `bash scripts/package-macos.sh` | `dist/ChatQuay-mac-arm64.zip` |
| macOS，Intel | `bash scripts/package-macos.sh` | `dist/ChatQuay-mac-x86_64.zip` |

脚本构建发布版程序，暂存图标和许可证，并运行 `--smoke-test`。测试使用临时 SQLite 工作区和回环 HTTP 服务验证模型发现、流式回复、公式及 Mermaid 离线渲染。macOS 包使用临时签名。公开分发 macOS 应用时需使用 Developer ID 签名并完成公证。Windows 包包含免安装程序和许可证声明。

Windows 程序动态加载 Microsoft v14 运行库。在干净的 Windows 系统启动前，需安装 x64 Visual C++ Redistributable。[Microsoft 下载](https://learn.microsoft.com/zh-cn/cpp/windows/latest-supported-vc-redist)

## 验证

- `cargo test --locked --no-default-features` 运行核心测试。回环服务覆盖跨读边界的 UTF-8、流式合批、协议工具回传及取消后保存正文。SQLite 测试构造 2,048 条消息，验证分页、搜索、分支和导出。
- `desktop-test` 使用 GPUI 进程内测试窗口，覆盖中文组合输入、草稿切换、变高历史和逻辑滚动锚点。公式及 Mermaid 图集使用离线测试数据。
- GitHub Actions 按架构运行检查并生成打包产物。真机验收涉及系统输入法候选窗口、DirectWrite 或 Core Text 字体回退、高 DPI 和触控板下的 GPU 渲染、文件选择器、系统凭据、剪贴板及干净系统上的应用启动。

通过 `CHATQUAY_DATA_DIR` 独立存放开发数据。复现问题时使用临时数据库和回环端点。报告测试实际运行的平台，区分离屏渲染和原生系统集成。
