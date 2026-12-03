using ChatQuay.Core.Generation;

namespace ChatQuay.Tests.Infrastructure;

public sealed class ThinkTagParserTests
{
    [Theory]
    [InlineData("plain answer", "", "plain answer")]
    [InlineData(" before <think>step one</think> after", "step one", "before  after")]
    [InlineData("<think>one</think>a<think>two</think>b", "one\ntwo", "ab")]
    [InlineData("<THINK >upper</THINK > done", "upper", "done")]
    [InlineData("prefix <think>still thinking", "still thinking", "prefix")]
    [InlineData("<think", "", "<think")]
    public void SplitsReasoningFromContent(string input, string expectedReasoning, string expectedContent)
    {
        var (reasoning, content) = ThinkTagParser.Split(input);

        Assert.Equal(expectedReasoning, reasoning);
        Assert.Equal(expectedContent, content);
    }
}
