# Development

Use a shared Qt 6.8+ desktop SDK, CMake 3.24+ and a C++20 compiler. Install Qt Base, Declarative, Shader Tools, SVG and Linguist Tools for the desktop build. Install Qt Translations for the Chinese platform catalogs and Qt Image Formats for WebP. The GUI uses the FluentWinUI3 style on Windows and the macOS style on macOS. Use a Qt kit built for the compiler and architecture in the active shell.

## Native builds

Set up the platform toolchain as described in the [README](../../README.md). The shared `dev` preset uses Ninja and Release in `build/dev`. With a standalone Qt kit, set the `CMAKE_PREFIX_PATH` environment variable or run `pnpm configure "-DCMAKE_PREFIX_PATH=<kit>"` before `pnpm dev`. Start with a fresh build directory when switching compilers, architectures or SDKs.

`pnpm stage` deploys the current build using Qt's deployment tools. `pnpm smoke` runs `dist/ChatQuay.app/Contents/MacOS/ChatQuay` on macOS or `dist/bin/ChatQuay.exe` on Windows with `--smoke-test` and returns its exit code. Distribute the entire staged tree. Check it on a clean target system. macOS distribution additionally requires your Developer ID signing identity and notarization.

## Universal macOS build

Install the Rust targets `aarch64-apple-darwin` and `x86_64-apple-darwin` for the bundled Mermaid helper. CMake combines both binaries with `lipo`.

For a universal macOS bundle, use a universal Qt kit and configure with `-DCMAKE_OSX_ARCHITECTURES="arm64;x86_64"`. Match the deployment target and macOS SDK to the Qt kit. The Qt 6.8.3 kit used for the universal build targets macOS 12.0 and links against the macOS 14.4 SDK. The native install step applies an ad-hoc signature to the local bundle.

## Windows target SDK

For a cross-build, install the Rust target `x86_64-pc-windows-gnu` for the Mermaid helper and make the MinGW-w64 linker available to Cargo.

The macOS-to-Windows toolchain is `cmake/toolchains/mingw-x64.cmake`. Use a MinGW-w64 compiler and a shared Windows Qt SDK with matching CRT and architecture. Set `QT_HOST_PATH` to a macOS Qt SDK of the same version, `CMAKE_PREFIX_PATH` to the target SDK and `CMAKE_FIND_ROOT_PATH` to the target SDK and compiler sysroot. Specify the toolchain file, a fresh build directory and `-DBUILD_TESTING=OFF`. The install step scans target QML imports and PE dependencies with host tools. It requires the transitive MinGW runtime DLLs in the target SDK's bin directory. Windows CI runs the native tests separately.

## Tests

`pnpm test` runs SQLite, protocol, MCP subprocess, conversation, offscreen scene and startup tests from the current build. Use `pnpm test -R desktop_smoke` to run the startup test alone. Tests use temporary databases, an in-process HTTP server and a local stdio fixture. The scene test opens a thousand-message conversation, checks the initial page, loads older messages and inspects the rendered document. The streaming test saves a partial answer after cancellation and verifies actual tool result replay. To capture the offscreen scene, set `CHATQUAY_TEST_SCREENSHOT` to an absolute PNG path before running `desktop_test`.

An optional `provider_probe` target makes live requests to all three protocols using one base URL and model. Build it explicitly, pass those two arguments and provide the key through standard input redirected from a secret source. It uses an in-memory database, a 1,000,000-token budget and high reasoning effort. It reports counts and elapsed time. CTest never invokes it.

## Changes

- Keep QML focused on interaction, layout and display. Core and platform adapters run without Qt Quick.
- Add provider cases for fragmented streams, tool calls, incomplete replies and cancellation. Use loopback fixtures.
- Change SQLite through transactional, versioned migrations. Exercise an existing database and a fresh database. Preserve UTC ticks, GUID casing and message JSON.
- Add English UI text with `qsTr`. Update `src/desktop/i18n/zh_CN.ts` with `lupdate src/desktop -no-obsolete -locations none -ts src/desktop/i18n/zh_CN.ts`, translate each new message, then build. Qt embeds the compiled catalog.
- Use `CHATQUAY_DATA_DIR` for a separate development database. Keep real credentials and user histories outside the repository.
