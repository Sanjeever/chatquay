# Development

Use rustup with the pinned toolchain in `rust-toolchain.toml`. Windows x64 builds use the MSVC toolchain and Windows SDK. macOS builds use the system developer tools and target macOS 13 or later. Build on the architecture you intend to package.

Install Node.js 22 or later and the pnpm version in `package.json`. Run these commands from the repository root.

```sh
pnpm run dev
pnpm run check
pnpm run fmt:check
pnpm run lint
pnpm run test
pnpm run build
```

Use `pnpm run fmt` to apply Rust formatting.

## Windows and macOS packages

Install the pinned license generator once with `cargo install cargo-about --version 0.9.3 --locked --features cli`. Run the platform script from the repository root.

| Platform | Command | Package |
| --- | --- | --- |
| Windows x64, PowerShell 7 | `pwsh -File scripts/package-windows.ps1` | `dist/ChatQuay-win-x64.zip` |
| macOS, Apple Silicon | `bash scripts/package-macos.sh` | `dist/ChatQuay-mac-arm64.zip` |
| macOS, Intel | `bash scripts/package-macos.sh` | `dist/ChatQuay-mac-x86_64.zip` |

Packaging builds the release binary, stages the icon and license notices, and invokes `--smoke-test` with a disposable SQLite profile and loopback HTTP service. It verifies model discovery, streamed replies, and offline formula and Mermaid rendering. The macOS package is ad-hoc signed. Public macOS distribution requires Developer ID signing and notarization. The Windows package contains a portable executable and notices.

The Windows build dynamically loads Microsoft's v14 runtime. Install the x64 Visual C++ Redistributable on a clean Windows system before launching the package. [Microsoft download](https://learn.microsoft.com/en-us/cpp/windows/latest-supported-vc-redist)

## Verification

- `cargo test --locked --no-default-features` runs the portable core tests. Loopback fixtures exercise split UTF-8, streaming batches, protocol tool replay and cancellation with persisted text. The SQLite fixture seeds 2,048 messages and verifies paging, search, branching and export.
- The `desktop-test` feature uses GPUI’s in-process test window. Tests exercise Chinese composition and draft switching, variable-height history and logical scroll anchors. Fixtures render formulas and the Mermaid gallery offline.
- GitHub Actions runs these checks and packages each supported architecture. Real-device acceptance covers the native IME candidate UI, DirectWrite/Core Text font fallback, GPU rendering with high DPI and trackpads, file picking, system credential stores, clipboard integration, and launching packages on clean target systems.

Use `CHATQUAY_DATA_DIR` to isolate a development workspace. Use temporary databases and loopback endpoints for reproducible reports. Report actual platform results and distinguish renderer tests from native OS integration checks.
