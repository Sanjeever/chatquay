# ChatQuay agent guide

Keep this guide and AGENTS.zh-CN.md in sync. ChatQuay is an independent MIT-licensed implementation for Windows and macOS. Use original code and assets. Verify dependency licenses and update THIRD-PARTY-NOTICES.md when they change.

## Boundaries

- Use the Rust toolchain pinned in rust-toolchain.toml and commit Cargo.lock. Keep GPUI Kit and platform UI adapters in `src/desktop` and `src/main.rs`. Storage, provider protocols, generation, tools and offline rendering belong in the library.
- Keep SQLite, filesystem, network and typesetting work off the GUI thread. Read history in bounded pages. Preserve variable row heights, the visible scroll anchor, tail following, cancellation and partially received replies.
- Version the Rust workspace schema and keep writes transactional. The Qt workspace and its credentials have their own files and namespace.
- Store credentials in macOS Keychain or Windows Credential Manager. Keep credentials, request bodies, conversations and tool results out of diagnostics.
- Accept user-configured HTTP and HTTPS provider endpoints. Refuse redirects. Load generated rich media and user attachments from memory. Open HTTP(S) links only after explicit user interaction.
- Start only the configured MCP program and arguments during a user-initiated generation. Limit tool rounds, calls, subprocess I/O and tool response sizes.
- English is the initial UI language. Keep Simplified Chinese labels and bilingual user docs aligned. Use English for identifiers, comments and commits.

## Build and verify

```sh
cargo fmt --all -- --check
cargo test --locked --all-targets --features desktop-test
cargo build --locked --release --bin chatquay
```

Use temporary profiles, loopback HTTP and local MCP fixtures. Run the GPUI test platform without creating a native window. Use the package scripts to verify the staged executable. Keep data and package output outside Git. Commit or publish only as authorized, using Conventional Commits.
