# Architecture

| Location | Responsibility |
| --- | --- |
| `src/desktop` | GPUI Kit workspace, composer, preferences, command search and variable-height message viewport |
| `src/store.rs`, `src/store/` | Versioned SQLite schema, transactional turns, branches, paging, projects, drafts and backup |
| `src/protocol.rs`, `src/generation.rs`, `src/tools.rs` | Provider protocols, cancellable streams, tools, title requests and context summaries |
| `src/rich.rs` | Offline math, Mermaid and bounded attachment decoding |

## Workspace and generation

The GUI thread handles layout and input. Background workers handle SQLite and rich media. Tokio drives HTTP and stdio. A turn saves the user message before sending and captures the conversation path, model and tool settings. Up to two conversations can stream concurrently. Context is paged backwards within the assistant’s budget. Project context and an optional summary belong to the request’s project and conversation path. A turn may execute up to eight tool rounds.

The SSE framer operates on bytes so UTF-8 can span network reads. Text and reasoning batches travel over a bounded channel and apply to their own conversation and generation ID. Stop cancels the pending HTTP or tool operation and saves received content with its effective parameters. Closing the window cancels active requests and flushes pending drafts.

`workspace-v1.sqlite` uses WAL and foreign keys. Each conversation path has an ordered sequence of references to message records. Alternative replies share earlier records, including attachment payloads. A migration assigns existing linear conversations their original path. SQLite backs up the workspace to a staged snapshot, which is checked before it is moved to its destination. Restore creates a separate workspace file. API credentials live under the `ChatQuay Rust` namespace in Windows Credential Manager or macOS Keychain.

Search checks recent history first for frequent terms. Its FTS5 trigram index stores one entry per message record and queries the active path. One- and two-character queries retain literal substring matching.

## Viewport

The viewport reads 32 messages at a time and holds up to 256 rows. The timeline omits attachment payloads. Rich row workers load images when messages approach the viewport. GPUI’s variable-height list anchors scrolling to a message and an offset within it. That position is restored when switching conversations. Tail following pauses while the user reads older messages and resumes when they jump to the latest reply.

Markdown deltas go to GPUI Kit’s incremental text view. Background workers prepare visible rich rows and decode raster attachments. Completed formulas are typeset with RaTeX. Mermaid diagrams are laid out locally and rasterized with resvg. Markdown image resource loading is disabled. Copy and export use the original message text.
