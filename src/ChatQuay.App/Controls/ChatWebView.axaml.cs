using System.Diagnostics;
using System.Text.Json;
using Avalonia.Controls;
using Avalonia.Platform;
using ChatQuay.App.Services;
using ChatQuay.App.ViewModels;
using ChatQuay.Core.Models;

namespace ChatQuay.App.Controls;

/// <summary>
/// A single native web view that renders the whole conversation. The page is
/// served from a loopback-only asset server, navigation away from that origin
/// is cancelled, and new windows are opened in the system browser instead.
/// </summary>
public sealed partial class ChatWebView : UserControl, IAsyncDisposable
{
    private readonly SemaphoreSlim _scriptGate = new(1, 1);
    private ChatAssetServer? _server;
    private Task? _initialization;
    private string? _webDataDirectory;
    private string _theme = "system";

    public ChatWebView()
    {
        InitializeComponent();

        Web.NavigationStarted += OnNavigationStarted;
        Web.NewWindowRequested += OnNewWindowRequested;
        Web.WebMessageReceived += OnWebMessageReceived;
        Web.EnvironmentRequested += OnEnvironmentRequested;
    }

    public event EventHandler<ChatMessageAction>? MessageActionRequested;

    public Task EnsureInitializedAsync(string webAssetsDirectory, string userDataDirectory)
    {
        _webDataDirectory = userDataDirectory;
        return _initialization ??= InitializeCoreAsync(webAssetsDirectory);
    }

    public Task SetThemeAsync(AppTheme theme)
    {
        _theme = theme switch
        {
            AppTheme.Light => "light",
            AppTheme.Dark => "dark",
            _ => "system",
        };

        return _initialization is null
            ? Task.CompletedTask
            : ExecuteScriptAsync($"window.chatquay.setTheme({JsString(_theme)});");
    }

    public async Task RenderAsync(DisplayDocument document)
    {
        await ExecuteScriptAsync("window.chatquay.clear();");

        foreach (var message in document.Messages)
        {
            await ExecuteScriptAsync(BuildAddScript(message, streaming: false));
        }

        await ExecuteScriptAsync("window.chatquay.scrollToBottom();");
    }

    public Task BeginStreamingAsync(DisplayMessage message) =>
        ExecuteScriptAsync(BuildAddScript(message, streaming: true));

    public Task UpdateStreamingAsync(string html, string reasoningHtml, string toolsHtml) =>
        ExecuteScriptAsync(
            $"window.chatquay.updateMessage(\"__streaming\", {JsString(html)}, {JsString(reasoningHtml)}, {JsString(toolsHtml)});");

    public Task EndStreamingAsync(DisplayMessage message) =>
        ExecuteScriptAsync(
            $"window.chatquay.endMessage(\"__streaming\", {JsString(message.Html)}, {JsString(message.Meta)}, {JsString(message.ReasoningHtml)}, {JsString(message.ToolsHtml)});");

    public Task RemoveStreamingAsync() =>
        ExecuteScriptAsync("window.chatquay.removeMessage(\"__streaming\");");

    public Task SetLanguageAsync(string languageCode) =>
        ExecuteScriptAsync($"window.chatquay.setLanguage({JsString(languageCode)});");

    public Task SetActionLabelsAsync(string copy, string edit, string regenerate, string delete) =>
        ExecuteScriptAsync(
            $"window.chatquay.setActionLabels({JsString(copy)}, {JsString(edit)}, {JsString(regenerate)}, {JsString(delete)});");

    public async ValueTask DisposeAsync()
    {
        Web.NavigationStarted -= OnNavigationStarted;
        Web.NewWindowRequested -= OnNewWindowRequested;
        Web.WebMessageReceived -= OnWebMessageReceived;
        Web.EnvironmentRequested -= OnEnvironmentRequested;

        if (_server is not null)
        {
            await _server.DisposeAsync().ConfigureAwait(false);
            _server = null;
        }

        _scriptGate.Dispose();
    }

    private async Task InitializeCoreAsync(string webAssetsDirectory)
    {
        _server = ChatAssetServer.Start(webAssetsDirectory);

        var ready = new TaskCompletionSource<bool>(TaskCreationOptions.RunContinuationsAsynchronously);

        void OnNavigationCompleted(object? sender, WebViewNavigationCompletedEventArgs args)
        {
            if (args.IsSuccess)
            {
                ready.TrySetResult(true);
            }
            else
            {
                ready.TrySetException(new InvalidOperationException(
                    $"The chat renderer failed to load: {args.Request}."));
            }
        }

        Web.NavigationCompleted += OnNavigationCompleted;

        try
        {
            Web.Source = new Uri(_server.BaseUri, "chat.html");
            await ready.Task.WaitAsync(TimeSpan.FromSeconds(30)).ConfigureAwait(true);

            await ExecuteScriptAsync($"window.chatquay.setTheme({JsString(_theme)});").ConfigureAwait(true);
            LoadingOverlay.IsVisible = false;
        }
        finally
        {
            Web.NavigationCompleted -= OnNavigationCompleted;
        }
    }

    private async Task ExecuteScriptAsync(string script)
    {
        if (_server is null)
        {
            throw new InvalidOperationException("The chat renderer is not initialized.");
        }

        await _scriptGate.WaitAsync().ConfigureAwait(true);
        try
        {
            await Web.InvokeScript(script).ConfigureAwait(true);
        }
        finally
        {
            _scriptGate.Release();
        }
    }

    private void OnNavigationStarted(object? sender, WebViewNavigationStartingEventArgs args)
    {
        if (args.Request is not { } uri || _server is null || _server.IsLocal(uri))
        {
            return;
        }

        args.Cancel = true;
        OpenExternal(uri);
    }

    private void OnNewWindowRequested(object? sender, WebViewNewWindowRequestedEventArgs args)
    {
        args.Handled = true;
        if (args.Request is { } uri)
        {
            OpenExternal(uri);
        }
    }

    private void OnWebMessageReceived(object? sender, WebMessageReceivedEventArgs args)
    {
        if (string.IsNullOrWhiteSpace(args.Body))
        {
            return;
        }

        try
        {
            using var document = JsonDocument.Parse(args.Body);
            var root = document.RootElement;
            if (root.ValueKind != JsonValueKind.Object ||
                !root.TryGetProperty("type", out var type))
            {
                return;
            }

            switch (type.GetString())
            {
                case "message-action":
                    HandleMessageAction(root);
                    break;
                case "open-link":
                    HandleOpenLink(root);
                    break;
            }
        }
        catch (JsonException)
        {
            // Malformed messages from the local page are ignored.
        }
    }

    private void HandleMessageAction(JsonElement root)
    {
        if (!root.TryGetProperty("action", out var actionElement) ||
            !root.TryGetProperty("id", out var idElement))
        {
            return;
        }

        var action = actionElement.GetString();
        var messageId = idElement.GetString();
        if (action is not ("edit" or "regenerate" or "delete") || string.IsNullOrWhiteSpace(messageId))
        {
            return;
        }

        MessageActionRequested?.Invoke(this, new ChatMessageAction(action, messageId));
    }

    private static void HandleOpenLink(JsonElement root)
    {
        if (root.TryGetProperty("href", out var hrefElement) &&
            Uri.TryCreate(hrefElement.GetString(), UriKind.Absolute, out var uri))
        {
            OpenExternal(uri);
        }
    }

    private void OnEnvironmentRequested(object? sender, WebViewEnvironmentRequestedEventArgs args)
    {
#if DEBUG
        args.EnableDevTools = true;
#else
        args.EnableDevTools = false;
#endif

        switch (args)
        {
            case WindowsWebView2EnvironmentRequestedEventArgs windows when
                !string.IsNullOrEmpty(_webDataDirectory):
                Directory.CreateDirectory(_webDataDirectory);
                windows.UserDataFolder = _webDataDirectory;
                break;
            case AppleWKWebViewEnvironmentRequestedEventArgs apple:
                apple.ApplicationNameForUserAgent = "ChatQuay";
                break;
        }
    }

    private static void OpenExternal(Uri uri)
    {
        if (uri.Scheme != Uri.UriSchemeHttp && uri.Scheme != Uri.UriSchemeHttps)
        {
            return;
        }

        try
        {
            Process.Start(new ProcessStartInfo(uri.AbsoluteUri) { UseShellExecute = true });
        }
        catch (Exception)
        {
            // Opening an external browser is best effort.
        }
    }

    private static string BuildAddScript(DisplayMessage message, bool streaming) =>
        $"window.chatquay.addMessage({JsString(message.Id)}, {JsString(message.RoleClass)}, {JsString(message.RoleLabel)}, {JsString(message.Html)}, {JsString(message.Meta)}, {(streaming ? "true" : "false")}, {JsString(message.ReasoningHtml)}, {JsString(message.ReasoningLabel)}, {JsString(message.ToolsHtml)}, {JsString(message.ToolsLabel)});";

    private static string JsString(string value) => JsonSerializer.Serialize(value);
}
