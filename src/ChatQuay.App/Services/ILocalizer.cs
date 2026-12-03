namespace ChatQuay.App.Services;

/// <summary>
/// Provides localized strings for code-behind and view models.
/// </summary>
public interface ILocalizer
{
    string Get(string key);

    string Format(string key, params object?[] args);
}
