namespace ChatQuay.Core.Conversations;

/// <summary>
/// Derives a short, stable conversation title from the first user message.
/// </summary>
public static class ConversationTitles
{
    public const int MaxLength = 60;

    public static string FromUserText(string text)
    {
        if (string.IsNullOrWhiteSpace(text))
        {
            return string.Empty;
        }

        var normalized = string.Join(' ', text.Split((char[]?)null, StringSplitOptions.RemoveEmptyEntries));
        if (normalized.Length <= MaxLength)
        {
            return normalized;
        }

        var cut = normalized.LastIndexOf(' ', MaxLength - 1);
        if (cut < MaxLength / 2)
        {
            cut = MaxLength;
        }

        return normalized[..cut].TrimEnd() + "…";
    }
}
