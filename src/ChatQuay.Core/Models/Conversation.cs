namespace ChatQuay.Core.Models;

/// <summary>
/// A conversation thread. An empty title means the user has not named it yet
/// and the UI should show a localized placeholder.
/// </summary>
public sealed record Conversation(
    Guid Id,
    string Title,
    DateTimeOffset CreatedAt,
    DateTimeOffset UpdatedAt,
    IReadOnlyList<Message> Messages);
