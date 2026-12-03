# Development Guide

This guide covers building, running, testing and extending ChatQuay.

## Prerequisites

- Windows 10 1809+ x64, or macOS 12+ on Apple Silicon or Intel. The Windows build is verified on Windows 11; the macOS build must be verified on macOS.
- .NET 10 SDK. Verify with `dotnet --list-sdks`; the solution uses `global.json` with roll-forward to the latest .NET 10 feature band.
- On Windows, Microsoft Edge WebView2 Runtime. Windows 11 usually includes it; verify the runtime is installed if the web view fails to initialize.
- Network access to NuGet. If you use a proxy, configure it for your shell before restore.
- Optional: an IDE with Avalonia support. The .NET CLI is sufficient to restore, build, test and run; no Xcode installation is required for the Avalonia app.

The app is a normal desktop executable; there is no MSIX packaging or developer mode requirement.

## First build

```powershell
dotnet restore ChatQuay.sln
dotnet build ChatQuay.sln -c Debug
dotnet test tests\ChatQuay.Tests\ChatQuay.Tests.csproj -c Debug
```

The app project targets `net10.0`. A solution build places Windows output at:

```text
src\ChatQuay.App\bin\x64\Debug\net10.0\
```

## Run

```powershell
dotnet run --project src\ChatQuay.App\ChatQuay.App.csproj -c Debug
```

Or run the executable from a solution build:

```powershell
& .\src\ChatQuay.App\bin\x64\Debug\net10.0\ChatQuay.App.exe
```

`dotnet run` may use `bin\Debug\...` rather than `bin\x64\Debug\...`; both are valid as long as the neighboring `Assets\Web` folder exists.

On first launch the app:

1. Creates the SQLite database under the platform application data directory and applies migrations.
2. Loads persisted settings and chooses `zh-CN` or `en-US` from the system culture.
3. Creates a first empty conversation if none exists.
4. Opens the chat page and initializes the native web view.

## Configure and smoke test a provider

Open **Settings → Providers → Add provider**:

- Name: any display name.
- Base URL: for example `https://api.openai.com/v1`, `https://api.deepseek.com/v1`, or `http://localhost:11434/v1`.
- API key: optional. Blank keeps an existing key when editing; local servers may not need one.
- Default model: for example `gpt-4o-mini`, `deepseek-chat`, or an Ollama model name.
- Models: optional additional IDs, one per line.

Then return to Chat, select the provider/model in the toolbar, and send a message. Expected behavior:

- The user message appears immediately.
- Assistant text streams in; use **Stop** to cancel.
- The final or partial assistant message is stored.
- Restarting the app restores the conversation and messages.

For a local test without a cloud key, run Ollama and use `http://localhost:11434/v1` with a model such as `llama3.2`. Plain HTTP is accepted only for loopback addresses.

## Database and migrations

The EF Core tools are pinned in `dotnet-tools.json`:

```powershell
dotnet tool restore

dotnet tool run dotnet-ef migrations add <Name> ^
  --project src\ChatQuay.Infrastructure ^
  --startup-project src\ChatQuay.Infrastructure ^
  --output-dir Persistence\Migrations
```

Notes:

- `ChatQuayDesignTimeDbContextFactory` provides a design-time SQLite connection.
- Do not hand-edit generated migration files unless necessary.
- Keep the UTC-ticks `DateTimeOffset` value converter for any new timestamp column; SQLite cannot order `DateTimeOffset` values.
- The app applies migrations at startup; there is no separate migration step for users.
- To inspect the database, use `sqlite3` or a SQLite viewer on `%LOCALAPPDATA%\ChatQuay\chatquay.db`. Do not commit database files.

## Internationalization workflow

1. Add the English string to `src/ChatQuay.App/Strings/Resources.resx`.
2. Add the same key to `src/ChatQuay.App/Strings/Resources.zh-CN.resx` with a Chinese value.
3. In XAML, use `{loc:Tr MyKey}` for text, placeholder, tooltip or automation properties. Keys keep the existing dotted form such as `SaveButton.Content`.
4. In C#, use `ILocalizer.Get(key)` or `ILocalizer.Format(key, args)`.
5. Run the tests. `LocalizationTests` checks key parity, duplicates, empty values and XAML `{loc:Tr}` coverage.

The test project links both resx files and all App `.axaml` files into its output, so these checks run without starting the UI.

## Logs and diagnostics

- Structured logs: `chatquay-YYYYMMDD.log` under `logs/` in the application data directory.
- Fatal UI exceptions: `logs/crash.log` in the same directory.
- Web view user data: the `WebView` folder under the application data directory on Windows; deleting it resets the renderer profile.
- The web view developer tools are enabled in Debug builds; use them to inspect the chat page. Do not enable devtools in Release.
- API keys are never logged. Do not add logging that prints request headers or the credential blob.

## Common issues

| Symptom | Cause and fix |
| --- | --- |
| `dotnet build` reports XAML `WMC0001` unknown type errors | Usually caused by C# compilation errors in the same project. Fix the C# errors first, then rebuild; the XAML compiler compiles against the project assembly. |
| App exits immediately with a missing runtime dialog | Install the .NET 10 Desktop Runtime, or use the .NET 10 SDK installation's runtime. Check `dotnet --list-runtimes`. |
| `ErrorWebViewFailed` InfoBar | WebView2 Runtime is missing on Windows, or `Assets\Web` was not copied next to the executable. Verify the runtime and the output folder. |
| Provider validation rejects the URL | Use HTTPS for remote hosts. HTTP is only accepted for `localhost`, `127.0.0.1` or `[::1]`; remove query strings, fragments and user info. |
| Model list is empty | Enter a default model in the provider dialog; the default model is always included. |
| Language change does not apply immediately | Expected. The app prompts for a restart; the new language is persisted and applied at next startup. |
| SQLite ordering exception after adding a date column | Apply the same `DateTimeOffset` value converter used by the existing timestamp columns. |
| XAML resource test fails after adding a `{loc:Tr}` | Add matching keys to both resx files. |

## Manual verification checklist

Run these checks before considering a UI change complete:

1. Start the app; the window opens with the system window chrome and no unhandled exception.
2. The conversation list shows a first conversation; create, rename and delete conversations.
3. Add a provider, save it, restart, and confirm it is still present.
4. Send a message; confirm streaming, Stop, error InfoBar behavior and usage metadata when the provider returns it.
5. Restart the app and confirm the conversation and messages are restored.
6. Switch theme and verify the native shell and chat renderer both adopt it.
7. Switch language and confirm the restart prompt; after restart, verify all UI strings and date formatting use the new language.
8. Confirm API keys do not appear in SQLite or log files.
9. Confirm links in an assistant message open in the default browser, and that unknown navigation, downloads and permissions are blocked in the chat renderer.

## Code review expectations

- Keep Core free of UI, HTTP and EF Core types.
- Keep ViewModels free of repository and `HttpClient` usage.
- Pass cancellation tokens through streaming and database operations.
- Do not weaken the Markdown or web view security settings without a clear threat-model discussion.
- Add tests for behavior changes rather than only for new classes.
- Update both languages and both AGENTS files when conventions change.
