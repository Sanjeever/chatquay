using ChatQuay.Core.Generation;
using ChatQuay.Core.Models;

namespace ChatQuay.Tests.Infrastructure;

public sealed class ContextWindowTests
{
    [Fact]
    public void KeepsSystemPromptAndNewestMessagesWithinBudget()
    {
        var system = ChatMessage.Text(MessageRole.System, "sys");
        var firstUser = ChatMessage.Text(MessageRole.User, new string('a', 1000));
        var assistant = ChatMessage.Text(MessageRole.Assistant, new string('b', 1000));
        var lastUser = ChatMessage.Text(MessageRole.User, "latest");

        var trimmed = ContextWindow.Trim([system, firstUser, assistant, lastUser], 500);

        Assert.Equal(3, trimmed.Count);
        Assert.Equal(MessageRole.System, trimmed[0].Role);
        Assert.Equal(assistant, trimmed[1]);
        Assert.Equal(lastUser, trimmed[2]);
    }

    [Fact]
    public void AlwaysKeepsTheLastMessage()
    {
        var messages = new List<ChatMessage>
        {
            ChatMessage.Text(MessageRole.System, "sys"),
            ChatMessage.Text(MessageRole.User, new string('a', 10_000)),
            ChatMessage.Text(MessageRole.Assistant, new string('b', 10_000)),
            ChatMessage.Text(MessageRole.User, new string('c', 10_000)),
        };

        var trimmed = ContextWindow.Trim(messages, 100);

        Assert.Equal(2, trimmed.Count);
        Assert.Equal(MessageRole.System, trimmed[0].Role);
        Assert.Equal(messages[^1], trimmed[1]);
    }

    [Fact]
    public void LeavesMessagesUntouchedWhenTheyFit()
    {
        var messages = new List<ChatMessage>
        {
            ChatMessage.Text(MessageRole.System, "sys"),
            ChatMessage.Text(MessageRole.User, "hello"),
            ChatMessage.Text(MessageRole.Assistant, "hi"),
        };

        var trimmed = ContextWindow.Trim(messages, 10_000);

        Assert.Equal(messages, trimmed);
    }

    [Fact]
    public void EstimatesCjkTextMoreConservativelyThanAscii()
    {
        var ascii = ContextWindow.EstimateTokens("abcdefgh");
        var cjk = ContextWindow.EstimateTokens("你好世界你好世界");

        Assert.True(cjk > ascii);
    }
}
