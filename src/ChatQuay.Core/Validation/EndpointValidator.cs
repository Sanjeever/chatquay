namespace ChatQuay.Core.Validation;

public enum EndpointValidationError
{
    None = 0,
    Empty,
    InvalidUri,
    UnsupportedScheme,
    InsecureRemoteHost,
    CredentialsNotAllowed,
    QueryOrFragmentNotAllowed,
}

/// <summary>
/// Validates user-supplied API base URLs before they are stored or used.
/// HTTP is only accepted for loopback hosts to avoid sending API keys in clear text.
/// </summary>
public static class EndpointValidator
{
    public static bool TryValidate(string? baseUrl, out string normalized, out EndpointValidationError error)
    {
        normalized = string.Empty;

        if (string.IsNullOrWhiteSpace(baseUrl))
        {
            error = EndpointValidationError.Empty;
            return false;
        }

        var candidate = baseUrl.Trim();
        if (!Uri.TryCreate(candidate, UriKind.Absolute, out var uri) || string.IsNullOrWhiteSpace(uri.Host))
        {
            error = EndpointValidationError.InvalidUri;
            return false;
        }

        if (!uri.Scheme.Equals(Uri.UriSchemeHttps, StringComparison.OrdinalIgnoreCase) &&
            !uri.Scheme.Equals(Uri.UriSchemeHttp, StringComparison.OrdinalIgnoreCase))
        {
            error = EndpointValidationError.UnsupportedScheme;
            return false;
        }

        if (!string.IsNullOrEmpty(uri.UserInfo))
        {
            error = EndpointValidationError.CredentialsNotAllowed;
            return false;
        }

        if (!string.IsNullOrEmpty(uri.Query) || !string.IsNullOrEmpty(uri.Fragment))
        {
            error = EndpointValidationError.QueryOrFragmentNotAllowed;
            return false;
        }

        if (uri.Scheme.Equals(Uri.UriSchemeHttp, StringComparison.OrdinalIgnoreCase) && !IsLoopback(uri))
        {
            error = EndpointValidationError.InsecureRemoteHost;
            return false;
        }

        normalized = candidate.TrimEnd('/');
        error = EndpointValidationError.None;
        return true;
    }

    private static bool IsLoopback(Uri uri) =>
        uri.IsLoopback ||
        uri.Host.Equals("localhost", StringComparison.OrdinalIgnoreCase) ||
        uri.Host.Equals("127.0.0.1", StringComparison.Ordinal) ||
        uri.Host.Equals("[::1]", StringComparison.Ordinal);
}
