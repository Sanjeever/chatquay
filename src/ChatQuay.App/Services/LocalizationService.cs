using System.Globalization;
using System.Runtime.InteropServices;
using Microsoft.Extensions.Logging;
using Microsoft.Windows.ApplicationModel.Resources;

namespace ChatQuay.App.Services;

/// <summary>
/// Reads strings from the app's MRT resources. The default resource context
/// follows <c>ApplicationLanguages.PrimaryLanguageOverride</c>, which the app
/// sets from persisted settings before any localized UI is created.
/// </summary>
public sealed class LocalizationService(ILogger<LocalizationService> logger) : ILocalizer
{
    private const int NamedResourceNotFound = unchecked((int)0x80073B17);

    private readonly ResourceLoader _loader = new();

    public string Get(string key)
    {
        var value = TryGet(key);

        // MRT stores x:Uid-style keys such as "SaveButton.Content" as a
        // hierarchy ("SaveButton/Content"). Code that reuses an x:Uid resource
        // key therefore has to ask for the slash-separated path.
        if (string.IsNullOrEmpty(value) && key.Contains('.'))
        {
            value = TryGet(key.Replace('.', '/'));
        }

        if (!string.IsNullOrEmpty(value))
        {
            return value;
        }

        logger.LogWarning("Missing localized resource '{Key}'.", key);
        return key;
    }

    public string Format(string key, params object?[] args) =>
        string.Format(CultureInfo.CurrentCulture, Get(key), args);

    private string? TryGet(string key)
    {
        try
        {
            return _loader.GetString(key);
        }
        catch (COMException ex) when (ex.HResult == NamedResourceNotFound)
        {
            return null;
        }
    }
}
