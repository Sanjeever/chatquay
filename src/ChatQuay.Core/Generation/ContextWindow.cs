using ChatQuay.Core.Models;

namespace ChatQuay.Core.Generation;

/// <summary>
/// Estimates token usage and trims old conversation messages so a request fits
/// a concrete context budget. Estimation is deliberately conservative.
/// </summary>
public static class ContextWindow
{
    public const int DefaultTokenLimit = 32_000;

    private const int MessageOverheadTokens = 4;

    public static IReadOnlyList<ChatMessage> Trim(
        IReadOnlyList<ChatMessage> messages,
        int? tokenLimit = null)
    {
        ArgumentNullException.ThrowIfNull(messages);

        var limit = tokenLimit is > 0 ? tokenLimit.Value : DefaultTokenLimit;
        if (messages.Count == 0)
        {
            return messages;
        }

        var systemMessages = messages.Where(message => message.Role == MessageRole.System).ToList();
        var conversation = messages.Where(message => message.Role != MessageRole.System).ToList();
        if (conversation.Count == 0)
        {
            return messages;
        }

        var used = systemMessages.Sum(EstimateTokens);
        var kept = new List<ChatMessage>();

        for (var index = conversation.Count - 1; index >= 0; index--)
        {
            var cost = EstimateTokens(conversation[index]);
            if (kept.Count > 0 && used + cost > limit)
            {
                break;
            }

            kept.Add(conversation[index]);
            used += cost;
        }

        kept.Reverse();

        var result = new List<ChatMessage>(systemMessages.Count + kept.Count);
        result.AddRange(systemMessages);
        result.AddRange(kept);
        return result;
    }

    public static int EstimateTokens(ChatMessage message) =>
        EstimateTokens(message.PlainText)
        + MessageOverheadTokens
        + (message.Content.OfType<ImageContentPart>().Count() * 1000);

    public static int EstimateTokens(string? text)
    {
        if (string.IsNullOrEmpty(text))
        {
            return 0;
        }

        var tokens = 0.0;
        foreach (var character in text)
        {
            // ASCII text averages roughly four characters per token; CJK text
            // is closer to one token per character. 0.75 over-estimates safely.
            tokens += char.IsAscii(character) ? 0.25 : 0.75;
        }

        return (int)Math.Ceiling(tokens);
    }
}
