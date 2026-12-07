# ChatQuay

ChatQuay is an MIT-licensed native LLM chat client for Windows and macOS, built with Rust and GPUI Kit. It stores conversations, assistants and provider settings in a local SQLite workspace. API keys live in the operating system’s credential store.

[简体中文](README.zh-CN.md) · [Development](docs/en/DEVELOPMENT.md) · [Architecture](docs/en/ARCHITECTURE.md)

## Build and run

Install Rust with rustup. The repository pins Rust 1.100.1. On Windows, install the Visual Studio C++ build tools and Windows SDK. On macOS, install Xcode or its command-line developer tools.

```sh
cargo run --locked
cargo test --locked --all-targets --features desktop-test
```

The packaging scripts produce a portable Windows x64 ZIP or an architecture-specific macOS app ZIP. The test suite uses an offscreen desktop and local fixtures. [Build and packaging instructions](docs/en/DEVELOPMENT.md)

The Windows executable requires the x64 Visual C++ v14 Redistributable. [Microsoft download](https://learn.microsoft.com/en-us/cpp/windows/latest-supported-vc-redist)

## Chat

1. Write a message and select **Add provider**. Choose Chat Completions, Responses or Messages. Enter the HTTP(S) base URL or full endpoint, model IDs and an optional API key. **Discover models** can populate the list from the provider.
2. Pick a model and assistant in a new conversation. Choose **Enter model ID** in the model picker to try an unlisted model from an existing provider. Save reusable prompts, preferred models, sampling parameters and context budgets in **Settings → Assistants**. ChatQuay snapshots the selected model and assistant on the first send.
3. Press Ctrl+Enter on Windows or ⌘Enter on macOS to send. Attach UTF-8 documents or PNG, JPEG, WebP and GIF images. Drop files into the composer or paste an image from the clipboard. **Stop** saves the reply received so far.

Use the message menu to copy Markdown, edit a question, regenerate a reply, branch or delete later messages. Choosing a different model in an existing conversation branches its history. A branch ending in a user message can request an answer with the selected model. The conversation menu supports pinning, renaming, title suggestions, Markdown export and deletion.

Use **Ctrl+K** on Windows or **⌘K** on macOS to search titles, message text and commands. Selecting a message result opens its surrounding history and briefly highlights the match. **Ctrl+B** or **⌘B** toggles the sidebar. **Ctrl+,** or **⌘,** opens settings. ChatQuay retains drafts when switching conversations and keeps streaming while you browse.

Replies show the provider and model used at generation time. They support selectable Markdown, syntax-highlighted code, tables, explicit HTTP(S) links, inline and display math, and fenced Mermaid diagrams. Right-click a rendered equation or diagram to copy its source. Expand **Reasoning** to follow it during generation. The reply details show reasoning, tool results and token usage. Markdown export preserves model attribution and reply markup and includes user documents and images.

The local time tool is available during a turn. **Settings → Preferences** enables Tavily or Brave search and a local MCP stdio server. The MCP executable and arguments come from your configuration. Preferences also control English or Simplified Chinese, system/light/dark appearance, and reduced motion.

## Data

ChatQuay stores its Rust workspace in `workspace-v1.sqlite`. Set `CHATQUAY_DATA_DIR` to use a separate profile. The database path and credential namespace are separate from the earlier Qt release. [Storage details](docs/en/ARCHITECTURE.md)

[MIT License](LICENSE) · [Third-party notices](THIRD-PARTY-NOTICES.md)
