namespace ChatQuay.Core.Models;

/// <summary>
/// Token accounting reported by a provider. Any field may be missing because
/// not every OpenAI-compatible endpoint reports usage.
/// </summary>
public sealed record TokenUsage(int? PromptTokens, int? CompletionTokens, int? TotalTokens)
{
    public static TokenUsage? Create(int? prompt, int? completion, int? total)
    {
        if (prompt is null && completion is null && total is null)
        {
            return null;
        }

        return new TokenUsage(prompt, completion, total);
    }
}
