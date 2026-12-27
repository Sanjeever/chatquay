# ChatQuay

ChatQuay is a native LLM chat client for Windows and macOS, built in Go with MyGo. It keeps conversations, drafts and provider settings in a local SQLite workspace. API keys live in the operating system’s credential store.

[简体中文](README.zh-CN.md) · [Development](docs/en/DEVELOPMENT.md) · [Architecture](docs/en/ARCHITECTURE.md)

## Build and run

The repository pins Go 1.27.3 and MyGo v1.0.0-beta.17. Development scripts require Node 22 or later and pnpm. The same commands work on Windows and macOS.

```sh
pnpm dev     # run the app with live reload
pnpm build   # package the host platform into dist/mygo
pnpm verify  # formatting, tests, vet and build checks
pnpm smoke   # verify the packaged app
```

[Build and package](docs/en/DEVELOPMENT.md)

## Chat

Choose **Translate or proofread** in the message menu, a Markdown selection menu or **Conversation tools**. **Run** sends that text to the writing model (the current chat model by default). Review and edit the result before inserting or copying it.

Summaries advance by up to 64 messages and 64 KiB of message text per request. The editor shows which messages the summary covers. Automatic summaries retain the newest two exchanges. Cancel an in-progress summary above the composer.

Turn off **Stream replies** in a provider form to receive complete JSON responses. Reply details show prompt cache reads and writes when reported. Cached tokens are included in input totals.

Choose **Open artifact** on a completed code block to read, copy or save its source. Markdown, Mermaid and HTML blocks up to 128 KiB also provide a native preview. HTML preview extracts readable text. Generated code never runs in the viewer.

**Settings → Reading** adjusts message size, Markdown, soft line breaks, code wrapping, formulas and Mermaid diagrams. Disable Markdown to read the original reply text.

In long conversations, the arrows below the transcript jump between questions. **Earlier messages** and **Later messages** page through history. While you read, **Jump to latest** returns to the live reply.

In **Settings → Shortcuts**, click a command’s shortcut and press a new combination. Clear unwanted bindings or restore defaults, then choose **Apply shortcuts**. Quick Chat’s system-wide shortcut is in Preferences.

For voice input, select an OpenAI-compatible transcription model in **Settings → Default models**. Use the microphone button to record up to two minutes. **Transcribe** sends the recording to the displayed endpoint and inserts editable text into the draft. **Cancel** discards the recording. Audio stays in memory and is excluded from workspace backups.

**Settings → Default models** selects separate models for new chats, titles and summaries. An assistant’s preferred model takes precedence for new chats. Title and summary requests send conversation excerpts to the selected providers. Turn off **Generate titles** to keep local titles.

Open the book icon in the composer to create, filter, insert or edit saved prompts. Type `/command` in an empty draft and press Tab to expand it. Templates support `{{model}}`, `{{provider}}`, `{{date}}`, `{{time}}` and `{{timezone}}`. Review the draft before sending. A workspace backup includes the library.

Choose **Presets** in a new provider form to fill in the protocol and address for OpenAI, Anthropic, Gemini, DeepSeek, OpenRouter, Ollama or LM Studio. Selecting a preset resets unsaved fields. For **Azure OpenAI**, enter your resource URL ending in `/openai/v1` and use deployment names as model IDs. The preset uses Responses and the `api-key` header. Choose Chat Completions for deployments that require it.

**Test model** sends a short sample to the first model ID in the form. The provider may charge for it. Discovery adds new IDs to the list. After changing the base URL, enter a key for the new destination or remove the saved key.

For **Google Gemini**, use the Gemini API base URL (the default is `https://generativelanguage.googleapis.com/v1beta`) and your API key. Discover chat models or enter a model ID. Leave reasoning effort empty for the model default. Set a level such as `low` on models with thinking levels.

For a local Ollama server, choose **Ollama** in the provider form. The default URL is `http://127.0.0.1:11434`. **Discover models** lists installed models without downloading weights. For a model that supports thinking, set reasoning effort to `true`, `false` or a level supported by the model.

1. Open **Settings → Providers** and add an OpenAI-compatible Chat Completions, Responses or Anthropic Messages endpoint. Enter model IDs or choose **Discover models**. An API key is optional for providers that allow unauthenticated access. **Advanced request options** add headers, extra body fields, an API key header and per-model capabilities such as context size and vision support.
2. Open the model picker in the bottom-right of the composer and select a model, or choose **Enter model ID** to use a model outside the saved list. **Settings → Assistants** saves reusable instructions, a preferred model and generation parameters.
3. Type a message and press ⌘Enter on macOS or Ctrl+Enter on Windows. The composer accepts UTF-8 text files and PNG, JPEG, WebP or GIF attachments. **Stop** saves the received reply. Separate conversations can generate concurrently.

Replies support selectable Markdown, code blocks, tables, formulas and Mermaid. Tool calls appear as expandable cards with arguments, output and source links. Expand **Reasoning** during generation or use the info icon next to the reply model to open its model, token usage and context usage in the side panel. Use the circular-arrow button to regenerate. The message menu supports editing, retrying with a different model, choosing a reply version and branching. The conversation menu offers context summaries. ChatQuay summarizes older turns automatically as the context window fills.

Choose **Export conversation** in the conversation menu to save the current branch as Markdown, plain text, offline HTML or JSON. Exports contain message text and attachment names. Use a workspace backup to preserve files, reasoning, tool results and other branches.

Use ⌘K or Ctrl+K to search conversations, messages and commands. **Quick Chat** opens on the pointer’s display with the same conversation, draft, model and progress as the main window. The default system shortcut is ⌘⇧Space on macOS and Ctrl+Shift+Space on Windows. Change or disable it in **Settings → Preferences**, alongside language, theme and the send key.

## Workspace

**Export conversation → All topics and branches (JSON)** saves the text of each path including its shared history. Importing that file creates separate conversations. Cancel a running export above the composer.

Select libraries in a project to use them in every conversation in that project. Project reference files travel as user attachments within the context budget. Review the selected models and documents before sending.

Agent command execution is off until you choose a specific executable from the working folder bar. Review the executable and each argument before approving a run. Programs run with your account permissions and can access files outside the chosen directory and the network. Each run has a 30-second deadline and 32 KiB output limit. Sharing command output needs a second approval. Select the program name to remove it. Completed text writes can be previewed from the tool details.

Choose **Conversation tools → Attach web page** to fetch a direct HTTP(S) page and review its text before sending. The attachment includes the URL. When web search is enabled, the model can also request a public page. Each request requires approval. The reader skips scripts, embedded resources and redirects.

**Settings → Usage** totals provider-reported tokens in retained chat replies, counting shared messages once. Filter by model or provider. Compact the workspace to reclaim free database pages after deletion. **Copy diagnostics** copies platform, runtime and database versions and storage sizes to the clipboard.

Use **Manage chats** in the sidebar to filter by title or folder, select a group and move or archive it. A blank folder removes the grouping. Check **Archived** to open or restore archived chats. Folders organize the sidebar independently of project instructions. Search includes archived chats.

Launching the same workspace again brings its window forward. Closing the main window hides it while the tray or Quick Chat shortcut is active. Use **Quit ChatQuay** to exit. **Settings → Preferences** controls the tray and optional background reply notifications. Notifications omit message text and conversation titles.

Use **Settings → Skills** to save a name, a short description of when to use the skill and up to 32 KiB of Markdown instructions. Enable it in an assistant or conversation. A tool-capable model receives the description and can request the instructions on demand. Skills grant no file or command permissions.

Choose **Conversation tools → Agent working folder** to allow the model to propose directory listings, text reads and file writes. Review what will be shared or written each time. Escape denies the request. Reads support byte offsets for large UTF-8 files. Writes are limited to 32 KiB. Hidden paths and symbolic links are excluded. Turn off Agent above the composer to revoke access. The folder is kept in memory for this conversation, separate from MCP and search permissions. Approved content and proposed tool arguments are part of local chat history.

For optional semantic search, choose an OpenAI-compatible or Ollama embedding model in **Default models**. In **Knowledge → Documents**, choose **Build embeddings** and check the destination before sending document sections. Run it again after updates to process changed sections. Batches of up to 16 are saved locally and can be resumed. Switching models replaces vectors. Enable semantic search in the chat or assistant to send questions to that embedding model as well. Without this option, searches use local text matching.

In **Settings → Knowledge**, create a library and open **Documents** to index a local file. Adding the same filename again asks before updating its sections. Select libraries in **Conversation settings** or an assistant. Each question can include up to five matching excerpts within the chat budget. Click a numbered source below the reply to read the exact excerpt. Removing a library deletes its index. Previously shared excerpts stay in the conversation history.

Open **Images** in the sidebar. Choose an OpenAI-compatible image model or select one under **Settings → Default models**. Set the size and quality, then enter a prompt. Adding a PNG, JPEG or WebP reference switches to editing and sends that image when you choose **Edit image**. The provider must return inline raster data. Open a gallery thumbnail to copy or save the image, or use its menu to reuse a prompt or reference. Generated images are part of workspace backups.

Click an attachment name or image to preview, copy or save it. For PDF and Office documents, the preview shows the extracted text that will be sent. **Save as** writes that text to a .txt file.

DOCX, PPTX and XLSX attachments are converted to plain text locally. Slides and worksheets follow their numbered file parts. Spreadsheet entries include cell references and stored values. Formulas are never evaluated. Check the source for sensitive content, including hidden sheets, before sharing. Legacy binary Office documents require conversion first.

Attach a text-based PDF in the composer or add it to a project. ChatQuay extracts text locally with page numbers. Sending a message shares the extracted text with the selected model. Scanned pages need OCR before import. PDF limits are 16 MiB, 1,000 pages and 15 seconds of processing per file.

For a remote MCP service, choose **Settings → Tools → Add MCP server → Streamable HTTP** and enter an HTTP(S) endpoint without credentials or query parameters. Enter an optional bearer token separately. Save the server and the Tools page. Tokens are stored in system credentials for that endpoint and excluded from configuration exports. Select permitted services in **Conversation settings**. Tool discovery runs when you start generation with tools enabled.

**New topic** starts with an empty message history and summary while keeping the conversation’s settings, project and draft. Use **Topics and branches** to switch back to an earlier path. Check memory and project settings separately if you want to exclude shared context.

Open **Conversation settings** from the conversation menu to override instructions, model, sampling, context limits and permitted tools for this chat. Recent turns include the current question. Disabling memory omits global and project memory from new requests. Existing messages, summaries and project documents are separate context sources. **Context summaries** controls automatic summarization (75% by default) and its instructions.

The message menu can append a quote to your draft or delete one message, all earlier messages, or the selected message and everything after it. Deleting affects the current branch and clears summaries that cover deleted text. Other branches retain their copies.

While a reply streams, use the send shortcut or the arrow beside Stop to queue follow-ups with attachments. Open the queue above the composer to edit or remove messages. Messages run in order after a successful reply. Stopping, a failed turn, editing the queue, switching branches or restarting pauses delivery. Return to the original branch and choose **Resume queue** to send with the current conversation settings. Each conversation holds up to 16 queued messages with up to 128 KiB of text each.

Use **Settings → Data → Import JSON** to import a ChatQuay transcript or a Chatbox session JSON file. Each nonempty topic becomes a separate conversation with the selected branch’s user and assistant text. Attachments, other branches, system instructions, tool calls and settings stay out of the import. The limit per file is 32 MiB, 256 topics and 50,000 messages.

Configure search and MCP programs in **Settings → Tools**. Open **Conversation tools** in the composer to grant each source access. A new or changed MCP command or endpoint needs a new grant. Reply details show which tools were offered to the model.

**Settings → Data** creates a SQLite backup, restores a backup to a new file, opens an existing Go workspace, and exports or imports provider, assistant, project and tool configuration as JSON. Configuration files omit API keys. The default workspace file is `chatquay-go.sqlite`. Set `CHATQUAY_DATA_DIR` for an isolated profile, or start with `--workspace <file>`. The Go release starts with a fresh workspace and credential namespace. [Storage details](docs/en/ARCHITECTURE.md)

[MIT License](LICENSE) · [Third-party notices](THIRD-PARTY-NOTICES.md)
