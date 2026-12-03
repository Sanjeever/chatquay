using System.Text.Json;
using ChatQuay.App.ViewModels;
using ChatQuay.Core.Models;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;
using Microsoft.Web.WebView2.Core;
using Windows.System;
using Windows.UI;

namespace ChatQuay.App.Controls;

/// <summary>
/// A single WebView2 instance that renders the whole conversation. Navigation,
/// permissions and downloads are restricted, and the page is loaded from a
/// local virtual host with a strict Content-Security-Policy.
/// </summary>
public sealed partial class ChatWebView : UserControl
{
    private const string VirtualHost = "https://chatquay.local/";

    private readonly SemaphoreSlim _scriptGate = new(1, 1);
    private Task? _initialization;
    private AppTheme _theme = AppTheme.System;

    public ChatWebView()
    {
        InitializeComponent();
    }

    public void SetTheme(AppTheme theme)
    {
        _theme = theme;
        ApplyPreferredColorScheme();
    }

    public Task EnsureInitializedAsync(string webAssetsDirectory, string userDataDirectory)
    {
        _initialization ??= InitializeCoreAsync(webAssetsDirectory, userDataDirectory);
        return _initialization;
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

    public Task UpdateStreamingAsync(string html, string reasoningHtml) =>
        ExecuteScriptAsync(
            $"window.chatquay.updateMessage(\"__streaming\", {JsString(html)}, {JsString(reasoningHtml)});");

    public Task EndStreamingAsync(DisplayMessage message) =>
        ExecuteScriptAsync(
            $"window.chatquay.endMessage(\"__streaming\", {JsString(message.Html)}, {JsString(message.Meta)}, {JsString(message.ReasoningHtml)});");

    public Task RemoveStreamingAsync() =>
        ExecuteScriptAsync("window.chatquay.removeMessage(\"__streaming\");");

    public Task SetLanguageAsync(string languageCode) =>
        ExecuteScriptAsync($"window.chatquay.setLanguage({JsString(languageCode)});");

    private async Task InitializeCoreAsync(string webAssetsDirectory, string userDataDirectory)
    {
        if (!Directory.Exists(webAssetsDirectory))
        {
            throw new DirectoryNotFoundException($"Chat renderer assets were not found at '{webAssetsDirectory}'.");
        }

        Directory.CreateDirectory(userDataDirectory);

        var environment = await CoreWebView2Environment.CreateWithOptionsAsync(
            browserExecutableFolder: null,
            userDataFolder: userDataDirectory,
            options: null);

        var ready = new TaskCompletionSource<bool>(TaskCreationOptions.RunContinuationsAsynchronously);

        void OnNavigationCompleted(WebView2 sender, CoreWebView2NavigationCompletedEventArgs args)
        {
            if (args.IsSuccess)
            {
                ready.TrySetResult(true);
            }
            else
            {
                ready.TrySetException(new InvalidOperationException(
                    $"The chat renderer failed to load: {args.WebErrorStatus}."));
            }
        }

        Web.NavigationCompleted += OnNavigationCompleted;

        try
        {
            await Web.EnsureCoreWebView2Async(environment);

            var core = Web.CoreWebView2
                ?? throw new InvalidOperationException("WebView2 failed to initialize.");

            core.Settings.AreDefaultScriptDialogsEnabled = false;
            core.Settings.AreHostObjectsAllowed = false;
            core.Settings.IsWebMessageEnabled = false;
            core.Settings.IsStatusBarEnabled = false;
            core.Settings.IsGeneralAutofillEnabled = false;
            core.Settings.IsPasswordAutosaveEnabled = false;
            core.Settings.IsSwipeNavigationEnabled = false;
            core.Settings.AreBrowserAcceleratorKeysEnabled = false;
            core.Settings.AreDefaultContextMenusEnabled = true;
#if DEBUG
            core.Settings.AreDevToolsEnabled = true;
#else
            core.Settings.AreDevToolsEnabled = false;
#endif

            Web.DefaultBackgroundColor = Color.FromArgb(0, 0, 0, 0);

            core.NavigationStarting += OnNavigationStarting;
            core.NewWindowRequested += OnNewWindowRequested;
            core.PermissionRequested += OnPermissionRequested;
            core.DownloadStarting += OnDownloadStarting;

            core.SetVirtualHostNameToFolderMapping(
                "chatquay.local",
                webAssetsDirectory,
                CoreWebView2HostResourceAccessKind.DenyCors);

            ApplyPreferredColorScheme();
            core.Navigate($"{VirtualHost}chat.html");

            await ready.Task.WaitAsync(TimeSpan.FromSeconds(30));
        }
        finally
        {
            Web.NavigationCompleted -= OnNavigationCompleted;
        }
    }

    private void ApplyPreferredColorScheme()
    {
        var core = Web.CoreWebView2;
        if (core is null)
        {
            return;
        }

        core.Profile.PreferredColorScheme = _theme switch
        {
            AppTheme.Light => CoreWebView2PreferredColorScheme.Light,
            AppTheme.Dark => CoreWebView2PreferredColorScheme.Dark,
            _ => CoreWebView2PreferredColorScheme.Auto,
        };
    }

    private async Task ExecuteScriptAsync(string script)
    {
        var core = Web.CoreWebView2
            ?? throw new InvalidOperationException("The chat renderer is not initialized.");

        await _scriptGate.WaitAsync();
        try
        {
            await core.ExecuteScriptAsync(script);
        }
        finally
        {
            _scriptGate.Release();
        }
    }

    private void OnNavigationStarting(CoreWebView2 sender, CoreWebView2NavigationStartingEventArgs args)
    {
        if (args.Uri.StartsWith(VirtualHost, StringComparison.OrdinalIgnoreCase))
        {
            return;
        }

        args.Cancel = true;
        OpenExternal(args.Uri);
    }

    private void OnNewWindowRequested(CoreWebView2 sender, CoreWebView2NewWindowRequestedEventArgs args)
    {
        args.Handled = true;
        OpenExternal(args.Uri);
    }

    private static void OnPermissionRequested(CoreWebView2 sender, CoreWebView2PermissionRequestedEventArgs args) =>
        args.State = CoreWebView2PermissionState.Deny;

    private static void OnDownloadStarting(CoreWebView2 sender, CoreWebView2DownloadStartingEventArgs args)
    {
        args.Cancel = true;
        args.Handled = true;
    }

    private static void OpenExternal(string uriString)
    {
        if (Uri.TryCreate(uriString, UriKind.Absolute, out var uri) &&
            (uri.Scheme == Uri.UriSchemeHttp || uri.Scheme == Uri.UriSchemeHttps))
        {
            _ = Launcher.LaunchUriAsync(uri);
        }
    }

    private static string BuildAddScript(DisplayMessage message, bool streaming) =>
        $"window.chatquay.addMessage({JsString(message.Id)}, {JsString(message.RoleClass)}, {JsString(message.RoleLabel)}, {JsString(message.Html)}, {JsString(message.Meta)}, {(streaming ? "true" : "false")}, {JsString(message.ReasoningHtml)}, {JsString(message.ReasoningLabel)});";

    private static string JsString(string value) => JsonSerializer.Serialize(value);
}
