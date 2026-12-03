using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using Microsoft.Extensions.Logging;

namespace ChatQuay.App.Services;

/// <summary>
/// Holds the current settings in memory and persists changes. Events are raised
/// on the thread that calls <see cref="UpdateAsync"/>.
/// </summary>
public sealed class AppSettingsService(
    ISettingsRepository repository,
    ILogger<AppSettingsService> logger)
{
    private readonly SemaphoreSlim _gate = new(1, 1);

    public AppSettings Current { get; private set; } = new();

    public event EventHandler<AppSettings>? Changed;

    public async Task InitializeAsync(CancellationToken cancellationToken = default)
    {
        Current = await repository.LoadAsync(cancellationToken).ConfigureAwait(false);
        logger.LogInformation(
            "Loaded settings: language={Language}, theme={Theme}",
            Current.Language,
            Current.Theme);
    }

    public async Task UpdateAsync(Func<AppSettings, AppSettings> mutate, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(mutate);

        await _gate.WaitAsync(cancellationToken).ConfigureAwait(true);
        try
        {
            var updated = mutate(Current);
            if (updated == Current)
            {
                return;
            }

            await repository.SaveAsync(updated, cancellationToken).ConfigureAwait(true);
            Current = updated;
            Changed?.Invoke(this, Current);
        }
        finally
        {
            _gate.Release();
        }
    }

    public Task SetLanguageAsync(AppLanguage language, CancellationToken cancellationToken = default) =>
        UpdateAsync(settings => settings with { Language = language }, cancellationToken);

    public Task SetThemeAsync(AppTheme theme, CancellationToken cancellationToken = default) =>
        UpdateAsync(settings => settings with { Theme = theme }, cancellationToken);

    public Task SetCurrentProviderAsync(
        string? providerId,
        string? model,
        CancellationToken cancellationToken = default) =>
        UpdateAsync(
            settings => settings with { CurrentProviderId = providerId, CurrentModel = model },
            cancellationToken);

    public Task SetCurrentModelAsync(string? model, CancellationToken cancellationToken = default) =>
        UpdateAsync(settings => settings with { CurrentModel = model }, cancellationToken);

    public Task SetWebSearchProviderAsync(string? provider, CancellationToken cancellationToken = default) =>
        UpdateAsync(settings => settings with { WebSearchProvider = provider }, cancellationToken);

    public Task SetMcpAsync(
        bool enabled,
        string? command,
        IReadOnlyList<string> arguments,
        CancellationToken cancellationToken = default) =>
        UpdateAsync(
            settings => settings with
            {
                McpEnabled = enabled,
                McpCommand = command,
                McpArguments = arguments,
            },
            cancellationToken);
}
