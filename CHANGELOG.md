# Changelog

[简体中文](CHANGELOG.zh-CN.md)

## [Unreleased]

### Added

- Connect to Gemini and Ollama natively. Use presets for Azure OpenAI, LM Studio and other compatible providers. Test a model, discover models across pages, save favorites and choose streaming or buffered replies.
- Set separate models for new chats, titles, summaries, writing, images, transcription and embeddings. Disable automatic title requests when preferred.
- Group chats in folders, organize multiple chats at once, archive and restore conversations, and start fresh topics while retaining earlier branches.
- Quote messages, delete a selected range, jump between questions and return to a live reply without losing your reading position.
- Queue and edit follow-ups with attachments during generation. Review pending messages after a restart. The sidebar indicates activity and pending approvals.
- Reuse prompt templates, expand trailing slash commands, translate or proofread selected text and transcribe voice recordings after confirmation.
- Configure per-chat instructions, sampling, memory, history limits, summary prompts and thresholds. Inspect estimated draft size, response timing, token usage and provider cache counts.
- Preview, copy and save attachments. Extract PDF, DOCX, PPTX and XLSX text locally and attach web page text with its URL.
- Index document libraries, search them locally and share cited excerpts per project, assistant or chat. Optional OpenAI-compatible and Ollama embeddings support incremental updates and hybrid ranking.
- Use Streamable HTTP MCP servers with optional bearer tokens alongside stdio. Review individual calls, inspect available tools and continue without tools after a failure.
- Enable reusable Markdown skills and grant Agent access to a chosen folder. Review file operations, executable arguments and command output separately.
- Generate and edit images, restore image prompts, browse the local gallery by date and reuse references. Collapse code blocks or inspect them in native artifact previews.
- Record app shortcuts, configure reading and rendering preferences, start with an empty chat, activate an existing workspace and use native menus, the tray and optional reply notifications.
- Import ChatQuay and Chatbox session text. Export Markdown, text, offline HTML, JSON or all conversation paths in one JSON file. Exports can be canceled.
- Inspect model usage, reclaim unused database space and copy diagnostics without conversation content.

### Changed

- The composer turns pastes over 16 KiB into text attachments by default. Preferences can restore inline insertion.
- Project reference files now travel as user attachments within the input budget. Automatic summaries preserve the newest two exchanges.
- The app and tray share a new Q icon. Light and dark themes use higher contrast for primary actions, with short transitions for controls and panels.
- New chats start with a centered composer that moves below the first message. Add your first provider directly from the composer. Reasoning effort is now under Advanced request options.
- Settings are grouped by General, Models and Workspace. Switch themes directly in Preferences or search for a settings page by name. Search keeps your selection while matching messages load.
- Virtualized chat lists and compact history records reduce work when opening large workspaces and preparing long requests.

### Fixed

- Unrecognized workspaces stay intact. A recovery window offers another file when startup fails.
- Changing a provider URL requires a new key or removal of the old key. New MCP sources require separate authorization. Unauthorized search requests are rejected.
- Empty, interrupted or truncated replies pause delivery. Summaries no longer skip older turns beyond the first page.
- Long model names and drafts leave room for queue and stop controls in Quick Chat. Opening preferences or restoring a draft avoids unnecessary writes.
- Configuration imports merge with the latest saved tools, and memory saves use the submitted text. HTTP errors identify the status without displaying response bodies.
