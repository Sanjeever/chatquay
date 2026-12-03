using ChatQuay.App.Dialogs;
using ChatQuay.App.Services;
using ChatQuay.App.ViewModels;
using ChatQuay.Core.Models;
using Microsoft.Extensions.Logging;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;

namespace ChatQuay.App.Views;

public sealed partial class SettingsPage : Page
{
    private readonly ILocalizer _localizer;
    private readonly IRestartService _restart;
    private readonly AppSettingsService _settings;
    private readonly ILogger<SettingsPage> _logger;

    private bool _suppressUi;
    private bool _restartDialogOpen;
    private bool _dialogOpen;

    public SettingsPage(
        SettingsViewModel viewModel,
        ILocalizer localizer,
        IRestartService restart,
        AppSettingsService settings,
        ILogger<SettingsPage> logger)
    {
        ViewModel = viewModel;
        _localizer = localizer;
        _restart = restart;
        _settings = settings;
        _logger = logger;

        InitializeComponent();
        DataContext = viewModel;

        viewModel.RestartRequired += OnRestartRequired;
        viewModel.ErrorOccurred += OnErrorOccurred;
        Loaded += OnLoaded;
    }

    public SettingsViewModel ViewModel { get; }

    private async void OnLoaded(object sender, RoutedEventArgs e)
    {
        await ViewModel.InitializeAsync();
        SyncSelections();

        var version = typeof(SettingsPage).Assembly.GetName().Version?.ToString(3) ?? "0.1.0";
        VersionText.Text = _localizer.Format("AboutVersionFormat", version);
    }

    private void SyncSelections()
    {
        _suppressUi = true;
        try
        {
            LanguageCombo.SelectedItem = ViewModel.LanguageOptions
                .FirstOrDefault(option => option.Value == _settings.Current.Language);
            ThemeCombo.SelectedItem = ViewModel.ThemeOptions
                .FirstOrDefault(option => option.Value == _settings.Current.Theme);
        }
        finally
        {
            _suppressUi = false;
        }
    }

    private async void LanguageCombo_SelectionChanged(object sender, SelectionChangedEventArgs e)
    {
        if (_suppressUi || LanguageCombo.SelectedItem is not LanguageOption option)
        {
            return;
        }

        await ViewModel.SetLanguageAsync(option.Value);
    }

    private async void ThemeCombo_SelectionChanged(object sender, SelectionChangedEventArgs e)
    {
        if (_suppressUi || ThemeCombo.SelectedItem is not ThemeOption option)
        {
            return;
        }

        await ViewModel.SetThemeAsync(option.Value);
    }

    private async void OnRestartRequired(object? sender, EventArgs e)
    {
        if (_restartDialogOpen)
        {
            return;
        }

        _restartDialogOpen = true;
        try
        {
            var dialog = new ContentDialog
            {
                Title = _localizer.Get("RestartRequiredTitle"),
                Content = new TextBlock
                {
                    Text = _localizer.Get("RestartRequiredMessage"),
                    TextWrapping = TextWrapping.Wrap,
                },
                PrimaryButtonText = _localizer.Get("RestartNowButton.Content"),
                CloseButtonText = _localizer.Get("RestartLaterButton.Content"),
                DefaultButton = ContentDialogButton.Primary,
            };

            if (await ShowDialogAsync(dialog) == ContentDialogResult.Primary)
            {
                _restart.Restart();
            }
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to restart the application.");
            OnErrorOccurred(this, _localizer.Get("ErrorUnexpected"));
        }
        finally
        {
            _restartDialogOpen = false;
        }
    }

    private void OnErrorOccurred(object? sender, string message)
    {
        SettingsErrorInfoBar.Title = _localizer.Get("ErrorTitle");
        SettingsErrorInfoBar.Message = message;
        SettingsErrorInfoBar.IsOpen = true;
    }

    private async void AddProvider_Click(object sender, RoutedEventArgs e)
    {
        await ShowProviderDialogAsync(existing: null);
    }

    private async void EditProvider_Click(object sender, RoutedEventArgs e)
    {
        var provider = FindProvider(sender);
        if (provider is null)
        {
            return;
        }

        await ShowEditDialogAsync(provider);
    }

    private Task ShowEditDialogAsync(ProviderConfig provider) =>
        ShowProviderDialogAsync(provider);

    private async Task ShowProviderDialogAsync(ProviderConfig? existing)
    {
        if (_dialogOpen)
        {
            return;
        }

        _dialogOpen = true;
        try
        {
            _logger.LogInformation("Creating provider dialog for {Mode}.", existing is null ? "add" : "edit");
            var dialog = new ProviderEditDialog(_localizer, ViewModel, existing);
            _logger.LogInformation("Provider dialog constructed.");

            dialog.XamlRoot = XamlRoot;
            _logger.LogInformation("Showing provider dialog.");
            var result = await dialog.ShowAsync();
            _logger.LogInformation("Provider dialog closed with {Result}.", result);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to show the provider dialog.");
            CrashDiagnostics.Write(ex, "Provider dialog");
            OnErrorOccurred(this, _localizer.Get("ErrorUnexpected"));
        }
        finally
        {
            _dialogOpen = false;
        }

        SyncSelections();
    }

    private async void DeleteProvider_Click(object sender, RoutedEventArgs e)
    {
        var provider = FindProvider(sender);
        if (provider is null)
        {
            return;
        }

        var dialog = new ContentDialog
        {
            Title = _localizer.Get("ProviderDeleteTitle"),
            Content = new TextBlock
            {
                Text = _localizer.Get("ProviderDeleteMessage"),
                TextWrapping = TextWrapping.Wrap,
            },
            PrimaryButtonText = _localizer.Get("DeleteButton.Content"),
            CloseButtonText = _localizer.Get("CancelButton.Content"),
            DefaultButton = ContentDialogButton.Close,
        };

        if (await ShowDialogAsync(dialog) == ContentDialogResult.Primary)
        {
            await ViewModel.DeleteProviderAsync(provider);
            SyncSelections();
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

    private ProviderConfig? FindProvider(object sender) =>
        (sender as FrameworkElement)?.Tag is string id
            ? ViewModel.Providers.FirstOrDefault(provider => provider.Id == id)
            : null;

    private async void RefreshModels_Click(object sender, RoutedEventArgs e)
    {
        await ViewModel.RefreshModelsAsync();
    }

    private async void SaveWebSearch_Click(object sender, RoutedEventArgs e)
    {
        await ViewModel.SaveWebSearchAsync(WebSearchKeyBox.Password);
        WebSearchKeyBox.Password = string.Empty;
    }

    private async void SaveMcp_Click(object sender, RoutedEventArgs e)
    {
        await ViewModel.SaveMcpAsync();
    }

    private async void AddAssistant_Click(object sender, RoutedEventArgs e)
    {
        await ShowAssistantDialogAsync(existing: null);
    }

    private async void EditAssistant_Click(object sender, RoutedEventArgs e)
    {
        var assistant = FindAssistant(sender);
        if (assistant is null)
        {
            return;
        }

        await ShowAssistantDialogAsync(assistant);
    }

    private async void DeleteAssistant_Click(object sender, RoutedEventArgs e)
    {
        var assistant = FindAssistant(sender);
        if (assistant is null)
        {
            return;
        }

        var dialog = new ContentDialog
        {
            Title = _localizer.Get("AssistantDeleteTitle"),
            Content = new TextBlock
            {
                Text = _localizer.Get("AssistantDeleteMessage"),
                TextWrapping = TextWrapping.Wrap,
            },
            PrimaryButtonText = _localizer.Get("DeleteButton.Content"),
            CloseButtonText = _localizer.Get("CancelButton.Content"),
            DefaultButton = ContentDialogButton.Close,
        };

        if (await ShowDialogAsync(dialog) == ContentDialogResult.Primary)
        {
            await ViewModel.DeleteAssistantAsync(assistant);
        }
    }

    private async Task ShowAssistantDialogAsync(Assistant? existing)
    {
        if (_dialogOpen)
        {
            return;
        }

        _dialogOpen = true;
        try
        {
            var dialog = new AssistantEditDialog(_localizer, ViewModel, existing);
            dialog.XamlRoot = XamlRoot;
            await dialog.ShowAsync();
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to show the assistant dialog.");
            CrashDiagnostics.Write(ex, "Assistant dialog");
            OnErrorOccurred(this, _localizer.Get("ErrorUnexpected"));
        }
        finally
        {
            _dialogOpen = false;
        }
    }

    private Assistant? FindAssistant(object sender) =>
        (sender as FrameworkElement)?.Tag is Guid id
            ? ViewModel.Assistants.FirstOrDefault(assistant => assistant.Id == id)
            : null;
}
