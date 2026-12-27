# Architecture

`main.go` starts one MyGo process. Both native windows read the same conversation and draft signals. Screen position, focus and transcript scroll belong to each window. Background operations post results to the main event loop. Conversation, branch and message IDs route updates to the owning thread of conversation even when another conversation is on screen.

## Workspace

Schema 3 stores queued prompts and files separately. Enqueuing clears the submitted draft in the same transaction. Starting a queued turn checks the active branch and queue head, then transfers its attachments and consumes the entry in the turn transaction, preserving any new draft. Automatic delivery is in-memory and starts paused after recovery.

`internal/storage` uses modernc.org/sqlite via `database/sql`. Workspaces use WAL, foreign keys, an application ID and a schema version. One process holds the workspace’s file lock. Prompt, attachment, draft and reply-placeholder writes commit as one turn. Versions share unchanged messages through branch relations. Active workspaces interrupted by a shutdown keep the last persisted reply.

History is read in pages of 32, with up to 256 rows in a displayed window. MyGo’s variable-height list retains visible rows as earlier pages appear and follows the end while the reader remains there. Search indexes full message text using FTS5 trigrams. Queries shorter than three characters use substring matching.

Backups stage a SQLite snapshot with `VACUUM INTO`, verify its application ID, schema version and integrity and then link it into the destination. Restoring creates a new file. API keys use the `com.chatquay.desktop.go` system credential namespace.

## Providers and tools

`internal/provider` builds requests and decodes bounded streams for Chat Completions, Responses and Messages. Provider configuration can add headers, extra body fields, an API key header and per-model capabilities. It supports HTTP(S) endpoints and refuses redirects. `internal/generation` owns cancellation, coalesced updates, checkpoints and the final reply per conversation. Context budgets use model capabilities and an approximate token count. Completed turns are summarized automatically near the window limit.

An enabled tool session starts only the selected MCP servers and search backend. It limits protocol pages, message and response sizes, provider rounds and tool calls. Search credentials use the operating system store. Logs omit credentials, provider payloads, tool results and conversations.

## Rendering

MyGo renders Markdown, code and tables in native UI. ChatQuay typesets TeX and renders Mermaid as in-memory SVGs on workers. It interprets user attachments as UTF-8 text or bounded images. Markdown uses the active window only to open HTTP(S) links after a click.
