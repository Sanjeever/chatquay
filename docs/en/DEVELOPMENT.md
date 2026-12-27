# Development

[简体中文](../zh-CN/DEVELOPMENT.md) · [Desktop acceptance matrix](ACCEPTANCE.md)

Use Go 1.27.3 and Node 22 or later with pnpm. `go tool mygo` selects MyGo v1.0.0-beta.17 from go.mod. The macOS build uses the Command Line Tools and targets macOS 13 or later. Windows builds use the `mygo_nowebview` tag and target x64.

The scripts set `CGO_ENABLED` and apply the Windows tag for the Go commands they run, so the same commands work on both systems.

| Command | Action |
| --- | --- |
| `pnpm dev` | Run a development build with live reload |
| `pnpm verify` | Check formatting, run tests, vet, MyGo vet, macOS race tests and a build |
| `pnpm build` | Package the host platform into `dist/mygo` |
| `pnpm smoke` | Run `--smoke-test` against the packaged app |
| `pnpm format` / `pnpm format:check` | Format tracked Go files, or check them without writing |

`pnpm verify` runs gofmt on tracked Go files, `go test ./...`, `go vet ./...`, `go tool mygo vet .`, race tests for storage, generation, provider and tools on macOS, and `go build ./...`. The Go suite uses an offscreen MyGo tester, loopback HTTP and a local MCP subprocess.

## Package

`pnpm build` packages the host platform. On macOS it builds a universal app with ad hoc signing and a disk image. On Windows it builds the executable and NSIS installer. Pass `--platform` to choose another target, for example:

```sh
pnpm build -- --platform darwin/arm64
pnpm build -- --platform windows/amd64
```

Additional MyGo flags go after `--`, such as `pnpm build -- -skip-dmg`.

The Windows target uses `mygo_nowebview` on every build host. Run `pnpm build -- --platform windows/amd64 -skip-installer` to check the executable alone. Building an installer on macOS requires `makensis` on PATH. The output is under `dist/mygo`.

## Run the packaged binary

`pnpm smoke` finds the packaged app under `dist/mygo`, verifies the macOS signature and disk image, and starts the executable with `--smoke-test` and a new temporary `CHATQUAY_DATA_DIR`. The check opens a native window and captures a frame. It requires a staged package from `pnpm build`.

Separate the packaged-window smoke test from the offscreen suite and cross-compiled binaries. Test IME candidate confirmation, assistive technology, DPI and shortcut conflicts in an interactive desktop session. For WebView2 independence, run the Windows package on a Windows system without that runtime.
