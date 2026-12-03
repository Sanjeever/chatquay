namespace ChatQuay.Core.Models;

/// <summary>
/// Optional generation settings applied to a provider request.
/// </summary>
public sealed record ChatOptions
{
    public string? SystemPrompt { get; init; }

    public double? Temperature { get; init; }

    public double? TopP { get; init; }

    public int? MaxOutputTokens { get; init; }

    public int? ContextTokenLimit { get; init; }

    public IReadOnlyList<IChatTool>? Tools { get; init; }
}
