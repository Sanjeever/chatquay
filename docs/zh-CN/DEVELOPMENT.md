# 开发指南

使用 Qt 6.8+ 桌面动态库、CMake 3.24+ 和 C++20 编译器。构建桌面端需要 Qt Base、Declarative、Shader Tools、SVG 和 Linguist Tools。Qt Translations 提供中文系统控件翻译，Qt Image Formats 提供 WebP 解码。Windows 界面使用 Qt Quick Controls 的 FluentWinUI3 样式，macOS 界面使用 macOS 样式。Qt SDK 的编译器和架构须与当前终端的工具链匹配。

## 本机构建

按 [README](../../README.zh-CN.md) 准备平台工具链。`dev` 预设使用 Ninja，在 `build/dev` 中构建 Release 版本。使用独立 Qt 套件时，可设置 `CMAKE_PREFIX_PATH` 环境变量，也可在首次运行 `pnpm dev` 前执行 `pnpm configure "-DCMAKE_PREFIX_PATH=<kit>"`。切换编译器、架构或 SDK 时使用新的构建目录。

`pnpm stage` 调用 Qt 部署工具，整理当前构建产物。`pnpm smoke` 以 `--smoke-test` 参数启动 macOS 的 `dist/ChatQuay.app/Contents/MacOS/ChatQuay` 或 Windows 的 `dist/bin/ChatQuay.exe`，并返回程序退出码。分发时保留完整目录，并在干净系统上验证。向其他用户分发 macOS 应用还需使用自己的 Developer ID 签名并完成公证。

## macOS 通用构建

Mermaid 渲染器需要 Rust 的 `aarch64-apple-darwin` 和 `x86_64-apple-darwin` 两个编译目标。CMake 使用 `lipo` 将两份程序合并为通用二进制文件。

构建 macOS 通用包时，选择同时包含两种架构的 Qt SDK，并设置 `-DCMAKE_OSX_ARCHITECTURES="arm64;x86_64"`。部署目标和 macOS SDK 应与 Qt 套件匹配。本次通用构建使用 Qt 6.8.3、macOS 14.4 SDK，部署目标为 macOS 12.0。安装阶段为本地应用包添加临时签名。

## Windows 目标 SDK

交叉构建 Mermaid 渲染器需要安装 Rust 编译目标 `x86_64-pc-windows-gnu`，并确保 Cargo 能调用 MinGW-w64 链接器。

macOS 交叉构建 Windows 时使用 `cmake/toolchains/mingw-x64.cmake`。MinGW-w64 编译器和 Windows Qt 动态库必须匹配 C 运行库和架构。将 `QT_HOST_PATH` 指向同版本 macOS Qt SDK，`CMAKE_PREFIX_PATH` 指向目标 SDK，`CMAKE_FIND_ROOT_PATH` 包含目标 SDK 和编译器 sysroot。使用独立构建目录、上述工具链文件和 `-DBUILD_TESTING=OFF`。安装阶段使用宿主工具扫描 QML 模块和 PE 导入表，目标 SDK 的 bin 目录须包含传递依赖的 DLL。Windows CI 单独执行原生测试。

## 测试

`pnpm test` 运行当前构建中的 SQLite、协议、MCP 子进程、对话、离屏场景和启动测试。可用 `pnpm test -R desktop_smoke` 单独运行启动测试。测试使用临时数据库、进程内 HTTP 服务和本地 stdio 测试程序。界面测试打开含 1,000 条消息的对话，检查首次读取、向前翻页和实际排版结果。流式测试验证工具结果回传和取消后部分回复落库。运行 `desktop_test` 前设置 `CHATQUAY_TEST_SCREENSHOT` 为 PNG 文件绝对路径，可保存离屏截图。

可选目标 `provider_probe` 使用同一基础 URL 和模型调用三种协议。单独构建该目标，传入 URL、模型两个参数，从安全来源通过标准输入提供密钥。探针使用内存数据库、100 万词元上下文和 high 思考强度，仅报告计数和耗时。CTest 独立于真实服务。

## 修改约定

- QML 负责布局、交互和展示，核心及平台适配器独立于 Qt Quick。
- 修改协议时覆盖分片、工具调用、中断和取消，通过回环地址的测试服务验证。
- SQLite 变更使用带版本的事务迁移，覆盖新库和旧库。保留 UTC ticks、GUID 大小写和历史消息 JSON。
- 英文界面文本使用 `qsTr`。运行 `lupdate src/desktop -no-obsolete -locations none -ts src/desktop/i18n/zh_CN.ts` 更新词条，补全中文后构建，Qt 会嵌入编译后的翻译。
- 使用 `CHATQUAY_DATA_DIR` 指定独立的开发数据库，真实凭据和用户历史应保存在仓库之外。
