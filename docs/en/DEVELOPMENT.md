# Development

Use Go 1.27.3. `go tool mygo` selects MyGo v1.0.0-beta.6 from go.mod. The macOS build uses the Command Line Tools and targets macOS 13 or later. Windows builds use the `mygo_nowebview` tag and target x64.

```sh
go fmt ./...
CGO_ENABLED=0 go test ./...
go vet ./...
go tool mygo vet .
go test -race ./internal/storage ./internal/generation ./internal/provider ./internal/tools
```

Set `$env:CGO_ENABLED = '0'` and `$env:GOFLAGS = '-tags=mygo_nowebview'` in PowerShell for Windows checks. The Go suite uses an offscreen MyGo tester, loopback HTTP and a local MCP subprocess.

## Package

On macOS, build a universal ad hoc signed app and disk image.

```sh
CGO_ENABLED=0 go tool mygo build -platform darwin/universal -skip-notarize .
```

On Windows, build the executable and NSIS installer.

```powershell
$env:CGO_ENABLED = '0'
$env:GOFLAGS = '-tags=mygo_nowebview'
go tool mygo build -platform windows/amd64 .
```

MyGo can cross-build the Windows executable and installer on macOS when `makensis` is on PATH. The output is under `dist/mygo`. CI builds and checks platform artifacts without publishing them.

## Run the packaged binary

Set `CHATQUAY_DATA_DIR` to a new temporary directory and pass `--smoke-test` to the staged executable. The check starts a native window and captures a frame. On macOS use the executable within `ChatQuay.app/Contents/MacOS`. On Windows, use the staged executable directly or install the NSIS package first.

Separate the packaged-window smoke test from the offscreen suite and cross-compiled binaries. Test IME candidate confirmation, assistive technology, DPI and shortcut conflicts in an interactive desktop session. For WebView2 independence, run the Windows package on a Windows system without that runtime.
