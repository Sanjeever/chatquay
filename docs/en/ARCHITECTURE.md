# Architecture

| Location | Responsibility |
| --- | --- |
| `src/desktop` | GPUI Kit workspace, composer, preferences, command search and variable-height message viewport |
| `src/store.rs` | SQLite schema, snapshots, transactional turns, branching, paging, search and export |
| `src/protocol.rs`, `src/generation.rs`, `src/tools.rs` | Provider protocol adapters, cancellable HTTP streaming, tool orchestration and title requests |
| `src/rich.rs` | Offline math, Mermaid and bounded attachment decoding |

## Workspace and generation

The native GUI thread handles layout and input. SQLite operations and rich media preparation run on background workers. A separate Tokio runtime drives HTTP and stdio. A user turn snapshots its model and assistant in SQLite and stores the user message before streaming. Context pages are read backwards within the assistant’s token budget. A turn may execute up to eight tool rounds and maintains the protocol’s tool replay format.

The SSE framer works on bytes so UTF-8 can arrive across network reads. Text and reasoning updates are batched by time or byte count and sent over a bounded channel. Stop cancels the pending HTTP or tool operation and persists received content. Closing the desktop window during generation uses the same cancellation and save path.

`workspace-v1.sqlite` uses WAL, foreign keys and an ordered conversation/sequence key. The default Windows location is under the local ChatQuay application-data directory. On macOS it is under `~/Library/Application Support/ChatQuay`. `CHATQUAY_DATA_DIR` overrides the directory. The earlier Qt database is a separate file. API credentials use the `ChatQuay Rust` namespace in Windows Credential Manager or macOS Keychain.

## Viewport

The viewport reads 32 messages at a time. Its bounded window holds at most 256 history rows, with pages loaded on either side as the user scrolls. The timeline omits attachment payloads. The rich row worker loads image bytes when a message enters the viewport’s rendering region. GPUI’s variable-height list retains measurements and anchors scroll to an item and an offset within it. Prepending updates item indices without changing the visible message. Tail following pauses when the user scrolls away and resumes when the user jumps to the latest reply.

Markdown deltas go to GPUI Kit’s incremental text view. Background workers prepare visible rich rows and decode raster attachments. Completed formulas are typeset with RaTeX. Mermaid diagrams are laid out locally and rasterized with resvg. Markdown image resource loading is disabled. Copy and export use the original message text.
