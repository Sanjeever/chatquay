using System.Globalization;
using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Persistence.Entities;
using Microsoft.EntityFrameworkCore;

namespace ChatQuay.Infrastructure.Persistence.Repositories;

public sealed class SettingsRepository(IDbContextFactory<ChatQuayDbContext> contextFactory) : ISettingsRepository
{
    private const string LanguageKey = "language";
    private const string ThemeKey = "theme";
    private const string ProviderIdKey = "current_provider_id";
    private const string ModelKey = "current_model";
    private const string WebSearchProviderKey = "web_search_provider";

    public async Task<AppSettings> LoadAsync(CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var values = await db.Settings
            .AsNoTracking()
            .ToDictionaryAsync(setting => setting.Key, setting => setting.Value, cancellationToken)
            .ConfigureAwait(false);

        var language = values.TryGetValue(LanguageKey, out var storedLanguage)
            ? AppLanguageCodes.FromCultureCode(storedLanguage)
            : AppLanguageCodes.FromSystemCulture(CultureInfo.CurrentUICulture.Name);

        return new AppSettings
        {
            Language = language,
            Theme = AppThemeValues.FromStorageValue(values.GetValueOrDefault(ThemeKey)),
            CurrentProviderId = values.GetValueOrDefault(ProviderIdKey),
            CurrentModel = values.GetValueOrDefault(ModelKey),
            WebSearchProvider = values.GetValueOrDefault(WebSearchProviderKey),
        };
    }

    public async Task SaveAsync(AppSettings settings, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(settings);

        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var rows = await db.Settings.ToDictionaryAsync(setting => setting.Key, cancellationToken).ConfigureAwait(false);

        SetValue(db, rows, LanguageKey, settings.Language.ToCultureCode());
        SetValue(db, rows, ThemeKey, settings.Theme.ToStorageValue());
        SetValue(db, rows, ProviderIdKey, settings.CurrentProviderId ?? string.Empty);
        SetValue(db, rows, ModelKey, settings.CurrentModel ?? string.Empty);
        SetValue(db, rows, WebSearchProviderKey, settings.WebSearchProvider ?? string.Empty);

        await db.SaveChangesAsync(cancellationToken).ConfigureAwait(false);
    }

    private static void SetValue(
        ChatQuayDbContext db,
        Dictionary<string, SettingEntity> rows,
        string key,
        string value)
    {
        if (rows.TryGetValue(key, out var row))
        {
            row.Value = value;
            return;
        }

        db.Settings.Add(new SettingEntity { Key = key, Value = value });
    }
}
