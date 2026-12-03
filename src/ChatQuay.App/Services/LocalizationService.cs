using System.Globalization;
using System.Resources;
using Microsoft.Extensions.Logging;

namespace ChatQuay.App.Services;

/// <summary>
/// Reads strings from the embedded .resx resources. The current UI culture is
/// set from persisted settings before any localized UI is created, so the
/// application still requires a restart after a language change.
/// </summary>
public sealed class LocalizationService(ILogger<LocalizationService> logger) : ILocalizer
{
    private readonly ResourceManager _resources = new(
        "ChatQuay.App.Strings.Resources",
        typeof(LocalizationService).Assembly);

    public string Get(string key)
    {
        var value = _resources.GetString(key, CultureInfo.CurrentUICulture);
        if (!string.IsNullOrEmpty(value))
        {
            return value;
        }

        logger.LogWarning("Missing localized resource '{Key}'.", key);
        return key;
    }

    public string Format(string key, params object?[] args) =>
        string.Format(CultureInfo.CurrentCulture, Get(key), args);
}

/// <summary>
/// Lets XAML markup extensions resolve localized strings without a service
/// locator. The instance is assigned once during application startup.
/// </summary>
public static class LocalizationProvider
{
    public static ILocalizer? Current { get; set; }

    public static string Get(string key) =>
        Current?.Get(key) ?? key;
}
