# Architecture

ChatQuay has two libraries and one desktop entry point. CMake builds both platforms from the same C++20 sources. Only credential access and deployment use platform-specific code.

| Layer | Responsibility |
| --- | --- |
| `src/native` · `chatquay_core` | SQLite, workspace operations, provider protocols, SSE, Qt Network, tool orchestration, MCP and platform secrets |
| `src/desktop` · `chatquay_ui` | QML views, the asynchronous controller, message list model and native Markdown documents |
| `ChatQuay` | Application paths, language, theme, QML engine and app lifecycle |

## A turn

The controller serializes navigation, history searches and edits on a workspace thread. One generation at a time runs on a separate worker with its own SQLite connection. The GUI routes queued text deltas and completion by conversation ID. Switching views restores the live reply or the selected conversation's draft. Stop signals cancellation independently of navigation.

The workspace snapshots model, provider, assistant and sampling settings together with the first message in a transaction. Editing preserves existing attachments and replaces the suffix of the conversation. History is read backwards through the conversation/sequence index until the estimated context budget is exhausted. The system prompt and most recent user message are preserved. The default budget is 32,000 estimated tokens. Set an assistant budget for longer contexts.

Each protocol produces its own message, image, tool and reasoning representations. The SSE parser retains incomplete lines across byte chunks, including split UTF-8 characters. A round collects fragmented tool arguments by index. The generation service executes the requested tools and constructs the protocol-specific follow-up. Reasoning, text, tool parts and usage are saved for completed or interrupted turns. Search requests and MCP calls run on the worker. MCP uses newline-framed JSON-RPC, initialize/initialized, paginated tools/list and tools/call.

## SQLite compatibility

After the historical migrations, a migration extracts existing message text into `message_bodies`. SQLite triggers and foreign keys maintain it on subsequent edits. Search matches literal substrings in titles and bodies, including CJK text and punctuation in identifiers. The sidebar reads 64 summaries per page ordered by pin, update time and ID. Opening a message hit loads context on both sides of its sequence number.

The tables are `conversations`, `messages`, `assistants`, `providers` and `settings`. The native migrator checks the ordered prefix in `__EFMigrationsHistory`, applies missing historical steps inside one transaction and rejects unfamiliar histories. Existing IDs keep their spelling. New conversation, message and assistant IDs use uppercase GUIDs. Timestamps are 100 ns ticks from 0001-01-01 UTC. Content uses the original lowercase type discriminator and PascalCase payload fields. Unknown settings survive edits.

API credentials retain the targets `ChatQuay/provider:<id>` and `ChatQuay/websearch:<service>`. Keychain stores UTF-8 generic passwords under account `ChatQuay`. Credential Manager stores generic UTF-16 blobs. Network requests use the configured endpoint and reject redirects. Model output has no route to start an arbitrary MCP command.

## Rendering

The message viewport retains measured row heights when offscreen editors are released. A bounded cache of rendered blocks lets returning editors restore rich replies at the current reading width. SQLite pages contain at most 32 displayed rows plus a lookahead row. The worker batches incoming text over 16 ms. The streaming delegate appends pending text on the next animation frame. Completed assistant messages use QTextDocument GitHub Markdown with raw HTML disabled. A document-specific resource loader blocks external resources, and QSyntaxHighlighter colors code fences. Explicit image attachments use restricted raster data URIs. User-activated HTTP(S) links open in the system browser.

MD4C locates completed equations and Mermaid fences in the original Markdown. While following a stream, the delegate can render these before the reply finishes. A single background thread typesets equations with JKQTMathText and XITS and draws basic flowcharts using Dagre and QPainter. For other Mermaid diagrams it sends the block to the bundled mermaid-rs-renderer helper over standard input. Qt SVG rasterizes self-contained output within the reply's image budget. The document resolves generated images in memory and retains their original Markdown for copying.
