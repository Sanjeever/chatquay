# ChatQuay user guide

[简体中文](../zh-CN/GUIDE.md) · [Quick start](../../README.md)

## Providers and models

Open **Settings → Providers**. Presets reset unsaved form values. Use an HTTP or HTTPS base address without credentials or query parameters. Redirects are blocked. Changing the address requires re-entering the key or removing the saved one.

| Provider | Setup |
| --- | --- |
| OpenAI and compatible services | Choose Responses or Chat Completions. DeepSeek, OpenRouter and LM Studio have presets. |
| Anthropic | Use Messages. Discovery reads the provider’s paginated model list. |
| Google Gemini | Use the Gemini API base URL, normally `https://generativelanguage.googleapis.com/v1beta`. On models with thinking levels, set an effort such as `low`. |
| Azure OpenAI | Enter your resource URL ending in `/openai/v1`. Enter deployment names as model IDs. The preset uses Responses and the `api-key` header. Switch to Chat Completions if required. |
| Ollama | The preset uses `http://127.0.0.1:11434`. Discovery lists installed models without downloading weights. For supported models enter `true`, `false` or a thinking level. |

Open **Advanced request options** to set **Reasoning effort**. Leave it blank for the provider default. You can also set custom headers, body fields, key header and prefix, and per-model capabilities. For example, `{"local-model":{"context":32768,"vision":true,"tools":true}}` describes one model. Keep credentials in the dedicated key fields. Turn off **Stream replies** for complete JSON responses.

Discovery adds IDs to the saved list. Star models in the picker or choose **Enter model ID**. **Settings → Default models** separates new chats, titles, summaries, writing, transcription, images and embeddings. An assistant’s preferred model takes precedence for its new chats. Titles and summaries send excerpts to the selected providers. Turn off **Generate titles** for local titles.

## Conversations and writing

Press **Ctrl+K** on Windows or **Cmd+K** on macOS to search. Type a settings page name such as **Reading**, choose a result with the arrow keys and press Enter. The selection stays in place as matching conversations load.

**Manage chats** filters by title and folder. Select chats to archive or move them together. A blank folder removes the grouping. Check **Archived** to restore chats. Search includes archived conversations. Pinned chats appear above folders.

**New topic** keeps the draft, settings and project while starting a fresh message history and summary. Use **Topics and branches** to return. The message menu offers quoting, editing and resending, retrying with another model, reply versions and branching. Delete a message, earlier messages or the selected message and everything after it. Other branches keep shared messages. Summaries covering deleted messages are cleared.

While a reply streams, press the send shortcut or the arrow beside Stop to queue a follow-up. Each chat holds 16 pending messages with up to 128 KiB of text each and supports attachments. Open the queue to edit or remove items. Stopping, failure, truncation, edits, switching branches and restarting pause delivery. Return to the original branch and choose **Resume queue** to continue with current chat settings.

Use the arrows below a long transcript to navigate questions. **Earlier messages** and **Later messages** page through history. **Jump to latest** returns to the live reply. **Settings → Reading** controls font size, timestamps, token totals, code wrapping, line breaks, Markdown, math and Mermaid. Disable Markdown to show original text.

| Task | How to use it |
| --- | --- |
| Reuse prompts | Open the book icon. Insert a template at the cursor or type `/command` at the end of a draft and press Tab. Templates and assistant and project instructions support `{{model}}`, `{{provider}}`, `{{date}}`, `{{time}}` and `{{timezone}}`. |
| Voice input | Choose a compatible transcription model. Use the microphone button to record up to two minutes in memory. **Transcribe** sends audio to the displayed endpoint and inserts editable text. Cancel discards the recording. |
| Translate and proofread | Choose **Translate or proofread** on a message, a Markdown selection or in **Conversation tools**. **Run** sends the text to the writing model. Review before applying or copying. |
| Control context | **Conversation settings** adjusts instructions, sampling, output, window size, recent turns including the current question and shared memory. Set reusable defaults in **Settings → Assistants**. Disabling memory omits global and project memory from new requests. Review previous messages and summaries separately. |
| Summarize | Set a custom prompt and automatic threshold (default 75%). Each request processes up to 64 messages and 64 KiB of text from the previous cutoff. Automatic summaries leave the last two exchanges intact. Cancel above the composer or edit the summary from the conversation menu. |

## Files and knowledge

Drop or attach up to 16 files, 16 MiB each and 32 MiB combined. Text pasted over 16 KiB becomes an attachment by default. Change this in Preferences. Click a filename or image to preview, copy or save. Check what will be sent to the model before submitting.

- UTF-8 text, source code, CSV and PNG, JPEG, WebP or GIF images are supported.
- Text-based PDFs are extracted locally with page numbers, a 1,000-page limit and a 15-second timeout. Scan-only PDFs need OCR first.
- DOCX, PPTX and XLSX files become text. Slides and sheets follow numbered file parts. Cell references and stored values are included without evaluating formulas. Check hidden sheets for private content. Convert legacy Office files first. Saving a document preview writes the extracted text.

Create a library in **Settings → Knowledge** and open **Documents**. Adding a file with the same name asks before updating its sections. Search locally to preview matches. Select libraries in an assistant, conversation or project to share up to five matching excerpts per question within the input budget. Project reference documents travel as attachments. Click a numbered source below a reply to see the excerpt sent. Removing a library clears its index. Shared excerpts remain in the chat.

For optional semantic retrieval, select an OpenAI-compatible or Ollama embedding model. Choose **Build embeddings** and confirm the destination before sending document text. Batches of 16 are saved locally. Run again to resume or update changed sections. Changing models replaces vectors. Enable semantic retrieval in the conversation or assistant to send questions to the embedding provider. Otherwise matching stays local.

## Search, tools and Agent

**Settings → Tools** supports Tavily, Brave, Exa, Perplexity, SearXNG and up to eight MCP services. For stdio, enter a trusted executable and a JSON array of arguments. For Streamable HTTP, enter an endpoint and optional bearer token. Save the server, then save the Tools page.

Grant individual sources from **Conversation tools**. An enabled stdio program starts during generation to discover tools, before the first tool call. Review programs before authorizing them. Changing a program, arguments or endpoint requires a fresh grant. Review each MCP invocation and inspect its arguments, output and links in the transcript. After an error you can skip remaining actions and finish without tools.

- **Attach web page** fetches up to 2 MiB of direct page content. The attachment includes the URL. Remove private query parameters first. A model can propose reading a public page when search is enabled. Each fetch requires confirmation.
- **Settings → Skills** stores a name, description and up to 32 KiB of Markdown. Enable a skill per chat or assistant. The model sees its description and can request the instructions. Skills grant no executable or filesystem permissions.
- **Agent working folder** lets the model propose listings, UTF-8 reads by byte offset and text writes up to 32 KiB. Review the displayed data before granting access. Escape denies a request. Hidden paths and symlinks are excluded. Turn off Agent to revoke access. The folder stays in memory for the current session.
- Program execution starts disabled. Choose one executable in the folder bar. **Programs run with your account permissions and may access the network and files outside the folder.** Review each argument. A run lasts up to 30 seconds with up to 32 KiB of output. Sharing output requires another confirmation. Click the program name to remove it.

## Images and artifacts

Open **Images** from the sidebar. Choose a compatible OpenAI image model, resolution and quality. Adding a PNG, JPEG or WebP reference switches to editing. **Edit image** sends the selected reference and prompt. The provider must return inline raster data. Click a thumbnail to preview, copy or save. The menu reuses a prompt or reference. Prompt drafts persist across restarts.

Use **Open artifact** on completed code blocks to inspect, copy or save source. Markdown, Mermaid and HTML blocks up to 128 KiB offer native previews. The HTML preview extracts readable text. The viewer never executes generated code or loads embedded external resources.

## Desktop controls

**Settings → Preferences** controls language, light/dark/system appearance, send behavior, opening an empty chat, the tray, background reply notifications and the Quick Chat shortcut. Notifications omit conversation titles and message text. **Settings → Shortcuts** records local bindings. Choose **Apply shortcuts** after changing or restoring them.

Opening a running workspace activates its window. Closing the main window hides it when the tray or Quick Chat shortcut is active. Choose **Quit ChatQuay** to exit.

## Data and recovery

Use **Settings → Data** for backups, restoration and JSON imports. Keep backups and exports private. The operating system credential store holds API keys and MCP tokens. Custom fields, tool arguments and local documents may contain private information.

| Format | Contents and limitations |
| --- | --- |
| SQLite backup | Workspace including files, drafts, queue, libraries, images and tool history. Restore to a new file. An unsupported workspace stays unchanged. |
| Configuration JSON | Providers, assistants, projects and tool configuration. Dedicated keys and bearer tokens are excluded. Reconnect local libraries and skills separately. |
| Conversation export | From **Export conversation**, choose Markdown, text, offline HTML or JSON for the current branch. Exports include text and filenames. **All topics and branches (JSON)** includes shared history in each path. Cancel above the composer. |
| Conversation import | **Import JSON** reads ChatQuay exports or a Chatbox session JSON. Each nonempty topic or exported ChatQuay path becomes a separate chat. Imports retain user and assistant text, excluding attachments, system instructions, tool calls, settings and unselected Chatbox forks. Maximum 32 MiB, 256 paths and 50,000 messages per file. |

**Usage** counts reported tokens in retained replies, counting shared messages once. Totals exclude auxiliary requests such as titles and summaries. Reply details include reported cache usage and timing. Compact the workspace to reclaim unused database pages. **Copy diagnostics** includes platform, runtime and database versions and storage sizes.
