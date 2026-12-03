# Architecture

This document describes the current architecture of ChatQuay. It covers the project boundaries, domain model, provider streaming, tools, persistence, rendering, localization and security decisions.

## Goals

- A real native Windows desktop application using WinUI 3, not a web shell.
- A small modular monolith that keeps provider, tool, MCP and multimodal concerns separated.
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

`Message` stores content as a list of `ContentPart` objects: text, reasoning, image data URIs, extracted document text, and tool calls/results. Messages are persisted as JSON, so new part types do not require a schema change.

`Assistant` holds a reusable system prompt, optional provider/model defaults, generation parameters and a context token budget. A `Conversation` snapshots those values on the first send, so later global or assistant changes do not rewrite history.

`ChatMessage` is the provider-facing projection of a persisted message and contains role and content. `ChatRequest` adds the model, optional generation parameters and tool definitions. `ChatStreamEvent` is a closed set of events:

- `TextDelta`
- `ReasoningDelta`
- `ToolCallStarted`
- `ToolResultReady`
- `UsageUpdated`
- `Completed`
- `Failed`

Cancellation is represented by `OperationCanceledException`, not by a stream event, so a stopped generation is not confused with an error.

## Provider pipeline

1. `ChatViewModel` gathers the provider, model, current messages and tool list.
2. `ChatGenerationService` resolves the adapter through `ProviderRegistry`, maps messages to `ChatMessage` objects, and trims older turns through `ContextWindow`.
3. `OpenAiCompatibleProvider` POSTs to `{baseUrl}/chat/completions` with `stream: true` and `stream_options.include_usage: true`. `AnthropicProvider` POSTs to `{baseUrl}/messages` with `anthropic-version` and streams Messages API events.
4. The response is consumed with `HttpCompletionOption.ResponseHeadersRead`; the body is parsed incrementally by `SseParser`.
5. Each chunk is translated into `ChatStreamEvent`s. Text, reasoning, usage, tool-call deltas, `[DONE]` and Anthropic stop events are handled.
6. HTTP status codes are mapped to `ChatErrorKind` values (`Authentication`, `RateLimit`, `InvalidRequest`, `Server`, `Network`, `InvalidResponse`). Provider error bodies are parsed for diagnostics.
7. When the model requests tools, the loop executes them through `IChatTool`, yields `ToolCallStarted`/`ToolResultReady`, appends the assistant tool call and tool result messages, and requests a follow-up completion. The loop is capped at eight steps.
8. The ViewModel appends deltas to a buffer and pushes rendered HTML to the WebView at most every 80 ms, then persists the final or partial assistant message. Tool call and result parts are persisted for display but stripped from later provider history.

`OpenAiCompatibleProvider` and `AnthropicProvider` are registered through `ProviderRegistry`. `ModelDiscoveryService` calls `/models` for both protocols.

## Persistence

SQLite database at `%LOCALAPPDATA%\ChatQuay\chatquay.db`, accessed through `IDbContextFactory` so every operation uses a short-lived context.

Tables (snake_case):

```text
providers(
  id TEXT PK, name, provider_type, base_url, default_model,
  models_json, created_at INTEGER, updated_at INTEGER)

assistants(
  id TEXT PK (GUID), name, system_prompt, provider_id, model,
  temperature REAL, top_p REAL, max_output_tokens, context_token_limit,
  created_at INTEGER, updated_at INTEGER)

conversations(
  id TEXT PK (GUID), title, created_at INTEGER, updated_at INTEGER,
  assistant_id, provider_id, model_id, system_prompt,
  temperature REAL, top_p REAL, max_output_tokens, context_token_limit,
  is_configured INTEGER)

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
- Disables host objects, script dialogs, swipe navigation, autofill and browser accelerators; keeps the default context menu for copy.
- Enables web messages only for a small, source-checked action protocol (`edit`, `regenerate`, `delete`).
- Denies permission requests, cancels downloads, and blocks navigation outside the virtual host. HTTP(S) links are opened in the default browser.
- Uses a strict CSP: no remote resources, no inline script, no network connections. `img-src` allows `self` and `data:` for local attachments; `style-src` allows inline styles because KaTeX and Mermaid require them.
- Exposes a small JS API (`clear`, `addMessage`, `updateMessage`, `endMessage`, `removeMessage`, `scrollToBottom`, `setLanguage`, `setActionLabels`).

The renderer receives HTML produced by `MarkdownRenderer`. Markdig runs with `DisableHtml()` and unsafe link schemes are replaced. KaTeX renders math delimiters and Mermaid renders `language-mermaid` code blocks from locally bundled assets. This is defense in depth together with the CSP and navigation blocking.

Streaming updates are coalesced in the ViewModel to roughly 12 frames per second, avoiding a full markdown parse and WebView round trip per token. Math and Mermaid rendering runs only for persisted messages and when streaming finishes.

Tool calls are shown in a separate collapsible "Tools" section. Calls and results are persisted as display-only content parts and stripped from later provider requests.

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
- Tool execution is explicit to the turn. The built-in time tool has no side effects; `web_search` uses the configured Tavily or Brave key from Windows Credential Manager; MCP starts only the locally configured stdio command. Tool output is treated as untrusted model input.
- The app performs no background network requests. Provider, search and MCP work happens only during a user-initiated generation.

## Logging and failure handling

- `FileLoggerProvider` writes `%LOCALAPPDATA%\ChatQuay\logs\chatquay-YYYYMMDD.log`, flushing each entry so a crash does not lose the last records.
- `CrashDiagnostics` appends fatal exceptions to `logs\crash.log` independently of DI.
- Fatal WinUI errors can surface as a native stowed exception (`0xC000027B`); check the crash log and Windows Application event log.
- Provider errors become localized InfoBar messages; raw details stay in logs.

## Testing strategy

- Unit tests use `MockHttpMessageHandler`; no network or real credentials.
- SSE parser tests cover multi-line data, comments, CRLF and EOF flush.
- Provider tests cover request shape, streaming order, reasoning, tool calls, usage, error mapping, malformed JSON and cancellation for OpenAI-compatible and Anthropic protocols.
- Tool-loop tests verify execution, result replay and follow-up requests. Context-window tests verify trimming order and image cost.
- Persistence tests use an in-memory SQLite connection and apply real migrations.
- Localization tests load the actual resw files and linked XAML files.
- Markdown tests verify HTML escaping, URL filtering, tables and code fences.

## Tradeoffs and future work

- Conversation generation settings are snapshotted on the first send; new conversations use global defaults and the selected assistant. This avoids rewriting history when global settings change.
- Attachments store images as data URIs inside message JSON. Text documents are extracted to plain text; PDF/DOCX/PPTX/EPUB parsing is future work.
- Tool call and result metadata is persisted for display only and stripped from later provider requests, so tool context is not replayed across turns.
- MCP covers one local stdio server with no per-tool approval. HTTP transports, OAuth and multiple servers are future work.
- Context trimming uses a conservative character-based estimate instead of a model-specific tokenizer.
- The single WebView renders the entire conversation; very long conversations rely on HTML scrolling rather than UI virtualization. A future version may virtualize messages or move to a native message list with per-message renderers.
- No MSIX packaging. The current build is an unpackaged x64 application with a self-contained Windows App SDK.
