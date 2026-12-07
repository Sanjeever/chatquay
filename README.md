# ChatQuay

ChatQuay is an MIT-licensed native LLM chat client for Windows and macOS, built with Rust and GPUI Kit. It stores conversations, assistants and provider settings in a local SQLite workspace. API keys live in the operating system’s credential store.

[简体中文](README.zh-CN.md) · [Development](docs/en/DEVELOPMENT.md) · [Architecture](docs/en/ARCHITECTURE.md)

## Build and run

Install Rust with rustup. The repository pins Rust 1.100.1. Install Node.js 22 or later and the pnpm version in `package.json`. On Windows, install the Visual Studio C++ build tools and Windows SDK. On macOS, install Xcode or its command-line developer tools.

```sh
pnpm run dev
pnpm run test
```

The packaging scripts produce a portable Windows x64 ZIP or an architecture-specific macOS app ZIP. The test suite uses an offscreen desktop and local fixtures. [Build and packaging instructions](docs/en/DEVELOPMENT.md)

The Windows executable requires the x64 Visual C++ v14 Redistributable. [Microsoft download](https://learn.microsoft.com/en-us/cpp/windows/latest-supported-vc-redist)

## Chat

1. Select **Add provider…** in the composer or open **Settings → Providers**. Choose Chat Completions, Responses or Messages. Enter the HTTP(S) base URL or full endpoint, model IDs and an optional API key. **Discover models** can populate the list from the provider.
2. Pick a model by provider in the composer. Choose **Enter model ID** to try an unlisted model from an existing provider. Pick an assistant above the composer when starting a chat. Save reusable prompts, preferred models, sampling parameters and context budgets in **Settings → Assistants**. ChatQuay saves the assistant settings with the conversation.
3. Press Ctrl+Enter on Windows or ⌘Enter on macOS to send. Attach UTF-8 documents or PNG, JPEG, WebP and GIF images. Drop files into the composer or paste an image from the clipboard. **Stop** saves the reply received so far.

Choosing a new model in the composer applies it to subsequent messages. Use **Regenerate** or **Retry with another model** in a reply’s menu to create an alternative. The arrows beneath a reply switch between versions and their follow-up messages. The message menu also supports editing, starting a separate conversation and deleting later messages.

Use **Ctrl+K** on Windows or **⌘K** on macOS to search titles, message text and commands. Selecting a message result opens its surrounding history and highlights the match. **Ctrl+Shift+M** or **⌘⇧M** opens the model picker. **Ctrl+B** or **⌘B** toggles the sidebar. **Ctrl+,** or **⌘,** opens settings. ChatQuay can stream two conversations at once, each with its own **Stop** button. Switching conversations restores the reading position. Drafts and their attachments persist across restarts.

Replies support selectable Markdown, code highlighting, tables, HTTP(S) links, formulas and Mermaid diagrams. Right-click a formula or diagram to copy its source. Expand **Reasoning** to follow it during generation. **Details** shows the model and request settings, reasoning, tool results and token usage. Markdown export includes model attribution and user attachments for the active conversation path.

Set language, theme and reduced motion under **Settings → Preferences**. The same page configures Tavily or Brave search and a local MCP stdio server. The composer’s **Tools** menu sets search, MCP and reasoning effort for the current conversation. Use **Summarize through this reply** to compress earlier context for future requests. The conversation menu lets you view or remove the summary. The timeline keeps the original messages.

## Data

Use **Projects** in the sidebar to group conversations and add instructions and UTF-8 reference files. Open the project from the composer to review the context sent with its conversations.

**Settings → Workspace files** creates a backup or restores it to a separate database. A backup includes the SQLite workspace. API keys stay in the operating system’s credential store. The default file is `workspace-v1.sqlite`. Use `CHATQUAY_DATA_DIR` to choose a profile directory or `--workspace <file>` to open an existing workspace. [Storage details](docs/en/ARCHITECTURE.md)

[MIT License](LICENSE) · [Third-party notices](THIRD-PARTY-NOTICES.md)
