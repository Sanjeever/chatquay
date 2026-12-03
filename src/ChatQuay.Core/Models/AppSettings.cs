namespace ChatQuay.Core.Models;

/// <summary>
/// UI language of the application.
/// </summary>
public enum AppLanguage
{
    English = 0,
    SimplifiedChinese = 1,
}

public static class AppLanguageCodes
{
    public const string English = "en-US";
    public const string SimplifiedChinese = "zh-CN";

    public static string ToCultureCode(this AppLanguage language) =>
        language == AppLanguage.SimplifiedChinese ? SimplifiedChinese : English;

    /// <summary>
    /// Maps a system culture name to a supported language. Any Chinese culture
    /// variant is treated as Simplified Chinese; everything else falls back to English.
    /// </summary>
    public static AppLanguage FromSystemCulture(string? cultureName) =>
        !string.IsNullOrWhiteSpace(cultureName) &&
        cultureName.StartsWith("zh", StringComparison.OrdinalIgnoreCase)
            ? AppLanguage.SimplifiedChinese
            : AppLanguage.English;

    public static AppLanguage FromCultureCode(string? cultureCode) => cultureCode switch
    {
        SimplifiedChinese => AppLanguage.SimplifiedChinese,
        English => AppLanguage.English,
        _ => AppLanguage.English,
    };
}

/// <summary>
/// Application color theme.
/// </summary>
public enum AppTheme
{
    System = 0,
    Light = 1,
    Dark = 2,
}

public static class AppThemeValues
{
    public const string System = "system";
    public const string Light = "light";
    public const string Dark = "dark";

    public static string ToStorageValue(this AppTheme theme) => theme switch
    {
        AppTheme.Light => Light,
        AppTheme.Dark => Dark,
        _ => System,
    };

    public static AppTheme FromStorageValue(string? value) => value switch
    {
        Light => AppTheme.Light,
        Dark => AppTheme.Dark,
        _ => AppTheme.System,
    };
}

/// <summary>
/// Persisted application settings.
/// </summary>
public sealed record AppSettings
{
    public AppLanguage Language { get; init; } = AppLanguage.English;

    public AppTheme Theme { get; init; } = AppTheme.System;

    public string? CurrentProviderId { get; init; }

    public string? CurrentModel { get; init; }

    public string? WebSearchProvider { get; init; }

    public bool McpEnabled { get; init; }

    public string? McpCommand { get; init; }

    public IReadOnlyList<string> McpArguments { get; init; } = [];
}

public static class WebSearchProviders
{
    public const string Tavily = "tavily";
    public const string Brave = "brave";

    public static bool IsSupported(string? provider) =>
        provider is Tavily or Brave;
}
