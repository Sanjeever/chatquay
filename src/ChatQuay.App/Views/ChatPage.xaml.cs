using System.ComponentModel;
using System.Text;
using ChatQuay.App.Controls;
using ChatQuay.App.Services;
using ChatQuay.App.ViewModels;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Storage;
using Microsoft.Extensions.Logging;
using Microsoft.UI.Input;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Input;
using Windows.Storage.Pickers;
using Windows.System;
using Windows.UI.Core;
using WinRT.Interop;

namespace ChatQuay.App.Views;

public sealed partial class ChatPage : Page
{
    private readonly AppSettingsService _settings;
    private readonly ILocalizer _localizer;
    private readonly NavigationService _navigation;
    private readonly AppPaths _paths;
    private readonly ILogger<ChatPage> _logger;

    private const long MaxImageBytes = 10 * 1024 * 1024;
    private const long MaxDocumentBytes = 1024 * 1024;

    private readonly SemaphoreSlim _renderGate = new(1, 1);

    private bool _initialized;
    private bool _inputSync;
    private bool _rendererFailureShown;
    private bool _hasRendered;
    private bool _dialogOpen;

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
        viewModel.PropertyChanged += OnViewModelPropertyChanged;
        ChatWeb.MessageActionRequested += OnMessageActionRequested;

        Loaded += OnLoaded;
    }

    public ChatViewModel ViewModel { get; }

    private async void OnLoaded(object sender, RoutedEventArgs e)
    {
        try
        {
            await ChatWeb.EnsureInitializedAsync(
                _paths.WebAssetsDirectory,
                Path.Combine(_paths.RootDirectory, "WebView2"));

            ChatWeb.SetTheme(_settings.Current.Theme);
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

    private void OnErrorOccurred(object? sender, string message)
    {
        ErrorInfoBar.Title = _localizer.Get("ErrorTitle");
        ErrorInfoBar.Message = message;
        ErrorInfoBar.IsOpen = true;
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
            OnErrorOccurred(this, _localizer.Get("ErrorMessageNotFound"));
            return;
        }

        var input = new TextBox
        {
            Text = message.Text,
            AcceptsReturn = true,
            TextWrapping = TextWrapping.Wrap,
            MinHeight = 120,
            MaxHeight = 320,
        };

        var dialog = new ContentDialog
        {
            Title = _localizer.Get("EditMessageTitle"),
            Content = input,
            PrimaryButtonText = _localizer.Get("EditMessageSendButton.Content"),
            CloseButtonText = _localizer.Get("CancelButton.Content"),
            DefaultButton = ContentDialogButton.Primary,
        };

        if (await ShowDialogAsync(dialog) == ContentDialogResult.Primary)
        {
            await ViewModel.EditAndRegenerateAsync(messageId, input.Text);
        }
    }

    private async Task DeleteMessageAsync(string messageId)
    {
        var dialog = new ContentDialog
        {
            Title = _localizer.Get("DeleteMessageTitle"),
            Content = new TextBlock
            {
                Text = _localizer.Get("DeleteMessageMessage"),
                TextWrapping = TextWrapping.Wrap,
            },
            PrimaryButtonText = _localizer.Get("DeleteButton.Content"),
            CloseButtonText = _localizer.Get("CancelButton.Content"),
            DefaultButton = ContentDialogButton.Close,
        };

        if (await ShowDialogAsync(dialog) == ContentDialogResult.Primary)
        {
            await ViewModel.DeleteFromMessageAsync(messageId);
        }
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

    private void ShowRendererError()
    {
        if (_rendererFailureShown)
        {
            return;
        }

        _rendererFailureShown = true;
        ErrorInfoBar.Title = _localizer.Get("ErrorTitle");
        ErrorInfoBar.Message = _localizer.Get("ErrorWebViewFailed");
        ErrorInfoBar.IsOpen = true;
    }

    private void OnViewModelPropertyChanged(object? sender, PropertyChangedEventArgs e)
    {
        if (e.PropertyName != nameof(ChatViewModel.InputText))
        {
            return;
        }

        _inputSync = true;
        try
        {
            if (InputBox.Text != ViewModel.InputText)
            {
                InputBox.Text = ViewModel.InputText;
                InputBox.SelectionStart = InputBox.Text.Length;
            }
        }
        finally
        {
            _inputSync = false;
        }
    }

    private void InputBox_TextChanged(object sender, TextChangedEventArgs e)
    {
        if (!_inputSync)
        {
            ViewModel.InputText = InputBox.Text;
        }
    }

    private void InputBox_KeyDown(object sender, KeyRoutedEventArgs e)
    {
        if (e.Key != VirtualKey.Enter)
        {
            return;
        }

        var shift = InputKeyboardSource
            .GetKeyStateForCurrentThread(VirtualKey.Shift)
            .HasFlag(CoreVirtualKeyStates.Down);

        if (shift)
        {
            return;
        }

        e.Handled = true;
        if (ViewModel.CanSend)
        {
            ViewModel.SendCommand.Execute(null);
        }
    }

    private void NewChatButton_Click(object sender, RoutedEventArgs e)
    {
        if (ViewModel.IsNotGenerating)
        {
            ViewModel.NewConversationCommand.Execute(null);
        }
    }

    private void NewConversationAccelerator_Invoked(KeyboardAccelerator sender, KeyboardAcceleratorInvokedEventArgs args)
    {
        args.Handled = true;
        if (ViewModel.IsNotGenerating)
        {
            ViewModel.NewConversationCommand.Execute(null);
        }
    }

    private void ConversationsList_RightTapped(object sender, RightTappedRoutedEventArgs e)
    {
        if ((e.OriginalSource as FrameworkElement)?.DataContext is ConversationListItem item)
        {
            ViewModel.SelectedConversation = item;
        }
    }

    private async void RenameMenuItem_Click(object sender, RoutedEventArgs e)
    {
        if (ViewModel.IsGenerating || ViewModel.SelectedConversation is not { } item)
        {
            return;
        }

        var initialTitle = item.Title == _localizer.Get("NewConversationDefaultTitle")
            ? string.Empty
            : item.Title;

        var input = new TextBox
        {
            Text = initialTitle,
            Header = _localizer.Get("ConversationTitleLabel.Header"),
        };

        var dialog = new ContentDialog
        {
            Title = _localizer.Get("RenameConversationTitle"),
            Content = input,
            PrimaryButtonText = _localizer.Get("SaveButton.Content"),
            CloseButtonText = _localizer.Get("CancelButton.Content"),
            DefaultButton = ContentDialogButton.Primary,
        };

        if (await ShowDialogAsync(dialog) == ContentDialogResult.Primary)
        {
            await ViewModel.RenameConversationAsync(item, input.Text);
        }
    }

    private async void DeleteMenuItem_Click(object sender, RoutedEventArgs e)
    {
        if (ViewModel.IsGenerating || ViewModel.SelectedConversation is not { } item)
        {
            return;
        }

        var dialog = new ContentDialog
        {
            Title = _localizer.Get("DeleteConversationTitle"),
            Content = new TextBlock
            {
                Text = _localizer.Get("DeleteConversationMessage"),
                TextWrapping = TextWrapping.Wrap,
            },
            PrimaryButtonText = _localizer.Get("DeleteButton.Content"),
            CloseButtonText = _localizer.Get("CancelButton.Content"),
            DefaultButton = ContentDialogButton.Close,
        };

        if (await ShowDialogAsync(dialog) == ContentDialogResult.Primary)
        {
            await ViewModel.DeleteConversationAsync(item);
        }
    }

    private async Task<ContentDialogResult> ShowDialogAsync(ContentDialog dialog)
    {
        if (_dialogOpen)
        {
            return ContentDialogResult.None;
        }

        _dialogOpen = true;
        try
        {
            dialog.XamlRoot = XamlRoot;
            return await dialog.ShowAsync();
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to show a dialog.");
            OnErrorOccurred(this, _localizer.Get("ErrorUnexpected"));
            return ContentDialogResult.None;
        }
        finally
        {
            _dialogOpen = false;
        }
    }

    private async void AttachButton_Click(object sender, RoutedEventArgs e)
    {
        try
        {
            var window = App.CurrentWindow;
            if (window is null)
            {
                return;
            }

            var picker = new FileOpenPicker
            {
                SuggestedStartLocation = PickerLocationId.DocumentsLibrary,
            };

            foreach (var extension in new[]
                     {
                         ".png", ".jpg", ".jpeg", ".gif", ".webp",
                         ".txt", ".md", ".json", ".csv", ".log",
                         ".xml", ".yaml", ".yml", ".html", ".css",
                         ".cs", ".py", ".js", ".ts",
                     })
            {
                picker.FileTypeFilter.Add(extension);
            }

            InitializeWithWindow.Initialize(picker, WindowNative.GetWindowHandle(window));
            var file = await picker.PickSingleFileAsync();
            if (file is null)
            {
                return;
            }

            await using var stream = await file.OpenStreamForReadAsync();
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
                    OnErrorOccurred(this, _localizer.Get("ErrorAttachmentTooLarge"));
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
                OnErrorOccurred(this, _localizer.Get("ErrorAttachmentTooLarge"));
                return;
            }

            if (bytes.AsSpan().IndexOf((byte)0) >= 0)
            {
                OnErrorOccurred(this, _localizer.Get("ErrorAttachmentUnsupported"));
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
            OnErrorOccurred(this, _localizer.Get("ErrorAttachmentReadFailed"));
        }
    }

    private void RemoveAttachment_Click(object sender, RoutedEventArgs e)
    {
        if ((sender as FrameworkElement)?.Tag is PendingAttachment attachment)
        {
            ViewModel.RemoveAttachmentCommand.Execute(attachment);
        }
    }

    private void OpenSettings_Click(object sender, RoutedEventArgs e) => _navigation.Navigate("settings");
}
