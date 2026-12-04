# ChatQuay 开发代理指南

同步维护本文件和 AGENTS.md。ChatQuay 是面向 macOS 和 Windows 的独立 MIT 授权项目。代码和资源应独立实现，引入依赖前核对许可证并更新 THIRD-PARTY-NOTICES.md。

## 模块边界

- 使用 C++20、CMake 3.24+ 和 Qt 6.8+ 动态库。Qt Quick 和 GUI 依赖位于 `src/desktop`，对话业务、SQLite、服务商协议及工具位于 `src/native`。
- QML 调用控制器。数据库、文件和网络 I/O 在工作线程执行。历史消息分页读取，流式文本按增量提交。保留取消和保存部分回复的行为。
- 保留 SQLite 历史迁移 ID、外键、序号、UTC ticks、消息 JSON 和设置键。按现有约定迁移，并用旧数据验证。
- 密钥存放在 macOS 钥匙串或 Windows 凭据管理器，沿用原凭据名称与编码。诊断信息不得包含密钥、请求正文、工具输出或对话。
- 用户配置的服务商端点支持任意主机的 HTTP 和 HTTPS 地址。拒绝携带凭据的重定向，限制原生 Markdown 加载资源。用户点击 HTTP(S) 链接后再交给系统浏览器。
- 用户发起生成时才启动已配置的 MCP 可执行程序，并按参数列表调用。工具在核心层执行，限制调用轮次。
- 首次启动使用英文。界面使用 qsTr 并同步维护 zh_CN.ts。标识符、注释和提交信息使用英文，用户文档中英同步。

## 构建与验证

使用匹配的编译器与 Qt SDK，在已初始化的终端执行以下命令。

```sh
cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release
cmake --build build
ctest --test-dir build --output-on-failure
cmake --install build --prefix dist
```

按变更范围运行对应 Qt Test 或 CTest 目标。自动化验证使用临时数据目录、回环 HTTP 和本地 MCP 测试进程。界面测试优先离屏执行。构建产物和凭据留在 Git 之外。提交采用 Conventional Commits，按用户授权提交或发布。
