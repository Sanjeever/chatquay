namespace ChatQuay.Core.Models;

/// <summary>
/// A reusable assistant configuration: system prompt, optional default model
/// and generation parameters. Conversations snapshot these values when they
/// send their first message.
/// </summary>
public sealed record Assistant(
    Guid Id,
    string Name,
    string SystemPrompt,
    string? ProviderId,
    string? Model,
    double? Temperature,
    double? TopP,
    int? MaxOutputTokens,
    DateTimeOffset CreatedAt,
    DateTimeOffset UpdatedAt)
{
    /// <summary>
    /// Token budget used when trimming the conversation before a request.
    /// Null uses the application default.
    /// </summary>
    public int? ContextTokenLimit { get; init; }
}

/// <summary>
/// Editable assistant fields submitted from the UI.
/// </summary>
public sealed record AssistantDraft(
    string? Id,
    string Name,
    string SystemPrompt,
    string? ProviderId,
    string? Model,
    double? Temperature,
    double? TopP,
    int? MaxOutputTokens)
{
    public int? ContextTokenLimit { get; init; }
}
