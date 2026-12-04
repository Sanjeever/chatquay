# ChatQuay agent guide

Keep this guide and AGENTS.zh-CN.md in sync. ChatQuay is an independent MIT-licensed implementation for macOS and Windows. Use original code and assets. Review the license and update THIRD-PARTY-NOTICES.md before introducing a dependency.

## Boundaries

- Use C++20, CMake 3.24+ and shared Qt 6.8+. Keep Qt Quick and GUI dependencies in `src/desktop`. The portable workspace, SQLite, provider protocols and tools live in `src/native`.
- QML calls the controller. Keep database, file and network access off the GUI thread. Queue bounded pages and incremental text updates. Preserve cancellation and partial answers.
- Preserve historical SQLite migration IDs, foreign keys, sequence ordering, UTC ticks, content JSON and settings keys. Follow existing migration conventions and verify against older data.
- Store secrets in macOS Keychain or Windows Credential Manager using the established targets and encodings. Keep keys, request bodies, tool output and conversations out of diagnostics.
- Accept HTTP and HTTPS for user-configured provider endpoints on any host. Refuse credential-bearing redirects. Keep native Markdown resource loading restricted. Open HTTP(S) links through explicit user actions.
- Launch only the configured MCP executable and arguments for a user-initiated generation. Keep tool calls bounded and execute them in the core.
- English is the initial UI language. Use qsTr and maintain the zh_CN.ts catalog. Write English identifiers, comments and commit messages. Keep bilingual user documentation aligned.

## Build and verify

Use a matching compiler/Qt SDK. From an initialized shell:

```sh
cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release
cmake --build build
ctest --test-dir build --output-on-failure
cmake --install build --prefix dist
```

Run the relevant Qt Test executables or CTest targets for changed behavior. Use temporary profiles, loopback HTTP and local MCP fixtures in automated tests. Test UI behavior offscreen when possible. Keep build outputs and local credentials outside Git. Use Conventional Commits. Commit or publish only as authorized.
