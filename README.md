# ChatQuay

ChatQuay is an MIT-licensed desktop LLM client for macOS and Windows, written in C++20 and Qt Quick. Messages render in native Qt text documents. Conversations, assistants and provider settings live in a local SQLite database.

[简体中文](README.zh-CN.md) · [Architecture](docs/en/ARCHITECTURE.md) · [Development](docs/en/DEVELOPMENT.md)

## Build and run

The developer commands use Node.js and the pnpm version pinned in `package.json`. CI uses Node.js 24. The native build requires a C++20 compiler, stable Rust with Cargo, CMake 3.24+, Ninja and a shared Qt 6.8+ desktop SDK. On macOS, install the native tools and Qt modules with Homebrew.

```sh
brew install rust cmake ninja qtbase qtdeclarative qttools qtshadertools qttranslations qtimageformats qtsvg
```

On Windows, use the Visual Studio 2022 x64 developer shell. Set `CMAKE_PREFIX_PATH` to the matching Qt MSVC kit and add its `bin` directory to `PATH`. Install Qt Quick Controls, SVG, the SQLite driver, Linguist Tools, Translations and Image Formats.

From the repository root on either platform, run

```sh
pnpm dev
```

This configures `build/dev` on the first run, builds incrementally, stages the runtime in `dist/` and launches ChatQuay. For individual steps, use `pnpm configure`, `pnpm build`, `pnpm test`, `pnpm stage` and `pnpm smoke`. The smoke test runs the staged application.

The first configure downloads pinned sources for JKQTMathText, MD4C and Dagre. For an offline build, set `FETCHCONTENT_SOURCE_DIR_JKQTPLOTTER`, `FETCHCONTENT_SOURCE_DIR_MD4C` and `FETCHCONTENT_SOURCE_DIR_DAGRE` to the corresponding unpacked source directories and prefetch the renderer dependencies with `cargo fetch --locked --manifest-path src/desktop/mermaid/Cargo.toml`. Keep the installed directory together when moving the app.

## Chat

1. Write your question and choose **Add provider** in the composer. Your draft is ready to send after saving. To manage existing connections, open **Settings → Providers**. Choose Chat Completions, Responses or Messages and enter an HTTP or HTTPS base URL, model ID and optional API key. The matching full endpoint URL also works.
2. In the composer of a new conversation, choose the assistant and model independently. The model selector lists models by provider. Under **Settings → Assistants**, save reusable system prompts, preferred models, sampling parameters and context budgets. ChatQuay snapshots the selection on the first send.
3. Send text, UTF-8 documents or PNG, JPEG, WebP and GIF attachments. Replies stream incrementally. Stop keeps the partial answer. The message menu supports copying, editing, regeneration and truncation.

Reasoning, tool results and token usage are retained alongside the answer. The native Markdown view supports lists, tables, headings, links and highlighted code fences. The history list loads the newest 32 messages and fetches older pages on demand.

Assistant replies render `$…$` inline math and display math enclosed in `$$…$$` or `\[…\]` offline, including fractions, roots, sums and matrices. Fenced `mermaid` blocks render flowcharts, sequence, class, state and entity relationship diagrams, Gantt and pie charts, mind maps, Git graphs, user journeys, timelines and quadrant charts. Right-click a formula or diagram to copy its source. Copying a reply or exporting Markdown preserves the original markup.

- Press `Ctrl+K` (`⌘K` on macOS) to open or close search and commands. The search button appears in the workspace header when the sidebar is hidden. Search conversation titles and message text or run commands such as starting a conversation, toggling the sidebar (`Ctrl+B` / `⌘B`), switching themes or motion preferences, choosing a model, renaming, pinning, exporting Markdown or opening settings (`Ctrl+,` / `⌘,`). Use the arrow keys and Enter to select a result. Use the sidebar row menu to pin, rename or delete a conversation.
- New conversations initially show an excerpt of your message or the attachment name. After the first reply, a separate background request asks the same model to name the conversation using short excerpts of the exchange. If naming fails, the initial title stays in place. For an existing conversation, choose **Rename → Generate title** to preview a suggestion, edit it, and select **Save**.
- One reply can run at a time. Browse history, search or prepare another draft with attachments while waiting. Use the active reply button in the composer to return to the conversation and stop generation.
- Choose another model in the composer of an existing conversation to continue its full history in a new conversation. To branch at an earlier point, choose **New conversation from here** on a message. When branching from a question, click **Answer with selected model**.
- Drop local files into the composer or paste a screenshot. Hover over a code block or place the text cursor in it to reveal its copy button. The same action is available on right-click. **Export Markdown** in the conversation menu saves the full transcript with document contents and embedded images. Reasoning and tool traces stay in the local database.

## Tools and preferences

The time tool works locally. Web search supports Tavily and Brave. Enable a local MCP server by entering its executable and arguments, one per line. A user-initiated generation starts the configured stdio process, discovers its tools and can call them automatically for up to eight rounds. Tool results are available during that generation. Later turns use conversation text and attachments.

English is the initial language. Simplified Chinese and the system, light and dark themes are available in Preferences, and the sidebar footer includes a quick light/dark theme toggle. A saved language from an earlier installation takes precedence. **Reduce motion** turns off ChatQuay’s interface transitions. ChatQuay also follows the operating system’s motion preference.

## Existing data

ChatQuay opens the existing `chatquay.db` in place. On macOS the directory is `~/Library/Application Support/ChatQuay`. On Windows it is `%LOCALAPPDATA%\ChatQuay`. The native client understands all three historical EF migrations, message part formats and assistant snapshots. API keys continue to use macOS Keychain or Windows Credential Manager. To run with a separate profile, set `CHATQUAY_DATA_DIR` before launching. Credential targets still belong to the OS user.

ChatQuay source uses the [MIT License](LICENSE). Qt and its dependencies retain their own licenses. [Third-party notices](THIRD-PARTY-NOTICES.md)
