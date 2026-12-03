# Architecture

This document describes the MVP architecture of ChatQuay. It covers the project boundaries, domain model, provider streaming, persistence, rendering, localization and security decisions.

## Goals

- A real native Windows desktop application using WinUI 3, not a web shell.
- A small modular monolith that can grow toward tools, MCP, agents and multimodal content without rewrites.
- Provider adapters that do not force every API behind one wire format.
- Localization and security treated as architecture, not as later polish.

## System overview

```text
┌──────────────────────────────────────────────────────────────┐
│ ChatQuay.App (WinUI 3)                                       │
│  MainWindow → NavigationView → ChatPage / SettingsPage       │
│  ChatViewModel / SettingsViewModel (CommunityToolkit.Mvvm)   │
│  ChatWebView (one WebView2) ── local HTML/CSS/JS assets       │
└───────────────┬──────────────────────────────────────────────┘
                │ interfaces from Core, implementations from Infrastructure
┌───────────────▼──────────────────────────────────────────────┐
│ ChatQuay.Core (net10.0, no WinUI)                            │
│  Models · Abstractions · ProviderRegistry                    │
│  ConversationService · ChatGenerationService · validation    │
└───────────────┬──────────────────────────────────────────────┘
                │
┌───────────────▼──────────────────────────────────────────────┐
│ ChatQuay.Infrastructure (net10.0)                            │
│  OpenAI-compatible adapter · SSE parser · EF Core SQLite     │
│  Windows Credential Manager · Markdig renderer · JSON logs   │
└──────────────────────────────────────────────────────────────┘
```

## Projects

### ChatQuay.Core

Contains portable domain logic:

- `Models`: `Conversation`, `Message`, `ChatMessage`, `ContentPart`, `ChatRequest`, `ChatStreamEvent`, `ChatError`, `TokenUsage`, `ProviderConfig`, `AppSettings`.
- `Abstractions`: provider, repositories, settings, secrets and Markdown interfaces.
- `Providers`: `ProviderRegistry` routes a stored provider type to a factory; `ProviderService` validates and saves provider configuration.
- `Conversations`: conversation use cases and automatic titles.
- `Generation`: builds a `ChatRequest` from persisted messages and streams provider events.
- `Validation`: base URL rules.

Core has no WinUI, HTTP or EF Core dependency. Its tests are fast and platform independent.

### ChatQuay.Infrastructure

Contains concrete adapters:

- `Providers/OpenAiCompatible`: request serializer, streaming adapter, HTTP error mapping.
- `Providers/Sse`: spec-oriented Server-Sent Events reader.
- `Persistence`: EF Core `ChatQuayDbContext`, entities, repositories, migrations and database initialization.
- `Security`: Windows Credential Manager implementation of `ISecretStore`.
- `Markdown`: Markdig pipeline with raw HTML disabled and link scheme filtering.
- `Logging`: asynchronous structured JSON-lines logger.
- `Storage`: application paths under `%LOCALAPPDATA%\ChatQuay`.
- `DependencyInjection`: service registration for the host.

### ChatQuay.App

WinUI 3 application:

- `MainWindow`: Mica backdrop, custom title bar, NavigationView, DI-resolved pages.
- `Views/ChatPage`: conversation list, provider/model selectors, message surface, composer, error InfoBar.
- `Views/SettingsPage`: language, theme, provider CRUD, current provider/model, about.
- `Dialogs/ProviderEditDialog`: validation and editing of provider fields.
- `Controls/ChatWebView`: the single WebView2 instance and its JS bridge.
- `ViewModels`: presentation state and commands. They call Core services, never repositories or HTTP directly.
- `Services`: localization, settings cache, navigation requests, restart and crash diagnostics.
- `Strings/{en-US,zh-CN}/Resources.resw`: all UI strings.
- `Assets/Web`: local renderer page, styles, script and vendored highlight.js.

## Domain model

`Message` stores content as a list of `ContentPart` objects. The MVP only creates `TextContentPart`, but the abstraction and JSON discriminator leave room for images, audio and tool payloads. Messages are persisted as JSON, so new part types do not require a schema change.

`ChatMessage` is the provider-facing projection of a persisted message and contains only role and content. `ChatRequest` adds the model and optional generation parameters. `ChatStreamEvent` is a closed set of events:

- `TextDelta`
- `UsageUpdated`
- `Completed`
- `Failed`

Cancellation is represented by `OperationCanceledException`, not by a stream event, so a stopped generation is not confused with an error.

## Provider pipeline

1. `ChatViewModel` gathers the provider, model and current messages.
2. `ChatGenerationService` resolves the adapter through `ProviderRegistry` and maps messages to `ChatMessage` objects.
3. `OpenAiCompatibleProvider` POSTs to `{baseUrl}/chat/completions` with `stream: true` and `stream_options.include_usage: true`.
4. The response is consumed with `HttpCompletionOption.ResponseHeadersRead`; the body is parsed incrementally by `SseParser`.
5. Each JSON chunk is translated into `ChatStreamEvent`s. Usage-only chunks and `[DONE]` are supported.
6. HTTP status codes are mapped to `ChatErrorKind` values (`Authentication`, `RateLimit`, `InvalidRequest`, `Server`, `Network`, `InvalidResponse`). Provider error bodies are parsed for diagnostics.
7. The ViewModel appends deltas to a buffer and pushes rendered HTML to the WebView at most every 80 ms, then persists the final or partial assistant message.

The registry allows additional adapters later (Anthropic, Google, local servers with different protocols) without changing the UI or the domain model.

## Persistence

SQLite database at `%LOCALAPPDATA%\ChatQuay\chatquay.db`, accessed through `IDbContextFactory` so every operation uses a short-lived context.

Tables (snake_case):

```text
providers(
  id TEXT PK, name, provider_type, base_url, default_model,
  models_json, created_at INTEGER, updated_at INTEGER)

conversations(
  id TEXT PK (GUID), title, created_at INTEGER, updated_at INTEGER)

messages(
  id TEXT PK (GUID), conversation_id TEXT FK, sequence INTEGER,
  role INTEGER, content_json TEXT, created_at INTEGER,
  model_id, prompt_tokens, completion_tokens, total_tokens,
  UNIQUE(conversation_id, sequence))

settings(key TEXT PK, value TEXT)
```

- Timestamps use a `DateTimeOffset → UTC ticks` value converter because SQLite cannot sort `DateTimeOffset` directly.
- Schema changes are applied with EF Core migrations at startup (`DatabaseInitializer`).
- Deleting a conversation removes its messages in a transaction.
- API keys are not columns in this schema. They live in Windows Credential Manager.

## UI and rendering

The shell follows MVVM:

- Views forward UI events to commands or small code-behind handlers for dialogs and focus behavior.
- ViewModels own state and expose `ObservableCollection` data and `AsyncRelayCommand` commands.
- Services handle persistence, settings and secrets; ViewModels never open a `DbContext` or `HttpClient`.

Only one `ChatWebView` exists for the whole chat surface. The control:

- Loads `https://chatquay.local/chat.html` from a virtual host mapped to `Assets/Web`.
- Disables host objects, web messages, script dialogs, swipe navigation, autofill and browser accelerators; keeps the default context menu for copy.
- Denies permission requests, cancels downloads, and blocks navigation outside the virtual host. HTTP(S) links are opened in the default browser.
- Uses a strict CSP: no remote resources, no inline script, no images, no network connections.
- Exposes a small JS API (`clear`, `addMessage`, `updateMessage`, `endMessage`, `removeMessage`, `scrollToBottom`, `setLanguage`).

The renderer receives HTML produced by `MarkdownRenderer`. Markdig runs with `DisableHtml()` and unsafe link schemes are replaced. This is defense in depth together with the CSP and navigation blocking.

Streaming updates are coalesced in the ViewModel to roughly 12 frames per second, avoiding a full markdown parse and WebView round trip per token.

## Internationalization

- English is the source language; Simplified Chinese is maintained in parallel.
- XAML uses `x:Uid`; code uses `ILocalizer` backed by `Microsoft.Windows.ApplicationModel.Resources.ResourceLoader`.
- First launch maps any `zh-*` system culture to `zh-CN`; all other cultures fall back to `en-US`.
- At startup, before any window or localized page is created, the app sets `Microsoft.Windows.Globalization.ApplicationLanguages.PrimaryLanguageOverride` and the thread cultures.
- Changing language saves the setting and prompts for a restart. This is deliberate: WinUI does not reliably refresh already-loaded XAML resources.
- Tests parse the two resw files and compare keys, duplicates and values, and scan XAML `x:Uid` values for matching resources.
- MRT stores dotted keys such as `SaveButton.Content` as the hierarchy `SaveButton/Content`; `LocalizationService` retries the slash form so code can reuse XAML resource keys.

## Security

- Endpoint validation: absolute URL, http/https only, HTTPS for non-loopback hosts, no user info, query or fragment.
- API keys are retrieved only when a provider request is created; the `Authorization` header is omitted when no key is stored.
- Logs are JSON lines and never include secrets. Provider error details are truncated for diagnostics.
- Markdown is treated as untrusted: raw HTML disabled, unsafe URL schemes replaced, CSP restricts all resources, WebView2 navigation/downloads/permissions blocked.
- The app performs no background network requests. A request occurs only when the user sends a message.

## Logging and failure handling

- `FileLoggerProvider` writes `%LOCALAPPDATA%\ChatQuay\logs\chatquay-YYYYMMDD.log`, flushing each entry so a crash does not lose the last records.
- `CrashDiagnostics` appends fatal exceptions to `logs\crash.log` independently of DI.
- Fatal WinUI errors can surface as a native stowed exception (`0xC000027B`); check the crash log and Windows Application event log.
- Provider errors become localized InfoBar messages; raw details stay in logs.

## Testing strategy

- Unit tests use `MockHttpMessageHandler`; no network or real credentials.
- SSE parser tests cover multi-line data, comments, CRLF and EOF flush.
- Provider tests cover request shape, streaming order, usage, error mapping, malformed JSON and cancellation.
- Persistence tests use an in-memory SQLite connection and apply real migrations.
- Localization tests load the actual resw files and linked XAML files.
- Markdown tests verify HTML escaping, URL filtering, tables and code fences.

## Tradeoffs and future work

- The provider/model selection is global rather than per conversation. This simplifies the MVP; a future version can add a conversation-level snapshot.
- No assistant/system prompt configuration yet.
- Message content JSON is ready for multimodal parts, but the UI and provider adapters only handle text.
- The single WebView renders the entire conversation; very long conversations rely on HTML scrolling rather than UI virtualization. A future version may virtualize messages or move to a native message list with per-message renderers.
- No MSIX packaging. The current build is an unpackaged x64 application with a self-contained Windows App SDK.
