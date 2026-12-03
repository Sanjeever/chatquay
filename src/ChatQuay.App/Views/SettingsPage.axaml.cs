using System.Diagnostics;
using Avalonia.Controls;
using Avalonia.Interactivity;
using ChatQuay.App.Dialogs;
using ChatQuay.App.Services;
using ChatQuay.App.ViewModels;
using ChatQuay.Core.Models;
using Microsoft.Extensions.Logging;

namespace ChatQuay.App.Views;

public sealed partial class SettingsPage : UserControl
{
    private const string RepositoryUrl = "https://github.com/Sanjeever/chatquay";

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

    private async void OnLoaded(object? sender, RoutedEventArgs e)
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

    private async void LanguageCombo_SelectionChanged(object? sender, SelectionChangedEventArgs e)
    {
        if (_suppressUi || LanguageCombo.SelectedItem is not LanguageOption option)
        {
            return;
        }

        await ViewModel.SetLanguageAsync(option.Value);
    }

    private async void ThemeCombo_SelectionChanged(object? sender, SelectionChangedEventArgs e)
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
            var owner = GetOwner();
            if (owner is null)
            {
                return;
            }

            var confirmed = await ConfirmDialog.ShowAsync(
                owner,
                _localizer.Get("RestartRequiredTitle"),
                _localizer.Get("RestartRequiredMessage"),
                _localizer.Get("RestartNowButton.Content"),
                _localizer.Get("RestartLaterButton.Content"));

            if (confirmed)
            {
                _restart.Restart();
            }
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to restart the application.");
            ShowError(_localizer.Get("ErrorUnexpected"));
        }
        finally
        {
            _restartDialogOpen = false;
        }
    }

    private void OnErrorOccurred(object? sender, string message) => ShowError(message);

    private void ShowError(string message)
    {
        SettingsErrorTitle.Text = _localizer.Get("ErrorTitle");
        SettingsErrorText.Text = message;
        SettingsErrorBanner.IsVisible = true;
    }

    private void DismissError_Click(object? sender, RoutedEventArgs e) =>
        SettingsErrorBanner.IsVisible = false;

    private async void AddProvider_Click(object? sender, RoutedEventArgs e) =>
        await ShowProviderDialogAsync(existing: null);

    private async void EditProvider_Click(object? sender, RoutedEventArgs e)
    {
        var provider = FindProvider(sender);
        if (provider is null)
        {
            return;
        }

        await ShowProviderDialogAsync(provider);
    }

    private async Task ShowProviderDialogAsync(ProviderConfig? existing)
    {
        var owner = GetOwner();
        if (_dialogOpen || owner is null)
        {
            return;
        }

        _dialogOpen = true;
        try
        {
            var dialog = new ProviderEditDialog(_localizer, ViewModel, existing);
            await dialog.ShowDialog<bool>(owner);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to show the provider dialog.");
            CrashDiagnostics.Write(ex, "Provider dialog");
            ShowError(_localizer.Get("ErrorUnexpected"));
        }
        finally
        {
            _dialogOpen = false;
        }

        SyncSelections();
    }

    private async void DeleteProvider_Click(object? sender, RoutedEventArgs e)
    {
        var provider = FindProvider(sender);
        var owner = GetOwner();
        if (provider is null || owner is null)
        {
            return;
        }

        var confirmed = await ConfirmDialog.ShowAsync(
            owner,
            _localizer.Get("ProviderDeleteTitle"),
            _localizer.Get("ProviderDeleteMessage"),
            _localizer.Get("DeleteButton.Content"),
            _localizer.Get("CancelButton.Content"));

        if (confirmed)
        {
            await ViewModel.DeleteProviderAsync(provider);
            SyncSelections();
        }
    }

    private ProviderConfig? FindProvider(object? sender) =>
        (sender as Control)?.Tag is string id
            ? ViewModel.Providers.FirstOrDefault(provider => provider.Id == id)
            : null;

    private async void RefreshModels_Click(object? sender, RoutedEventArgs e) =>
        await ViewModel.RefreshModelsAsync();

    private async void SaveWebSearch_Click(object? sender, RoutedEventArgs e)
    {
        await ViewModel.SaveWebSearchAsync(WebSearchKeyBox.Text);
        WebSearchKeyBox.Text = string.Empty;
    }

    private async void SaveMcp_Click(object? sender, RoutedEventArgs e) =>
        await ViewModel.SaveMcpAsync();

    private async void AddAssistant_Click(object? sender, RoutedEventArgs e) =>
        await ShowAssistantDialogAsync(existing: null);

    private async void EditAssistant_Click(object? sender, RoutedEventArgs e)
    {
        var assistant = FindAssistant(sender);
        if (assistant is null)
        {
            return;
        }

        await ShowAssistantDialogAsync(assistant);
    }

    private async void DeleteAssistant_Click(object? sender, RoutedEventArgs e)
    {
        var assistant = FindAssistant(sender);
        var owner = GetOwner();
        if (assistant is null || owner is null)
        {
            return;
        }

        var confirmed = await ConfirmDialog.ShowAsync(
            owner,
            _localizer.Get("AssistantDeleteTitle"),
            _localizer.Get("AssistantDeleteMessage"),
            _localizer.Get("DeleteButton.Content"),
            _localizer.Get("CancelButton.Content"));

        if (confirmed)
        {
            await ViewModel.DeleteAssistantAsync(assistant);
        }
    }

    private async Task ShowAssistantDialogAsync(Assistant? existing)
    {
        var owner = GetOwner();
        if (_dialogOpen || owner is null)
        {
            return;
        }

        _dialogOpen = true;
        try
        {
            var dialog = new AssistantEditDialog(_localizer, ViewModel, existing);
            await dialog.ShowDialog<bool>(owner);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to show the assistant dialog.");
            CrashDiagnostics.Write(ex, "Assistant dialog");
            ShowError(_localizer.Get("ErrorUnexpected"));
        }
        finally
        {
            _dialogOpen = false;
        }
    }

    private Assistant? FindAssistant(object? sender) =>
        (sender as Control)?.Tag is Guid id
            ? ViewModel.Assistants.FirstOrDefault(assistant => assistant.Id == id)
            : null;

    private void RepositoryLink_Click(object? sender, RoutedEventArgs e)
    {
        try
        {
            Process.Start(new ProcessStartInfo(RepositoryUrl) { UseShellExecute = true });
        }
        catch (Exception ex)
        {
            _logger.LogWarning(ex, "Failed to open the repository link.");
        }
    }

    private Window? GetOwner() => TopLevel.GetTopLevel(this) as Window;
}
