namespace ChatQuay.Core.Models;

/// <summary>
/// Generation settings snapshotted by a conversation when it first sends.
/// Later changes to the global selection or the assistant do not rewrite it.
/// </summary>
public sealed record ConversationConfig(
    Guid? AssistantId,
    string? ProviderId,
    string? ModelId,
    string? SystemPrompt,
    double? Temperature,
    double? TopP,
    int? MaxOutputTokens)
{
    public int? ContextTokenLimit { get; init; }
}
