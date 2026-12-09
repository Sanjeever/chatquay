# ChatQuay

ChatQuay is a native LLM chat client for Windows and macOS, built in Go with MyGo. It keeps conversations, drafts and provider settings in a local SQLite workspace. API keys live in the operating system’s credential store.

[简体中文](README.zh-CN.md) · [Development](docs/en/DEVELOPMENT.md) · [Architecture](docs/en/ARCHITECTURE.md)

## Build and run

The repository pins Go 1.27.3 and MyGo v1.0.0-beta.6. Development scripts require Node 22 or later and pnpm. The same commands work on Windows and macOS.

```sh
pnpm dev     # run the app with live reload
pnpm build   # package the host platform into dist/mygo
pnpm verify  # formatting, tests, vet and build checks
pnpm smoke   # verify the packaged app
```

[Build and package](docs/en/DEVELOPMENT.md)

## Chat

1. Open **Settings → Providers** and add an OpenAI-compatible Chat Completions, Responses or Anthropic Messages endpoint. Enter model IDs or choose **Discover models**. An API key is optional for providers that allow unauthenticated access.
2. Open the model picker in the bottom-right of the composer and select a model, or choose **Enter model ID** to use a model outside the saved list. **Settings → Assistants** saves reusable instructions, a preferred model and generation parameters.
3. Type a message and press ⌘Enter on macOS or Ctrl+Enter on Windows. The composer accepts UTF-8 text files and PNG, JPEG, WebP or GIF attachments. **Stop** saves the received reply. Separate conversations can generate concurrently.

Replies support selectable Markdown, code blocks, tables, formulas and Mermaid. Expand **Reasoning** during generation or use the info icon next to the reply model to open its model, token usage and tool results in the side panel. Use the circular-arrow button to regenerate. The message menu supports editing, retrying with a different model, choosing a reply version and branching. The conversation menu offers Markdown export and context summaries.

Use ⌘K or Ctrl+K to search conversations, messages and commands. **Quick Chat** opens on the pointer’s display with the same conversation, draft, model and progress as the main window. The default system shortcut is ⌘⇧Space on macOS and Ctrl+Shift+Space on Windows. Change or disable it in **Settings → Preferences**, alongside language, theme and the send key.

## Workspace

Use **Projects** to group conversations and supply project instructions and UTF-8 reference documents. Configure Tavily, Brave or an MCP stdio program in **Settings → Tools**, then enable **Tools** in the conversation.

**Settings → Data** creates a SQLite backup, restores a backup to a new file or opens an existing Go workspace. The default file is `chatquay-go.sqlite`. Set `CHATQUAY_DATA_DIR` for an isolated profile, or start with `--workspace <file>`. The Go release starts with a fresh workspace and credential namespace. [Storage details](docs/en/ARCHITECTURE.md)

[MIT License](LICENSE) · [Third-party notices](THIRD-PARTY-NOTICES.md)
