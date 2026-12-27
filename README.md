# ChatQuay

[简体中文](README.zh-CN.md) · [User guide](docs/en/GUIDE.md) · [Development](docs/en/DEVELOPMENT.md) · [Architecture](docs/en/ARCHITECTURE.md) · [Changelog](CHANGELOG.md)

ChatQuay is a native desktop AI client for Windows and macOS built with Go and MyGo. Conversations, drafts, knowledge libraries and generated images live in a local SQLite workspace. Use a local model or connect your own providers. API keys live in macOS Keychain or Windows Credential Manager.

## Run locally

The repository pins Go 1.27.3 and MyGo v1.0.0-beta.17. Development scripts require Node 22 or later and pnpm.

```sh
pnpm dev     # run with live reload
pnpm verify  # check formatting, tests, vet and builds
pnpm build   # package the host platform into dist/mygo
pnpm smoke   # check the staged app in a temporary profile
```

See [Build and package](docs/en/DEVELOPMENT.md) for target platforms and prerequisites.

## Start a conversation

1. Choose **Add your first provider** or open **Settings → Providers**. Select a preset or enter a protocol and base URL. Add your key if required.
2. Enter model IDs or choose **Discover models**. **Test model** sends a short sample to the first model and may incur a charge. Save your provider.
3. Choose the model at the bottom of the composer. Send with ⌘Enter on macOS or Ctrl+Enter on Windows. **Stop** keeps the text received so far. To queue a follow-up during generation, use the send shortcut again.

Use ⌘K or Ctrl+K to find a message, conversation or command. Quick Chat opens on the pointer’s display with ⌘⇧Space or Ctrl+Shift+Space. Its draft and generation state stay in sync with the main window.

## Work with your data

- [Conversations and writing](docs/en/GUIDE.md#conversations-and-writing) covers topics, branches, prompt templates, voice and translation.
- [Files and knowledge](docs/en/GUIDE.md#files-and-knowledge) covers local document extraction, optional embeddings and citations.
- [Search, tools and Agent](docs/en/GUIDE.md#search-tools-and-agent) explains where data goes and what each approval permits.
- [Images and artifacts](docs/en/GUIDE.md#images-and-artifacts) covers the gallery, reference images and native previews.
- [Data and recovery](docs/en/GUIDE.md#data-and-recovery) explains backups, imports and the contents of exported files.

The default database is `chatquay-go.sqlite`. Set `CHATQUAY_DATA_DIR` for an isolated profile or pass `--workspace <file>` to open an existing workspace.

[MIT License](LICENSE) · [Third-party notices](THIRD-PARTY-NOTICES.md)
