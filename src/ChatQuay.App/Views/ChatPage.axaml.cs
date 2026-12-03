using System.Text;
using Avalonia.Controls;
using Avalonia.Input;
using Avalonia.Interactivity;
using Avalonia.Platform.Storage;
using ChatQuay.App.Controls;
using ChatQuay.App.Dialogs;
using ChatQuay.App.Services;
using ChatQuay.App.ViewModels;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Storage;
using Microsoft.Extensions.Logging;

namespace ChatQuay.App.Views;

public sealed partial class ChatPage : UserControl
{
    private const long MaxImageBytes = 10 * 1024 * 1024;
    private const long MaxDocumentBytes = 1024 * 1024;

    private readonly AppSettingsService _settings;
    private readonly ILocalizer _localizer;
    private readonly NavigationService _navigation;
    private readonly AppPaths _paths;
    private readonly ILogger<ChatPage> _logger;
    private readonly SemaphoreSlim _renderGate = new(1, 1);

    private bool _initialized;
    private bool _rendererFailureShown;
    private bool _hasRendered;

    public ChatPage(
        ChatViewModel viewModel,
        AppSettingsService settings,
        ILocalizer localizer,
        NavigationService navigation,
        AppPaths paths,
        ILogger<ChatPage> logger)
    {
        ViewModel = viewModel;
        _settings = settings;
        _localizer = localizer;
        _navigation = navigation;
        _paths = paths;
        _logger = logger;

        InitializeComponent();
        DataContext = viewModel;

        viewModel.ConversationLoaded += OnConversationLoaded;
        viewModel.StreamingStarted += OnStreamingStarted;
        viewModel.StreamingUpdated += OnStreamingUpdated;
        viewModel.StreamingCompleted += OnStreamingCompleted;
        viewModel.StreamingRemoved += OnStreamingRemoved;
        viewModel.ErrorOccurred += OnErrorOccurred;
        ChatWeb.MessageActionRequested += OnMessageActionRequested;
        _settings.Changed += OnSettingsChanged;

        KeyBindings.Add(new KeyBinding
        {
            Gesture = new KeyGesture(Key.N, KeyModifiers.Control),
            Command = viewModel.NewConversationCommand,
        });
        KeyBindings.Add(new KeyBinding
        {
            Gesture = new KeyGesture(Key.N, KeyModifiers.Meta),
            Command = viewModel.NewConversationCommand,
        });

        Loaded += OnLoaded;
    }

    public ChatViewModel ViewModel { get; }

    private async void OnLoaded(object? sender, RoutedEventArgs e)
    {
        try
        {
            await ChatWeb.EnsureInitializedAsync(
                _paths.WebAssetsDirectory,
                Path.Combine(_paths.RootDirectory, "WebView"));

            await ChatWeb.SetThemeAsync(_settings.Current.Theme);
            await ChatWeb.SetLanguageAsync(_settings.Current.Language.ToCultureCode());
            await ChatWeb.SetActionLabelsAsync(
                _localizer.Get("MessageActionCopy"),
                _localizer.Get("MessageActionEdit"),
                _localizer.Get("MessageActionRegenerate"),
                _localizer.Get("MessageActionDelete"));

            if (!_initialized)
            {
                _initialized = true;
                await ViewModel.InitializeAsync();
            }
            else
            {
                await ViewModel.RefreshAssistantsAsync();
                await ViewModel.RefreshProvidersAsync();
            }

            if (!_hasRendered)
            {
                var document = ViewModel.GetCurrentDocument();
                if (document is not null)
                {
                    await RunRendererAsync(() => ChatWeb.RenderAsync(document));
                }
            }

            _rendererFailureShown = false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to initialize the chat page.");
            ShowRendererError();
        }
    }

    private void OnSettingsChanged(object? sender, AppSettings settings) =>
        _ = ChatWeb.SetThemeAsync(settings.Theme);

    private async void OnConversationLoaded(object? sender, DisplayDocument document)
    {
        await RunRendererAsync(() => ChatWeb.RenderAsync(document));
    }

    private async void OnStreamingStarted(object? sender, DisplayMessage message)
    {
        await RunRendererAsync(() => ChatWeb.BeginStreamingAsync(message));
    }

    private async void OnStreamingUpdated(object? sender, StreamingUpdate update)
    {
        await RunRendererAsync(() => ChatWeb.UpdateStreamingAsync(
            update.Html,
            update.ReasoningHtml,
            update.ToolsHtml));
    }

    private async void OnStreamingCompleted(object? sender, DisplayMessage message)
    {
        await RunRendererAsync(() => ChatWeb.EndStreamingAsync(message));
    }

    private async void OnStreamingRemoved(object? sender, EventArgs e)
    {
        await RunRendererAsync(ChatWeb.RemoveStreamingAsync);
    }

    private void OnErrorOccurred(object? sender, string message) =>
        ShowError(_localizer.Get("ErrorTitle"), message);

    private void ShowError(string title, string message)
    {
        ErrorTitleText.Text = title;
        ErrorText.Text = message;
        ErrorBanner.IsVisible = true;
    }

    private void DismissError_Click(object? sender, RoutedEventArgs e) =>
        ErrorBanner.IsVisible = false;

    private void ShowRendererError()
    {
        if (_rendererFailureShown)
        {
            return;
        }

        _rendererFailureShown = true;
        ShowError(_localizer.Get("ErrorTitle"), _localizer.Get("ErrorWebViewFailed"));
    }

    private async Task RunRendererAsync(Func<Task> action)
    {
        await _renderGate.WaitAsync();
        try
        {
            await action();
            _hasRendered = true;
            _rendererFailureShown = false;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to update the chat renderer.");
            ShowRendererError();
        }
        finally
        {
            _renderGate.Release();
        }
    }

    private async void OnMessageActionRequested(object? sender, ChatMessageAction action)
    {
        if (ViewModel.IsGenerating)
        {
            return;
        }

        switch (action.Action)
        {
            case "edit":
                await EditMessageAsync(action.MessageId);
                break;
            case "regenerate":
                await ViewModel.RegenerateAsync(action.MessageId);
                break;
            case "delete":
                await DeleteMessageAsync(action.MessageId);
                break;
        }
    }

    private async Task EditMessageAsync(string messageId)
    {
        var message = ViewModel.FindMessage(messageId);
        if (message is null)
        {
            ShowError(_localizer.Get("ErrorTitle"), _localizer.Get("ErrorMessageNotFound"));
            return;
        }

        var owner = GetOwner();
        if (owner is null)
        {
            return;
        }

        var text = await TextPromptDialog.ShowAsync(
            owner,
            _localizer.Get("EditMessageTitle"),
            string.Empty,
            message.Text,
            _localizer.Get("EditMessageSendButton.Content"),
            _localizer.Get("CancelButton.Content"),
            multiline: true);

        if (text is not null)
        {
            await ViewModel.EditAndRegenerateAsync(messageId, text);
        }
    }

    private async Task DeleteMessageAsync(string messageId)
    {
        var owner = GetOwner();
        if (owner is null)
        {
            return;
        }

        var confirmed = await ConfirmDialog.ShowAsync(
            owner,
            _localizer.Get("DeleteMessageTitle"),
            _localizer.Get("DeleteMessageMessage"),
            _localizer.Get("DeleteButton.Content"),
            _localizer.Get("CancelButton.Content"));

        if (confirmed)
        {
            await ViewModel.DeleteFromMessageAsync(messageId);
        }
    }

    private void NewChatButton_Click(object? sender, RoutedEventArgs e)
    {
        if (ViewModel.IsNotGenerating)
        {
            ViewModel.NewConversationCommand.Execute(null);
        }
    }

    private void ConversationMenuButton_Click(object? sender, RoutedEventArgs e)
    {
        if ((sender as Control)?.DataContext is ConversationListItem item)
        {
            ViewModel.SelectedConversation = item;
        }
    }

    private async void RenameMenuItem_Click(object? sender, RoutedEventArgs e)
    {
        if (ViewModel.IsGenerating || ViewModel.SelectedConversation is not { } item)
        {
            return;
        }

        var owner = GetOwner();
        if (owner is null)
        {
            return;
        }

        var initialTitle = item.Title == _localizer.Get("NewConversationDefaultTitle")
            ? string.Empty
            : item.Title;

        var title = await TextPromptDialog.ShowAsync(
            owner,
            _localizer.Get("RenameConversationTitle"),
            _localizer.Get("ConversationTitleLabel.Header"),
            initialTitle,
            _localizer.Get("SaveButton.Content"),
            _localizer.Get("CancelButton.Content"));

        if (title is not null)
        {
            await ViewModel.RenameConversationAsync(item, title);
        }
    }

    private async void DeleteMenuItem_Click(object? sender, RoutedEventArgs e)
    {
        if (ViewModel.IsGenerating || ViewModel.SelectedConversation is not { } item)
        {
            return;
        }

        var owner = GetOwner();
        if (owner is null)
        {
            return;
        }

        var confirmed = await ConfirmDialog.ShowAsync(
            owner,
            _localizer.Get("DeleteConversationTitle"),
            _localizer.Get("DeleteConversationMessage"),
            _localizer.Get("DeleteButton.Content"),
            _localizer.Get("CancelButton.Content"));

        if (confirmed)
        {
            await ViewModel.DeleteConversationAsync(item);
        }
    }

    private async void AttachButton_Click(object? sender, RoutedEventArgs e)
    {
        try
        {
            var topLevel = TopLevel.GetTopLevel(this);
            if (topLevel is null)
            {
                return;
            }

            var extensions = new[]
            {
                ".png", ".jpg", ".jpeg", ".gif", ".webp",
                ".txt", ".md", ".json", ".csv", ".log",
                ".xml", ".yaml", ".yml", ".html", ".css",
                ".cs", ".py", ".js", ".ts",
            };

            var files = await topLevel.StorageProvider.OpenFilePickerAsync(new FilePickerOpenOptions
            {
                AllowMultiple = false,
                FileTypeFilter =
                [
                    new FilePickerFileType(_localizer.Get("AttachButton.AutomationProperties.Name"))
                    {
                        Patterns = extensions.Select(extension => "*" + extension).ToList(),
                    },
                ],
            });

            if (files.Count == 0)
            {
                return;
            }

            var file = files[0];
            await using var stream = await file.OpenReadAsync();
            using var memory = new MemoryStream();
            await stream.CopyToAsync(memory);
            var bytes = memory.ToArray();
            var fileExtension = Path.GetExtension(file.Name).ToLowerInvariant();

            var mediaType = fileExtension switch
            {
                ".png" => "image/png",
                ".jpg" or ".jpeg" => "image/jpeg",
                ".gif" => "image/gif",
                ".webp" => "image/webp",
                _ => null,
            };

            if (mediaType is not null)
            {
                if (bytes.Length > MaxImageBytes)
                {
                    ShowError(_localizer.Get("ErrorTitle"), _localizer.Get("ErrorAttachmentTooLarge"));
                    return;
                }

                var dataUri = $"data:{mediaType};base64,{Convert.ToBase64String(bytes)}";
                ViewModel.AddAttachment(new PendingAttachment(
                    file.Name,
                    new ImageContentPart(mediaType, dataUri)));
                return;
            }

            if (bytes.Length > MaxDocumentBytes)
            {
                ShowError(_localizer.Get("ErrorTitle"), _localizer.Get("ErrorAttachmentTooLarge"));
                return;
            }

            if (bytes.AsSpan().IndexOf((byte)0) >= 0)
            {
                ShowError(_localizer.Get("ErrorTitle"), _localizer.Get("ErrorAttachmentUnsupported"));
                return;
            }

            var text = Encoding.UTF8.GetString(bytes);
            ViewModel.AddAttachment(new PendingAttachment(
                file.Name,
                new DocumentContentPart(file.Name, "text/plain", text)));
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to attach a file.");
            ShowError(_localizer.Get("ErrorTitle"), _localizer.Get("ErrorAttachmentReadFailed"));
        }
    }

    private void RemoveAttachment_Click(object? sender, RoutedEventArgs e)
    {
        if ((sender as Control)?.Tag is PendingAttachment attachment)
        {
            ViewModel.RemoveAttachmentCommand.Execute(attachment);
        }
    }

    private void InputBox_KeyDown(object? sender, KeyEventArgs e)
    {
        if (e.Key != Key.Enter || e.KeyModifiers.HasFlag(KeyModifiers.Shift))
        {
            return;
        }

        e.Handled = true;
        if (ViewModel.CanSend)
        {
            ViewModel.SendCommand.Execute(null);
        }
    }

    private void OpenSettings_Click(object? sender, RoutedEventArgs e) => _navigation.Navigate("settings");

    private Window? GetOwner() => TopLevel.GetTopLevel(this) as Window;
}
