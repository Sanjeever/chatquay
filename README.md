# ChatQuay

A native Windows LLM chat client built with C# 14, .NET 10, WinUI 3 and the Windows App SDK. ChatQuay is an independent implementation licensed under MIT.

[简体中文](README.zh-CN.md) · [Architecture](docs/en/ARCHITECTURE.md) · [Development](docs/en/DEVELOPMENT.md)

## Status

This repository contains the second milestone: a working WinUI 3 desktop chat client with assistants, multiple provider protocols, reasoning display, attachments, tool calling, web search, MCP, and local math/Mermaid rendering.

## Features

- Native WinUI 3 shell with a NavigationView, Mica backdrop, light/dark/system themes, and a resizable chat layout.
- Providers: OpenAI-compatible Chat Completions and native Anthropic Messages, with custom base URLs, API keys, default models and model discovery through `/models`.
- Assistants: reusable system prompts, default provider/model, temperature, Top P, max output tokens, and a context token budget. Conversations snapshot the chosen settings on the first send.
- Streaming responses over SSE with incremental text, reasoning deltas, token usage, error mapping, cancellation, and partial-answer persistence.
- Message actions: copy, edit and resend a user message, regenerate an assistant reply, or delete a message and everything after it.
- Attachments: images for vision-capable models and text documents. Images are stored as data URIs so they can be replayed and rendered locally.
- Conversations stored in SQLite through EF Core: create, rename, delete, auto-title from the first message, and restore after restart.
- Markdown rendering with headings, lists, tables, block quotes, inline code, fenced code blocks, local syntax highlighting, KaTeX math and Mermaid diagrams. No CDN or remote assets are used by the renderer.
- Tool calling loop with two built-in tools (`get_current_time` and `web_search`) and a local MCP stdio server. Web search supports Tavily and Brave with keys in Windows Credential Manager.
- Context window management: conservative token estimation and trimming of the oldest messages while keeping the system prompt and the newest turn.
- English and Simplified Chinese UI following the Windows display language on first run.
- API keys stored in Windows Credential Manager, never in SQLite or logs.
- Structured JSON-lines logs with crash diagnostics.

## Requirements

- Windows 11 x64. The project targets Windows 10 1809 or newer, but this milestone has only been verified on Windows 11.
- [.NET 10 SDK](https://dotnet.microsoft.com/download/dotnet/10.0) to build, and the .NET 10 Desktop Runtime to run the framework-dependent build.
- Microsoft Edge WebView2 Runtime (preinstalled on current Windows 11 systems).
- The Windows App SDK runtime is deployed self-contained with the application output.

## Build and test

```powershell
dotnet restore ChatQuay.sln
dotnet build ChatQuay.sln -c Debug
dotnet test tests\ChatQuay.Tests\ChatQuay.Tests.csproj -c Debug
```

Run the application:

```powershell
dotnet run --project src\ChatQuay.App\ChatQuay.App.csproj -c Debug
```

A solution build places the executable under:

```text
src\ChatQuay.App\bin\x64\Debug\net10.0-windows10.0.26100.0\win-x64\ChatQuay.App.exe
```

## Configure a provider

1. Open **Settings → Providers → Add provider**.
2. Enter a name, a base URL, an API key (optional for local servers), and a default model.
3. Optionally enter additional model IDs, one per line.
4. Select the provider and model from the chat toolbar.

Common base URLs:

| Service | Base URL |
| --- | --- |
| OpenAI | `https://api.openai.com/v1` |
| DeepSeek | `https://api.deepseek.com/v1` |
| Ollama | `http://localhost:11434/v1` |

Remote endpoints must use HTTPS. Plain HTTP is accepted only for loopback hosts (`localhost`, `127.0.0.1`, `::1`) so API keys are never sent in clear text to a remote host. ChatQuay appends `/chat/completions` to the configured base URL.

## Data, logs and privacy

- Database: `%LOCALAPPDATA%\ChatQuay\chatquay.db`
- Logs: `%LOCALAPPDATA%\ChatQuay\logs\chatquay-YYYYMMDD.log` and `crash.log`
- WebView2 profile: `%LOCALAPPDATA%\ChatQuay\WebView2`
- API keys: Windows Credential Manager, targets named `ChatQuay/provider:{providerId}`

The application makes network requests only when a message is sent to the selected provider. The message renderer is a local virtual host with a strict Content-Security-Policy; raw model HTML is disabled and link schemes are filtered. Diagnostic details are written to logs, while user-facing errors are localized.

## Architecture

```text
ChatQuay.App (WinUI 3, MVVM)
    │
    ├── ChatQuay.Core (net10.0: domain models, provider abstractions, use cases)
    └── ChatQuay.Infrastructure (providers, EF Core SQLite, secrets, logging, Markdown)
```

- `ChatQuay.Core` has no WinUI dependency and is unit tested.
- `ChatQuay.Infrastructure` owns HTTP adapters, persistence, Windows Credential Manager access, local HTML rendering, and logging.
- `ChatQuay.App` contains XAML views, ViewModels, DI composition, and a single WebView2-based message renderer.
- Streaming uses `IAsyncEnumerable<ChatStreamEvent>`; provider-specific wire formats stay behind `ILlmProvider`.

See [docs/en/ARCHITECTURE.md](docs/en/ARCHITECTURE.md) for details.

## Tests

The test suite currently contains 129 tests covering:

- SSE parsing, including multi-line data, comments and EOF flushing.
- OpenAI-compatible and Anthropic request serialization, streamed text, reasoning, tool calls, usage and completion.
- HTTP error mapping, malformed responses, and cancellation.
- Tool loop execution, tool result replay, context trimming, and inline `think` tag parsing.
- SQLite persistence with EF Core migrations, assistants, conversation config snapshots, reasoning, attachments, message ordering, rename/delete and truncation.
- Provider validation, secret handling, endpoint rules, model discovery and web search request formatting.
- Markdown HTML safety and rendering.
- Resource key parity, duplicate detection, XAML `x:Uid` coverage, localizer calls and non-empty translations.

## Limitations

- Document attachments currently extract plain text only; PDF, DOCX, PPTX and EPUB parsing is not implemented. Images are supported for vision-capable models.
- Message branching and multiple saved variants are not implemented. Editing truncates later messages and regeneration replaces the previous reply.
- Tool call and result metadata is persisted for display, but it is not replayed to providers; MCP context is not persisted. Tools run without an approval dialog.
- MCP support covers one local stdio server at a time, configured by command and arguments. HTTP MCP transports, OAuth and per-tool approval are not implemented.
- Web search requires a Tavily or Brave API key and runs through the user's account.
- The context budget uses a conservative character-based estimate rather than a model-specific tokenizer.
- Remote Markdown images are still blocked by the renderer; locally attached images render normally.
- No agents, skills, media generation, or image generation yet.
- Changing the UI language requires an application restart, as WinUI does not reliably re-localize loaded XAML at runtime.
- Only an unpackaged x64 build is produced; there is no MSIX installer yet.

## License

ChatQuay is licensed under the [MIT License](LICENSE). Third-party dependency licenses are listed in [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).
