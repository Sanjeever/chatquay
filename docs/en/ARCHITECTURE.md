# Architecture

[简体中文](../zh-CN/ARCHITECTURE.md) · [User guide](GUIDE.md) · [Development](DEVELOPMENT.md)

## Native process and windows

`main.go` starts the MyGo app or serves one PDF extraction over standard input and output. Desktop adapters and views live in `internal/desktop`. A workspace-specific MyGo launch lock forwards activation to a running instance. A file lock protects the database independently. An unsupported workspace opens a recovery window and remains on disk.

The main and Quick Chat windows share conversation signals, models, drafts, pending turns and generation progress. Each window owns its focus and scroll state. Workers deliver results through the window context. The workspace job channel serializes short operations. Network calls, document parsing, indexing and typesetting use separate workers. The main window can stay hidden while background tasks run.

## Storage and history

`internal/storage` uses modernc.org/sqlite through `database/sql`, WAL, an application ID and transactional migrations. The schema version in `store.go` is independent of the app version. Fresh workspaces initialize from `schema.sql` and use the same migrations as existing workspaces. Snapshots use `VACUUM INTO`, validation and a new destination. Credentials use the system namespace `com.chatquay.desktop.go`.

The sidebar loads conversation metadata. A selected conversation loads its full settings and a page of 32 messages. The transcript retains up to 256 variable-height rows. The live reply stays accessible even if paging moves it out of that window. Each branch has a reading anchor and summary cutoff. Branches share message IDs. Removing a range reclaims files and search entries when the last reference disappears.

Ordinary sends commit the prompt, files, reply placeholder and draft removal together. Queue entries have separate attachment storage. The delivery transaction checks the active branch and FIFO head, consumes one entry and leaves the current draft alone. Automatic delivery is never armed by opening a workspace. Recovery marks unfinished generations as interrupted and preserves the last checkpoint.

## Generation and retrieval

`internal/provider` implements Chat Completions, Responses, Anthropic Messages, Gemini and Ollama. HTTP redirects are refused. Streaming and buffered paths preserve tool requests, reasoning and token counts. `internal/generation` limits simultaneous turns to eight, with one per chat. It coalesces text updates, checkpoints partial replies and carries the final request’s context usage separately from cumulative usage across tool rounds.

History preparation reads compact records and fetches attachments on demand. The token estimate reserves output capacity and respects history limits. Summaries advance from the previous cutoff in bounded batches ending on a reply. The latest two exchanges stay outside automatic compression.

Knowledge libraries store document sections with an FTS5 trigram index. Re-indexing updates changed sections and invalidates their vectors. Optional embeddings are normalized float32 vectors identified by provider, endpoint and model. Batches of up to 16 commit independently. Local cosine search keeps five results. Reciprocal rank fusion combines text and semantic matches. The chat model receives quoted JSON excerpts with source labels. The saved reply retains the shared excerpts for review.

## Tools and permissions

`internal/tools` opens selected search and MCP sources during generation. Stdio programs use the configured executable and argument list. Streamable HTTP handles JSON and SSE, carries session identifiers and negotiates protocol versions. The loop allows six provider rounds and sixteen calls, with bounded protocol frames, catalogs and results. A failed action can end the turn or continue with tools disabled. Local skills expose descriptions first and load their Markdown on request.

File operations use an `os.Root` for the user-selected folder and require a decision for each listing, read or write. Text writes stage a sibling file and recheck existing contents before replacement. Executable selection is separate and ephemeral. Each invocation and its output require separate review. **The selected process runs with the user’s operating system permissions.** Directory restrictions on the built-in file tools do not sandbox external programs.

## Content and privacy

`internal/rich` handles bounded attachments, document extraction, thumbnails, TeX and Mermaid. OOXML processing reads ZIP entries through XML decoders without executing formulas. PDF extraction runs in a short-lived child with a deadline and a soft memory target. MyGo renders Markdown, syntax highlighting and tables. HTML previews are text, and embedded links and image URLs do not trigger remote loads. The image gallery pages through thumbnails and reads originals on demand.

`internal/transcript` streams a consistent SQLite snapshot into an atomic export. Import creates new chats from validated user and assistant text. Configuration import remaps provider and server identities and discards local library and skill grants. Shareable diagnostics contain platform, version and storage metadata. Workspace files, backups and transcripts contain private data. Protect them separately from the operating system credential store.
