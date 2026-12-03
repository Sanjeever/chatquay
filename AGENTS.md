# AGENTS.md

Guidance for coding agents working in this repository. Keep this file and `AGENTS.zh-CN.md` in sync.

## Project

ChatQuay is a native Windows LLM chat client and an independent MIT-licensed implementation.

Do not copy, port, or adapt source code, assets, images, or other copyrighted content from other projects. Respect their licenses; product-level inspiration only.

## Stack

- C# 14, .NET 10, WinUI 3, Windows App SDK 2.7 (unpackaged, x64, self-contained Windows App SDK).
- MVVM with CommunityToolkit.Mvvm, DI with Microsoft.Extensions.Hosting.
- EF Core 10 with SQLite; Markdig 1.6; ModelContextProtocol 1.4.2; WebView2; vendored KaTeX/Mermaid; xUnit.
- Central package management lives in `Directory.Packages.props`. Do not add preview versions.
- Target framework: `net10.0-windows10.0.26100.0` for the app; `net10.0` for Core, Infrastructure and tests.

## Layout

```text
src/ChatQuay.App/            WinUI 3 shell, Views, ViewModels, Controls, Services, Strings, Assets/Web
src/ChatQuay.Core/           Domain models, provider abstractions, conversation/generation use cases
src/ChatQuay.Infrastructure/ Providers, EF Core persistence, Windows Credential Manager, logging, Markdig
tests/ChatQuay.Tests/        Unit tests; linked .resw and XAML files for localization checks
docs/en, docs/zh-CN/         Bilingual architecture and development guides
```

## Commands

```powershell
dotnet restore ChatQuay.sln
dotnet build ChatQuay.sln -c Debug
dotnet test tests\ChatQuay.Tests\ChatQuay.Tests.csproj -c Debug

dotnet run --project src\ChatQuay.App\ChatQuay.App.csproj -c Debug
```

Solution build output:

```text
src\ChatQuay.App\bin\x64\Debug\net10.0-windows10.0.26100.0\win-x64\ChatQuay.App.exe
```

EF Core tooling uses the local manifest (`dotnet-tools.json`):

```powershell
dotnet tool restore
dotnet tool run dotnet-ef migrations add <Name> --project src\ChatQuay.Infrastructure --startup-project src\ChatQuay.Infrastructure --output-dir Persistence\Migrations
```

## Architecture rules

- `ChatQuay.Core` must not reference WinUI or Windows-only APIs.
- `ChatQuay.Infrastructure` must not reference WinUI. Provider wire formats stay behind `ILlmProvider` adapters and are registered through `ProviderRegistry`.
- ViewModels do not perform database or HTTP work directly; they call Core/Infrastructure services.
- Tool execution goes through `IChatTool` and the `ChatGenerationService` loop. ViewModels must not invoke tool HTTP endpoints or processes directly.
- MCP servers are user-configured local processes. Do not auto-install, auto-approve, or run unknown commands on the user's behalf.
- Web search keys use `ISecretStore`; they must never enter SQLite or logs.
- All I/O is async and accepts a `CancellationToken` where it can run long. Never block the UI thread.
- Streaming uses `IAsyncEnumerable<ChatStreamEvent>`; do not buffer a full response before showing it.
- One WebView2 instance renders the whole conversation (`ChatWebView`). Do not create one WebView2 per message.
- The chat HTML comes from local `Assets/Web` files only. Never add a CDN or remote script/style dependency.
- Persistence goes through EF Core. Use snake_case table and column names. `DateTimeOffset` columns use the UTC-ticks value converter in `ChatQuayDbContext`; keep that converter for new timestamp columns.
- Register new services in `App.BuildHost` or the Infrastructure DI extension. Do not use static service locators.

## Internationalization

- English (`en-US`) is the source language; Simplified Chinese (`zh-CN`) is maintained in parallel.
- All user-visible text lives in `src/ChatQuay.App/Strings/{culture}/Resources.resw`. Do not hardcode UI text in XAML or C#.
- XAML uses `x:Uid`; code uses `ILocalizer`.
- Keep both resw files in sync. Tests enforce key parity, duplicate detection, non-empty values and XAML `x:Uid` coverage.
- MRT stores dotted keys such as `SaveButton.Content` as the hierarchy `SaveButton/Content`. `LocalizationService` retries the slash form for code lookups; prefer flat keys for new code-only strings, or rely on this fallback.
- Do not compose sentences from translated fragments. Use format strings with placeholders such as `TokenUsageFormat`.
- Language selection is persisted and applied at startup through `Microsoft.Windows.Globalization.ApplicationLanguages.PrimaryLanguageOverride` before the main window is created. A restart is required after a language change; the UI prompts for it.
- Dates and numbers are formatted with the current `CultureInfo`.

## Security

- API keys only go through `ISecretStore` (Windows Credential Manager). Never store keys in SQLite, logs, crash reports or UI state.
- Validate user-provided endpoints with `EndpointValidator`: absolute http/https only, HTTPS required for remote hosts, no credentials, query or fragment.
- Send `Authorization` only when a key exists.
- Treat model output as untrusted. `MarkdownRenderer` disables raw HTML and filters unsafe URL schemes; the WebView2 page additionally uses a strict CSP and blocks navigation/downloads/permissions. The CSP allows inline styles only because KaTeX and Mermaid need them; scripts stay local and `connect-src` remains `none`. Do not weaken these protections without a review.
- Logs are structured JSON lines. Log error status and diagnostic details, never secrets or full API keys.
- User-facing errors must be localized; raw provider details stay in logs.

## Code conventions

- English identifiers, comments, XML docs, commit messages and documentation.
- Nullable enabled, file-scoped namespaces, 4-space C# indentation.
- Use CommunityToolkit.Mvvm partial properties (`[ObservableProperty] public partial X Y { get; set; }`) rather than generated fields; fields trigger WinUI AOT warnings.
- Keep changes focused. Avoid new abstractions, packages or configuration without a concrete need.
- SQL identifiers are lowercase snake_case, including aliases.
- Do not add user-facing docs or scripts that were not requested unless they complete a required deliverable.

## Tests

- Add tests for changes to SSE parsing, provider request/response handling, persistence, endpoint validation, Markdown safety and localization resources.
- Use `MockHttpMessageHandler` for provider tests; never rely on real API keys or the network.
- Persistence tests use an in-memory SQLite connection and apply real EF migrations.
- The test project links App XAML and resw files; if you add an `x:Uid`, add matching resources or `EveryXamlUidHasMatchingResources` fails.

## Dependencies and licenses

- MIT-compatible licenses only. Do not introduce GPL or AGPL dependencies without explicit approval.
- Check licenses before adding a package and update `THIRD-PARTY-NOTICES.md`.
- Vendored assets must ship their license notice; highlight.js is BSD-3-Clause, and KaTeX/Mermaid are MIT. All are stored locally under `Assets/Web`.
- Package versions are pinned centrally in `Directory.Packages.props`.

## Git

- Conventional Commits, English messages. Examples: `feat: add streaming generation`, `fix: persist partial replies`.
- Do not commit, push, force-push or reset unless the user explicitly asks.
- Preserve user changes; re-read files after edits made outside your session.

## Known constraints

- Unpackaged x64 build only; no MSIX packaging or installer yet.
- Language changes take effect after restart.
- Provider and model selection is snapshotted per conversation on the first send; new conversations use the global defaults and the selected assistant.
- Document attachments extract plain text only; PDF/DOCX/PPTX/EPUB parsing is not implemented.
- Tool call and result metadata is persisted for display but is stripped from provider history; MCP context is not persisted. Tools run without an approval dialog.
- MCP supports one local stdio server; there is no HTTP MCP transport or per-tool approval.
- Remote Markdown images are blocked. Locally attached images render through data URIs, and KaTeX/Mermaid assets are bundled locally.
- Conversation, provider and assistant lists use `ChatQuayListViewItemStyle` to avoid a WinUI 3.3 selection-indicator access violation during pointer hover. Keep the custom item template unless the Windows App SDK version includes the upstream fix.
- WebView2 Runtime must be present; the Windows App SDK runtime is self-contained.
- A fatal WinUI exception can surface as a stowed exception (`0xC000027B`) in native code. Check `%LOCALAPPDATA%\ChatQuay\logs\crash.log` and `chatquay-*.log` first.
