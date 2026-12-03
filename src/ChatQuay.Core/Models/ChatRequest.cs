namespace ChatQuay.Core.Models;

/// <summary>
/// A provider-independent chat completion request.
/// </summary>
public sealed record ChatRequest(string Model, IReadOnlyList<ChatMessage> Messages)
{
    public double? Temperature { get; init; }

    public double? TopP { get; init; }

    public int? MaxOutputTokens { get; init; }

    public IReadOnlyList<ToolDefinition>? Tools { get; init; }
}
