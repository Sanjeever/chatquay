using ChatQuay.Infrastructure.Markdown;

namespace ChatQuay.Tests.Infrastructure;

public sealed class MarkdownRendererTests
{
    private readonly MarkdownRenderer _renderer = new();

    [Fact]
    public void EscapesRawHtml()
    {
        var html = _renderer.ToHtml("<script>alert('x')</script>");

        Assert.DoesNotContain("<script>", html);
        Assert.Contains("&lt;script&gt;", html);
    }

    [Theory]
    [InlineData("[click](javascript:alert(1))")]
    [InlineData("[click](JaVaScRiPt:alert(1))")]
    [InlineData("[click](vbscript:msgbox(1))")]
    [InlineData("![img](file:///C:/secret.txt)")]
    public void ReplacesUnsafeLinkSchemes(string markdown)
    {
        var html = _renderer.ToHtml(markdown);

        Assert.DoesNotContain("javascript:", html, StringComparison.OrdinalIgnoreCase);
        Assert.DoesNotContain("vbscript:", html, StringComparison.OrdinalIgnoreCase);
        Assert.DoesNotContain("file:///", html, StringComparison.OrdinalIgnoreCase);
    }

    [Fact]
    public void KeepsSafeLinks()
    {
        var html = _renderer.ToHtml("[site](https://example.com/path)");

        Assert.Contains("href=\"https://example.com/path\"", html);
    }

    [Fact]
    public void RendersTables()
    {
        var markdown = "| A | B |\n|---|---|\n| 1 | 2 |\n";

        var html = _renderer.ToHtml(markdown);

        Assert.Contains("<table>", html);
        Assert.Contains("<td>1</td>", html);
    }

    [Fact]
    public void RendersFencedCodeWithLanguageClass()
    {
        var markdown = "```csharp\nvar x = 1;\n```\n";

        var html = _renderer.ToHtml(markdown);

        Assert.Contains("class=\"language-csharp\"", html);
        Assert.Contains("var x = 1;", html);
    }

    [Fact]
    public void RendersListsAndBlockquotes()
    {
        var markdown = "- one\n- two\n\n> quote\n";

        var html = _renderer.ToHtml(markdown);

        Assert.Contains("<ul>", html);
        Assert.Contains("<blockquote>", html);
    }

    [Fact]
    public void EmptyInputProducesEmptyOutput()
    {
        Assert.Equal(string.Empty, _renderer.ToHtml(string.Empty));
    }
}
