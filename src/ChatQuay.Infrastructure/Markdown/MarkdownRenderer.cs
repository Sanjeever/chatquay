using ChatQuay.Core.Abstractions;
using Markdig;
using Markdig.Syntax;
using Markdig.Syntax.Inlines;

namespace ChatQuay.Infrastructure.Markdown;

/// <summary>
/// Renders untrusted Markdown to an HTML fragment. Raw HTML is disabled and
/// link targets are restricted to safe schemes. Output is additionally
/// constrained by the chat page's Content-Security-Policy.
/// </summary>
public sealed class MarkdownRenderer : IMarkdownRenderer
{
    private static readonly MarkdownPipeline Pipeline = new MarkdownPipelineBuilder()
        .DisableHtml()
        .UseAdvancedExtensions()
        .Build();

    public string ToHtml(string markdown)
    {
        if (string.IsNullOrEmpty(markdown))
        {
            return string.Empty;
        }

        var document = global::Markdig.Markdown.Parse(markdown, Pipeline);
        foreach (var link in document.Descendants<LinkInline>())
        {
            if (!IsSafeUrl(link.Url))
            {
                link.Url = "#";
            }
        }

        return global::Markdig.Markdown.ToHtml(document, Pipeline);
    }

    internal static bool IsSafeUrl(string? url)
    {
        if (string.IsNullOrWhiteSpace(url))
        {
            return true;
        }

        var value = url.Trim();
        var colon = value.IndexOf(':');
        if (colon < 0)
        {
            return true;
        }

        var schemeCandidate = value[..colon];
        if (schemeCandidate.IndexOfAny(['/', '?', '#']) >= 0)
        {
            return true;
        }

        if (!IsScheme(schemeCandidate))
        {
            return false;
        }

        return schemeCandidate.Equals("http", StringComparison.OrdinalIgnoreCase)
            || schemeCandidate.Equals("https", StringComparison.OrdinalIgnoreCase)
            || schemeCandidate.Equals("mailto", StringComparison.OrdinalIgnoreCase);
    }

    private static bool IsScheme(string value)
    {
        if (value.Length == 0 || !char.IsAsciiLetter(value[0]))
        {
            return false;
        }

        foreach (var character in value)
        {
            if (!char.IsAsciiLetterOrDigit(character) && character is not ('+' or '-' or '.'))
            {
                return false;
            }
        }

        return true;
    }
}
