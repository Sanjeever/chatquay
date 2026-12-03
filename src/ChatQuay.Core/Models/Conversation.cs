namespace ChatQuay.Core.Models;

/// <summary>
/// A conversation thread. An empty title means the user has not named it yet
/// and the UI should show a localized placeholder.
/// </summary>
/// <remarks>
/// The generation settings are snapshotted on the first send so later changes
/// to the selected provider, model or assistant never rewrite history.
/// </remarks>
public sealed record Conversation(
    Guid Id,
    string Title,
    DateTimeOffset CreatedAt,
    DateTimeOffset UpdatedAt,
    IReadOnlyList<Message> Messages)
{
    public Guid? AssistantId { get; init; }

    public string? ProviderId { get; init; }

    public string? ModelId { get; init; }

    public string? SystemPrompt { get; init; }

    public double? Temperature { get; init; }

    public double? TopP { get; init; }

    public int? MaxOutputTokens { get; init; }

    public int? ContextTokenLimit { get; init; }

    public bool IsConfigured { get; init; }
}
