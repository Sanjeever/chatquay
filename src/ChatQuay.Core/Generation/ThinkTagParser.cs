using System.Text;

namespace ChatQuay.Core.Generation;

/// <summary>
/// Splits inline <c>think</c> blocks from assistant text. Models that do not
/// expose structured reasoning often emit <c>&lt;think&gt;...&lt;/think&gt;</c>
/// in the normal content stream.
/// </summary>
public static class ThinkTagParser
{
    private const string OpenTag = "<think";
    private const string CloseTag = "</think";

    public static (string Reasoning, string Content) Split(string? text)
    {
        if (string.IsNullOrEmpty(text))
        {
            return (string.Empty, text ?? string.Empty);
        }

        var lower = text.ToLowerInvariant();
        var open = FindTag(lower, OpenTag, 0);
        if (open < 0)
        {
            return (string.Empty, text);
        }

        var reasoning = new StringBuilder();
        var content = new StringBuilder();
        var position = 0;

        while (open >= 0)
        {
            if (open > position)
            {
                content.Append(text, position, open - position);
            }

            var openEnd = text.IndexOf('>', open);
            if (openEnd < 0)
            {
                content.Append(text, open, text.Length - open);
                position = text.Length;
                break;
            }

            var close = FindTag(lower, CloseTag, openEnd + 1);
            if (close < 0)
            {
                AppendReasoning(reasoning, text, openEnd + 1, text.Length - openEnd - 1);
                position = text.Length;
                break;
            }

            var closeEnd = text.IndexOf('>', close);
            if (closeEnd < 0)
            {
                AppendReasoning(reasoning, text, openEnd + 1, text.Length - openEnd - 1);
                position = text.Length;
                break;
            }

            AppendReasoning(reasoning, text, openEnd + 1, close - openEnd - 1);
            position = closeEnd + 1;
            open = FindTag(lower, OpenTag, position);
        }

        if (position < text.Length)
        {
            content.Append(text, position, text.Length - position);
        }

        return (reasoning.ToString().Trim(), content.ToString().Trim());
    }

    private static void AppendReasoning(StringBuilder builder, string text, int start, int length)
    {
        if (length <= 0)
        {
            return;
        }

        if (builder.Length > 0)
        {
            builder.Append('\n');
        }

        builder.Append(text, start, length);
    }

    private static int FindTag(string lower, string tag, int start)
    {
        var index = start;
        while (index < lower.Length)
        {
            index = lower.IndexOf(tag, index, StringComparison.Ordinal);
            if (index < 0)
            {
                return -1;
            }

            var after = index + tag.Length;
            if (after >= lower.Length || lower[after] == '>' || char.IsWhiteSpace(lower[after]))
            {
                return index;
            }

            index++;
        }

        return -1;
    }
}
