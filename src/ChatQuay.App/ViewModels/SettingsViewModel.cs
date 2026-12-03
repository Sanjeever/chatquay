using System.Collections.ObjectModel;
using ChatQuay.App.Services;
using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Conversations;
using ChatQuay.Core.Models;
using ChatQuay.Core.Security;
using ChatQuay.Core.Providers;
using ChatQuay.Infrastructure.Providers;
using ChatQuay.Infrastructure.Tools;
using CommunityToolkit.Mvvm.ComponentModel;
using Microsoft.Extensions.Logging;

namespace ChatQuay.App.ViewModels;

public sealed record LanguageOption(AppLanguage Value, string Label);

public sealed record ThemeOption(AppTheme Value, string Label);

public sealed record WebSearchProviderOption(string? Value, string Label);

public sealed record ProviderEditorInput(
    string? Id,
    string Name,
    string BaseUrl,
    string? ApiKey,
    string DefaultModel,
    IReadOnlyList<string> Models,
    string ProviderType = ProviderTypes.OpenAiCompatible)
{
    public static ProviderEditorInput From(ProviderConfig config) =>
        new(config.Id, config.Name, config.BaseUrl, null, config.DefaultModel, config.Models, config.ProviderType);
}

public sealed record ProviderSaveResult(bool Success, ProviderValidationError? ValidationError)
{
    public static ProviderSaveResult Ok { get; } = new(true, null);

    public static ProviderSaveResult Fail(ProviderValidationError? error) => new(false, error);
}

public sealed record AssistantSaveResult(bool Success, AssistantValidationError? ValidationError)
{
    public static AssistantSaveResult Ok { get; } = new(true, null);

    public static AssistantSaveResult Fail(AssistantValidationError? error) => new(false, error);
}

/// <summary>
/// Drives the settings page. Provider CRUD and preference persistence are
/// delegated to Core services.
/// </summary>
public sealed partial class SettingsViewModel : ObservableObject
{
    private readonly ProviderService _providerService;
    private readonly AssistantService _assistantService;
    private readonly ModelDiscoveryService _modelDiscovery;
    private readonly AppSettingsService _settings;
    private readonly ISecretStore _secretStore;
    private readonly McpToolService _mcpTools;
    private readonly ILocalizer _localizer;
    private readonly ILogger<SettingsViewModel> _logger;

    private bool _suppressSelectionSync;

    public SettingsViewModel(
        ProviderService providerService,
        AssistantService assistantService,
        ModelDiscoveryService modelDiscovery,
        AppSettingsService settings,
        ISecretStore secretStore,
        McpToolService mcpTools,
        ILocalizer localizer,
        ILogger<SettingsViewModel> logger)
    {
        _providerService = providerService;
        _assistantService = assistantService;
        _modelDiscovery = modelDiscovery;
        _settings = settings;
        _secretStore = secretStore;
        _mcpTools = mcpTools;
        _localizer = localizer;
        _logger = logger;

        LanguageOptions =
        [
            new LanguageOption(AppLanguage.English, localizer.Get("LanguageNameEnglish")),
            new LanguageOption(AppLanguage.SimplifiedChinese, localizer.Get("LanguageNameSimplifiedChinese")),
        ];

        ThemeOptions =
        [
            new ThemeOption(AppTheme.System, localizer.Get("ThemeSystem")),
            new ThemeOption(AppTheme.Light, localizer.Get("ThemeLight")),
            new ThemeOption(AppTheme.Dark, localizer.Get("ThemeDark")),
        ];

        WebSearchProviderOptions =
        [
            new WebSearchProviderOption(null, localizer.Get("WebSearchProviderNone")),
            new WebSearchProviderOption(WebSearchProviders.Tavily, localizer.Get("WebSearchProviderTavily")),
            new WebSearchProviderOption(WebSearchProviders.Brave, localizer.Get("WebSearchProviderBrave")),
        ];

        Language = settings.Current.Language;
        Theme = settings.Current.Theme;
        SelectedWebSearchProvider = WebSearchProviderOptions.FirstOrDefault(
            option => option.Value == settings.Current.WebSearchProvider) ?? WebSearchProviderOptions[0];

        McpEnabled = settings.Current.McpEnabled;
        McpCommand = settings.Current.McpCommand ?? string.Empty;
        McpArguments = string.Join(Environment.NewLine, settings.Current.McpArguments);
    }

    public ObservableCollection<ProviderConfig> Providers { get; } = [];

    public ObservableCollection<Assistant> Assistants { get; } = [];

    public ObservableCollection<string> Models { get; } = [];

    [ObservableProperty]
    public partial bool HasAssistants { get; set; }

    [ObservableProperty]
    public partial bool McpEnabled { get; set; }

    [ObservableProperty]
    public partial string McpCommand { get; set; }

    [ObservableProperty]
    public partial string McpArguments { get; set; }

    public IReadOnlyList<LanguageOption> LanguageOptions { get; }

    public IReadOnlyList<ThemeOption> ThemeOptions { get; }

    public IReadOnlyList<WebSearchProviderOption> WebSearchProviderOptions { get; }

    [ObservableProperty]
    public partial WebSearchProviderOption? SelectedWebSearchProvider { get; set; }

    [ObservableProperty]
    public partial ProviderConfig? SelectedProvider { get; set; }

    [ObservableProperty]
    public partial string? SelectedModel { get; set; }

    [ObservableProperty]
    public partial AppLanguage Language { get; set; }

    [ObservableProperty]
    public partial AppTheme Theme { get; set; }

    [ObservableProperty]
    public partial bool HasProviders { get; set; }

    public event EventHandler? RestartRequired;

    public event EventHandler<string>? ErrorOccurred;

    public async Task InitializeAsync(CancellationToken cancellationToken = default)
    {
        Language = _settings.Current.Language;
        Theme = _settings.Current.Theme;
        await ReloadProvidersAsync(cancellationToken).ConfigureAwait(true);
        await ReloadAssistantsAsync(cancellationToken).ConfigureAwait(true);
    }

    public async Task<AssistantSaveResult> SaveAssistantAsync(
        AssistantDraft draft,
        CancellationToken cancellationToken = default)
    {
        try
        {
            await _assistantService.SaveAsync(draft, cancellationToken).ConfigureAwait(true);
            await ReloadAssistantsAsync(cancellationToken).ConfigureAwait(true);
            return AssistantSaveResult.Ok;
        }
        catch (AssistantValidationException ex)
        {
            return AssistantSaveResult.Fail(ex.Error);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to save an assistant.");
            ErrorOccurred?.Invoke(this, _localizer.Get("ErrorSaveFailed"));
            return AssistantSaveResult.Fail(null);
        }
    }

    public async Task DeleteAssistantAsync(Assistant assistant, CancellationToken cancellationToken = default)
    {
        try
        {
            await _assistantService.DeleteAsync(assistant.Id, cancellationToken).ConfigureAwait(true);
            await _assistantService.EnsureDefaultAsync(_localizer.Get("DefaultAssistantName"), cancellationToken)
                .ConfigureAwait(true);
            await ReloadAssistantsAsync(cancellationToken).ConfigureAwait(true);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to delete assistant {AssistantId}.", assistant.Id);
            ErrorOccurred?.Invoke(this, _localizer.Get("ErrorSaveFailed"));
        }
    }

    private async Task ReloadAssistantsAsync(CancellationToken cancellationToken)
    {
        try
        {
            var assistants = await _assistantService.ListAsync(cancellationToken).ConfigureAwait(true);

            Assistants.Clear();
            foreach (var assistant in assistants)
            {
                Assistants.Add(assistant);
            }

            HasAssistants = Assistants.Count > 0;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to load assistants.");
            ErrorOccurred?.Invoke(this, _localizer.Get("ErrorLoadFailed"));
        }
    }

    public async Task SetLanguageAsync(AppLanguage language, CancellationToken cancellationToken = default)
    {
        if (language == _settings.Current.Language)
        {
            return;
        }

        try
        {
            await _settings.SetLanguageAsync(language, cancellationToken).ConfigureAwait(true);
            Language = language;
            RestartRequired?.Invoke(this, EventArgs.Empty);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to save the language setting.");
            ErrorOccurred?.Invoke(this, _localizer.Get("ErrorSaveFailed"));
        }
    }

    public async Task SetThemeAsync(AppTheme theme, CancellationToken cancellationToken = default)
    {
        if (theme == _settings.Current.Theme)
        {
            return;
        }

        try
        {
            await _settings.SetThemeAsync(theme, cancellationToken).ConfigureAwait(true);
            Theme = theme;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to save the theme setting.");
            ErrorOccurred?.Invoke(this, _localizer.Get("ErrorSaveFailed"));
        }
    }

    public async Task<ProviderSaveResult> SaveProviderAsync(
        ProviderEditorInput input,
        CancellationToken cancellationToken = default)
    {
        try
        {
            var draft = new ProviderDraft(
                input.Id,
                input.Name,
                input.BaseUrl,
                input.DefaultModel,
                input.Models,
                input.ProviderType);

            await _providerService.SaveAsync(draft, input.ApiKey, cancellationToken).ConfigureAwait(true);
            await ReloadProvidersAsync(cancellationToken).ConfigureAwait(true);
            return ProviderSaveResult.Ok;
        }
        catch (ProviderValidationException ex)
        {
            return ProviderSaveResult.Fail(ex.Error);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to save a provider.");
            ErrorOccurred?.Invoke(this, _localizer.Get("ErrorSaveFailed"));
            return ProviderSaveResult.Fail(null);
        }
    }

    public async Task SaveMcpAsync(CancellationToken cancellationToken = default)
    {
        try
        {
            var arguments = McpArguments
                .Split(['\r', '\n'], StringSplitOptions.RemoveEmptyEntries | StringSplitOptions.TrimEntries)
                .ToList();

            await _settings.SetMcpAsync(
                McpEnabled,
                string.IsNullOrWhiteSpace(McpCommand) ? null : McpCommand.Trim(),
                arguments,
                cancellationToken).ConfigureAwait(true);

            await _mcpTools.RefreshAsync(cancellationToken).ConfigureAwait(true);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to save the MCP configuration.");
            ErrorOccurred?.Invoke(this, _localizer.Get("ErrorSaveFailed"));
        }
    }

    public async Task SaveWebSearchAsync(string? apiKey, CancellationToken cancellationToken = default)
    {
        var provider = SelectedWebSearchProvider?.Value;

        try
        {
            await _settings.SetWebSearchProviderAsync(provider, cancellationToken).ConfigureAwait(true);

            if (!string.IsNullOrWhiteSpace(apiKey) && WebSearchProviders.IsSupported(provider))
            {
                await _secretStore
                    .SetAsync(SecretKeyNames.ForWebSearch(provider!), apiKey, cancellationToken)
                    .ConfigureAwait(true);
            }
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to save the web search configuration.");
            ErrorOccurred?.Invoke(this, _localizer.Get("ErrorSaveFailed"));
        }
    }

    public async Task RefreshModelsAsync(CancellationToken cancellationToken = default)
    {
        if (SelectedProvider is not { } provider)
        {
            return;
        }

        try
        {
            var models = await _modelDiscovery.ListModelsAsync(provider, cancellationToken).ConfigureAwait(true);
            if (models.Count == 0)
            {
                ErrorOccurred?.Invoke(this, _localizer.Get("ErrorLoadFailed"));
                return;
            }

            var draft = new ProviderDraft(
                provider.Id,
                provider.Name,
                provider.BaseUrl,
                provider.DefaultModel,
                models,
                provider.ProviderType);

            await _providerService.SaveAsync(draft, newApiKey: null, cancellationToken).ConfigureAwait(true);
            await ReloadProvidersAsync(cancellationToken).ConfigureAwait(true);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to refresh models for provider {ProviderId}.", provider.Id);
            ErrorOccurred?.Invoke(this, _localizer.Get("ErrorLoadFailed"));
        }
    }

    public async Task DeleteProviderAsync(ProviderConfig provider, CancellationToken cancellationToken = default)
    {
        try
        {
            await _providerService.DeleteAsync(provider.Id, cancellationToken).ConfigureAwait(true);
            await ReloadProvidersAsync(cancellationToken).ConfigureAwait(true);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to delete provider {ProviderId}.", provider.Id);
            ErrorOccurred?.Invoke(this, _localizer.Get("ErrorSaveFailed"));
        }
    }

    private async Task ReloadProvidersAsync(CancellationToken cancellationToken)
    {
        try
        {
            var providers = await _providerService.ListAsync(cancellationToken).ConfigureAwait(true);

            Providers.Clear();
            foreach (var provider in providers)
            {
                Providers.Add(provider);
            }

            HasProviders = Providers.Count > 0;

            var selected = Providers.FirstOrDefault(provider => provider.Id == _settings.Current.CurrentProviderId)
                ?? Providers.FirstOrDefault();

            _suppressSelectionSync = true;
            try
            {
                SelectedProvider = selected;
                UpdateModels(selected);

                var desiredModel = _settings.Current.CurrentModel;
                SelectedModel = selected is null
                    ? null
                    : desiredModel is not null && selected.EffectiveModels.Contains(desiredModel, StringComparer.OrdinalIgnoreCase)
                        ? desiredModel
                        : selected.DefaultModel;
            }
            finally
            {
                _suppressSelectionSync = false;
            }

            if (selected is not null &&
                (selected.Id != _settings.Current.CurrentProviderId ||
                 !string.Equals(SelectedModel, _settings.Current.CurrentModel, StringComparison.Ordinal)))
            {
                await _settings.SetCurrentProviderAsync(selected.Id, SelectedModel, cancellationToken).ConfigureAwait(true);
            }
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to load providers.");
            ErrorOccurred?.Invoke(this, _localizer.Get("ErrorLoadFailed"));
        }
    }

    partial void OnSelectedProviderChanged(ProviderConfig? value)
    {
        if (_suppressSelectionSync || value is null)
        {
            return;
        }

        UpdateModels(value);
        var desiredModel = _settings.Current.CurrentModel;
        var model = desiredModel is not null &&
                    value.EffectiveModels.Contains(desiredModel, StringComparer.OrdinalIgnoreCase)
            ? desiredModel
            : value.DefaultModel;

        _suppressSelectionSync = true;
        try
        {
            SelectedModel = model;
        }
        finally
        {
            _suppressSelectionSync = false;
        }

        _ = PersistProviderSelectionAsync(value.Id, model);
    }

    partial void OnSelectedModelChanged(string? value)
    {
        if (_suppressSelectionSync || value is null)
        {
            return;
        }

        _ = PersistModelAsync(value);
    }

    private async Task PersistProviderSelectionAsync(string providerId, string? model)
    {
        try
        {
            await _settings.SetCurrentProviderAsync(providerId, model).ConfigureAwait(true);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to persist the provider selection.");
            ErrorOccurred?.Invoke(this, _localizer.Get("ErrorSaveFailed"));
        }
    }

    private async Task PersistModelAsync(string model)
    {
        try
        {
            await _settings.SetCurrentModelAsync(model).ConfigureAwait(true);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to persist the model selection.");
            ErrorOccurred?.Invoke(this, _localizer.Get("ErrorSaveFailed"));
        }
    }

    private void UpdateModels(ProviderConfig? provider)
    {
        Models.Clear();
        if (provider is null)
        {
            return;
        }

        foreach (var model in provider.EffectiveModels)
        {
            Models.Add(model);
        }
    }
}
