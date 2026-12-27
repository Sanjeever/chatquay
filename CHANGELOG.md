# Changelog

[简体中文](CHANGELOG.zh-CN.md)

## [Unreleased]

### Added

- Check the input budget and estimated draft size, including attachments, in conversation details.

- Choose to start in an empty chat without opening existing drafts or creating duplicates on every launch.

- See generating chats, queued counts and pending approvals in the sidebar.

- Show message times and token totals in the transcript. Reply details include time to first output and total generation time.

- Search indexed documents locally and preview a section without contacting a model. Hybrid search ranks sections found by both methods higher.

- Review individual MCP calls and finish a reply without tools after a failure, skipping remaining calls.

- Translate or proofread a draft, message or selected Markdown. Review and edit results before applying them.

- Export all topics and branches to one JSON file or cancel an export from the composer.

- Paste text over 16 KiB as an attachment by default, or keep it inline in Preferences. Tab expands trailing slash commands without replacing prior draft text.

- Star models to keep them at the top of model pickers across restarts.

- Link knowledge libraries to a project. Project documents now enter the chat as reference attachments.

- Request non-streaming replies including tool calls and see provider cache usage in reply details.

- Allow one chosen Agent executable, review each invocation and its output separately, and inspect written files in tool details.

- Inspect, copy and save code blocks in a separate artifact viewer with native Markdown, Mermaid and HTML text previews.

- Adjust reading size and choose how to display Markdown, code, diagrams, line breaks and math.

- Navigate between questions and load later messages while reading history. Jumping back to a streaming reply shows its latest text.

- Attach web page text and review model requests to read public pages.

- Review token usage by model, reclaim unused space and copy privacy-preserving diagnostics.

- Record or clear app shortcuts, check for conflicts and restore default bindings.

- Record voice drafts locally and send audio to a selected transcription model after confirmation.

- Group chats in folders, filter and organize multiple conversations, and restore archived chats from a virtualized list.

- Reopen a running workspace, use native chat and tray menus, and opt into private background reply notifications.

- Create reusable Markdown skills and grant access to their instructions per assistant or conversation.

- Choose an Agent working folder and review individual file listings, reads and writes before they happen.

- Build optional local vector indexes with OpenAI-compatible or Ollama embeddings and combine semantic and text search.

- Index private document libraries locally, select them per chat or assistant and inspect the source excerpts attached to replies.

- Generate and edit images with compatible providers. Restore prompt drafts, browse the gallery by date, reuse prompts and references, and copy or save originals.

- Preview, copy and save draft or message attachments. Long text opens in pages.

- Extract DOCX paragraphs, PPTX slides and XLSX cell values locally for messages and project documents.

- Attach text-based PDFs to messages and projects with local, page-numbered text extraction.

- Connect to MCP services over Streamable HTTP with optional bearer tokens, JSON and event stream responses.

- Choose separate default models for new chats, titles and summaries, or turn off automatic title requests.

- Save local prompts, insert them at the cursor and expand slash commands with Tab.

- Start a fresh topic and revisit earlier topics and reply branches in the same conversation.

- Configure history length, memory, sampling, tools and automatic summaries for individual chats or reusable assistants.

- Delete individual messages or a range on the active branch while keeping shared history in other branches.

- Quote a message in the active draft and undo the insertion as a single edit.

- Queue, review, edit and remove follow-ups during generation. Pending messages and attachments survive restarts and resume explicitly.

- Set up Azure OpenAI, local models and common compatible providers from presets.

- Test a model before saving its provider. Discovery now preserves manually entered IDs.

- Use Google Gemini with paginated model discovery, image input, thought summaries, signed tool calls and usage totals.

- Connect to Ollama’s native chat and model list APIs, including image input, thinking, tools and token counts.

- Import conversation text from ChatQuay and Chatbox session JSON files in Data settings.

- Export the active conversation branch as plain text, offline HTML or JSON alongside Markdown.

### Changed

- Long text conversations prepare subsequent requests faster and skip file lookups for messages without attachments.

- Add the first provider directly from an empty chat. The neutral light and dark themes use tighter controls, and narrow windows give the Quick Chat shortcut its own line with a reset action.

### Fixed

- Memory saves use the submitted text. Configuration imports merge with the latest saved tools.

- Keep queue and stop controls visible in small Quick Chat windows with long drafts and model names.

- Preserve unrecognized workspace files, including empty SQLite databases. The recovery window lets you select another workspace.

- Discover subsequent pages of Anthropic models and show status-specific connection errors without response bodies.

- Authorize search and individual MCP services from the composer. Newly configured services no longer inherit blanket access. Reply details list tools offered to the model.

- Summaries progress from the previous cutoff without skipping older turns. Automatic summaries keep two recent exchanges intact.

- Incomplete or empty replies pause queued messages and keep any text already received.

- Web search now rejects tool calls when excluded from the conversation’s permitted sources.

- Changing a provider URL requires a new key or explicit removal of the old key before reuse.

- Opening Preferences or restoring a draft no longer schedules unnecessary writes.
