namespace ChatQuay.Core.Abstractions;

/// <summary>
/// Converts untrusted Markdown to safe HTML fragments for display.
/// </summary>
public interface IMarkdownRenderer
{
    string ToHtml(string markdown);
}
