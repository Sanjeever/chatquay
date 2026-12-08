# ChatQuay agent guide

Keep this guide and AGENTS.zh-CN.md in sync. ChatQuay is an independent MIT-licensed implementation for Windows and macOS. Use original code and assets. Verify dependency licenses and update THIRD-PARTY-NOTICES.md when they change.

## Boundaries

- Use Go 1.27.3 and MyGo v1.0.0-beta.6 as pinned in go.mod. Commit go.mod and go.sum. Keep MyGo UI and window adapters in `internal/desktop`. Keep storage, provider protocols, generation, tool sessions and rendering in their own packages.
- Keep SQLite, filesystem, network and typesetting work off the GUI thread. Read history in bounded pages. Preserve variable row heights, the visible scroll anchor, tail following, cancellation and partially received replies.
- Version the Go workspace schema and keep writes transactional. Use a fresh database and the `com.chatquay.desktop.go` credential namespace.
- Store credentials in macOS Keychain or Windows Credential Manager. Keep credentials, request bodies, conversations and tool results out of diagnostics.
- Accept user-configured HTTP and HTTPS provider endpoints. Refuse redirects. Load generated rich media and user attachments from memory. Open HTTP(S) links only after explicit user interaction.
- Start only the configured MCP program and arguments during a user-initiated generation. Limit tool rounds, calls, subprocess I/O and tool response sizes.
- English is the initial UI language. Keep Simplified Chinese labels and bilingual user docs aligned. Use English for identifiers, comments and commits.

## Build and verify

```sh
CGO_ENABLED=0 go test ./...
go vet ./...
go tool mygo vet .
CGO_ENABLED=0 go build ./...
```

Use temporary profiles, loopback HTTP and local MCP fixtures. Run MyGo's offscreen tester and verify platform behavior in native windows. Package with `go tool mygo build`, using `GOFLAGS=-tags=mygo_nowebview` on Windows. Verify the staged executable with `--smoke-test` in a new temporary `CHATQUAY_DATA_DIR`. Keep data and package output outside Git. Commit or publish only as authorized, using Conventional Commits.
