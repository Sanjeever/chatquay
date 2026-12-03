namespace ChatQuay.Core.Security;

/// <summary>
/// Stable keys used to address secrets in the platform secret store.
/// </summary>
public static class SecretKeyNames
{
    public static string ForProvider(string providerId) => $"provider:{providerId}";

    public static string ForWebSearch(string provider) => $"websearch:{provider}";
}
