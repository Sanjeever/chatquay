# Desktop acceptance matrix

[简体中文](../zh-CN/ACCEPTANCE.md) · [User guide](GUIDE.md) · [Verification commands](DEVELOPMENT.md)

The comparison starts at ChatQuay `7b060f2` and [Chatbox Community Edition at the pinned revision](https://github.com/chatboxai/chatbox/tree/1786dacffc7b6fee002c8616e4f293bebecfb5f2). The initial column records what ChatQuay had before this work. Each row describes the implemented behavior and a regression check. Keep the checks and outstanding validation below current as behavior changes.

Reference areas include desktop settings and session routes, InputBox, message actions, queue and export tests, provider definitions, session schemas, local indexing, MCP, skills and the desktop window lifecycle. The comparison concerns observable behavior. ChatQuay uses its own native interface and implementation.

## Local checks

Run `pnpm verify` from the repository root. Test names below omit the `Test` prefix. For a focused check, run e.g. `CGO_ENABLED=0 go test ./internal/desktop -run Queue -count=1` on macOS. Use isolated workspaces, loopback HTTP, local fixture programs and temporary files.

| Area | Initial | Acceptance behavior | Passed checks |
| --- | --- | --- | --- |
| Provider protocols | Partial | Stream and buffer replies, handle tools, keep partial text and cache counts | ProtocolStreams, BufferedTools, IncompleteStreamsKeepPartialText |
| Additional models | Missing | Discover and use Gemini and Ollama, retain signatures during tool replay, address Azure v1 deployments | Gemini, OllamaChat, OllamaIncomplete, AzurePreset |
| Configuration | Partial | Custom headers and parameters, paginated discovery, isolated test prompts, model selection, favorites and task defaults | RequestCustomization, AnthropicDiscovery, ProviderProbe, ComposerModelPicker, DefaultModelSelection |
| Organization | Partial | Filter, archive, restore and move chats in batches. Preserve topic history, draft and project settings | Organizer, TopicHistory, ConversationSettings |
| Editing | Partial | Quote and undo, branch and retry, remove a range without deleting shared messages | QuoteInDraft, DeleteMessageRange, WorkspaceHistoryAndSnapshot |
| Reading | Partial | Find excerpts, navigate questions, restore anchors and follow the live reply across history windows | TranscriptScrollSavesReadingPosition, ReadingDuringGeneration, WorkspaceHistoryAndSnapshot |
| Portability | Partial | Export four formats or all paths and import supported ChatQuay and Chatbox session text transactionally | Export, ExportAllPaths, ImportTopics |
| Composer | Partial | Share drafts, handle IME, paste long text, preview attachments, record and review voice drafts | ComposerSharesDraftAcrossWindows, LongPaste, AttachmentPreview, VoiceDraft |
| Prompts | Missing | Expand trailing commands and variables, review writing changes before applying | PromptLibrary, ExpandVariables, WritingReview |
| Delivery | Missing | Queue attachments, consume once in order, pause on stop, truncation, branch change or restart | ComposerQueue, QueueRecoveryAndBranchIsolation, QueueDrainsOnlyAfterCompletedTurn |
| Generation | Existing | Separate simultaneous chats, cancel and persist partial replies | IndependentTurnsAndPartialReply, ToolCallProgress |
| Context | Partial | Apply memory scope and history limits, reserve output budget and advance summaries without skipping turns | HistoryScope, ContextWindow, SummariesAdvanceWithoutGaps |
| Documents | Partial | Read PDF and OOXML locally, reject invalid files, inspect long text in bounded sections | PDFWorker, OfficeAttachments, OfficeFailures, WorkspaceApproval |
| Knowledge | Missing | Create and update indexes, isolate selected libraries, resume embeddings, rerank results and preserve citations | KnowledgeRetrieval, LibrarySearch, SemanticRetrieval, SourceAgreement, ProjectLibraryScope |
| Search and MCP | Partial | Check source grants, refuse redirects, read pages after confirmation, use stdio or Streamable HTTP and recover without repeating actions | PerChatTools, WebPage, SearXNGSession, ConfiguredMCP, StreamableHTTP, ContinueWithoutRepeatingTools |
| Skills and Agent | Missing | Load permitted instructions on demand. Require review for local access, program execution and output sharing | SkillScope, AgentReview, WorkspaceApproval, AgentProgramReview |
| Images | Missing | Generate, edit, cancel, preview, reuse and remove images. Reject URL-only results | ImageStudio |
| Rendering | Partial | Render native Markdown, formulas, Mermaid and code. Collapse source and preview inert HTML | MathMetricsAndInlineExtraction, PaddedTableFormulas, MermaidGallery, ArtifactHTML |
| Desktop | Partial | Set shortcuts, check conflicts, retain startup choices and localize tray menus | ShortcutRecording, EmptyStartKeepsDraft, NativePreferences |
| Appearance | Partial | Preserve draft text across views and keep critical controls visible at 100%, 125%, 150% and 200% scale | ReadingPreferences, NarrowComposerKeepsActionsVisible, SettingsPagesRender |
| Data | Partial | Restore backups, reject unknown files without rewriting them, merge settings, avoid double counting and limit diagnostic content | ProjectMemoryMigration, PreserveUnsupportedWorkspace, ConfigRoundTrip, MergeLatestToolSettings, UsagePage |

## Platform and service checks

| Environment | Verified | Remaining checks |
| --- | --- | --- |
| macOS on Apple silicon | Native main and Quick Chat windows, shared draft, hide and reactivate the same process, recovery window, temporary Keychain credential round trip, universal package, signature and DMG verification, packaged smoke test | Real microphone capture, system notification delivery, multi-display transitions, VoiceOver and Intel hardware |
| Windows | Cross-packaged amd64 and arm64 executables and NSIS installers. Go metadata includes `mygo_nowebview` | Install, launch, upgrade and uninstall on Windows. Check native IME, DPI, tray, shortcuts, notifications, audio and Credential Manager |
| Providers | Loopback protocol services, simulated audio input and local MCP subprocesses | Use authorized accounts and real local models to validate model-specific behavior, network failures, quotas and billing. Verify imported files from actual Chatbox installations |

Use `BenchmarkHistoryPage`, `BenchmarkTextHistory` and `BenchmarkTranscriptStream` for repeatable measurements of 16,000 stored messages, 1,024 text messages in context and a 256-row streaming window. Record the hardware, build flags and run count. Offscreen frame time excludes native display presentation and network latency.

Commercial accounts, subscriptions, payments, proprietary cloud services, telemetry, marketing, commercial team services, mobile and web clients are excluded. No release, tag or remote publication is part of these checks.
