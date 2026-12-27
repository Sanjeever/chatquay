# ChatQuay agent guide

Keep this guide and AGENTS.zh-CN.md in sync. ChatQuay is an independent MIT-licensed implementation for Windows and macOS. Use original code and assets. Verify dependency licenses and update THIRD-PARTY-NOTICES.md when they change.

## Boundaries

- Use Go 1.27.3 and MyGo v1.0.0-beta.17 as pinned in go.mod. Commit go.mod and go.sum. Keep MyGo UI and window adapters in `internal/desktop`. Keep storage, provider protocols, generation, tool sessions and rendering in their own packages.
- Keep SQLite, filesystem, network and typesetting work off the GUI thread. Read history in bounded pages. Preserve variable row heights, the visible scroll anchor, tail following, cancellation and partially received replies.
- Version the Go workspace schema and keep writes transactional. Use a fresh database and the `com.chatquay.desktop.go` credential namespace.
- Store credentials in macOS Keychain or Windows Credential Manager. Keep credentials, request bodies, conversations and tool results out of diagnostics.
- Accept user-configured HTTP and HTTPS provider endpoints. Refuse redirects. Load generated rich media and user attachments from memory. Open HTTP(S) links only after explicit user interaction.
- Start only the configured MCP program and arguments during a user-initiated generation. Limit tool rounds, calls, subprocess I/O and tool response sizes.
- English is the initial UI language. Keep Simplified Chinese labels and bilingual user docs aligned. Use English for identifiers, comments and commits.

## Build and verify

Development scripts are zero-dependency Node entry points. They require Node 22 or later and pnpm, and apply `CGO_ENABLED` and the Windows `mygo_nowebview` tag themselves.

```sh
pnpm dev     # development build with live reload
pnpm verify  # formatting, tests, vet, macOS race tests and build checks
pnpm build   # package the host platform into dist/mygo; accepts --platform
pnpm smoke   # run --smoke-test against the packaged app
```

Use temporary profiles, loopback HTTP and local MCP fixtures. Run MyGo's offscreen tester and verify platform behavior in native windows. `pnpm smoke` starts the staged executable in a new temporary `CHATQUAY_DATA_DIR`. Keep data and package output outside Git. Commit or publish only as authorized, using Conventional Commits.
