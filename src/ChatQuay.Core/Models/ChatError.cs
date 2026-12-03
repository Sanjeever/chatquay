namespace ChatQuay.Core.Models;

/// <summary>
/// High-level error categories a provider can report to the UI.
/// </summary>
public enum ChatErrorKind
{
    Network,
    Authentication,
    RateLimit,
    InvalidRequest,
    Server,
    InvalidResponse,
}

/// <summary>
/// A generation failure. <see cref="Detail"/> is diagnostic text for logs and
/// must not be shown to users verbatim; the UI localizes by <see cref="Kind"/>.
/// </summary>
public sealed record ChatError(ChatErrorKind Kind, int? StatusCode, string? Detail)
{
    public static ChatError Network(string? detail = null) => new(ChatErrorKind.Network, null, detail);
}
