using System.Text.Json;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Providers.OpenAiCompatible;

namespace ChatQuay.Tests.Infrastructure;

public sealed class OpenAiRequestSerializerTests
{
    [Fact]
    public void SerializesModelMessagesAndStreamOptions()
    {
        var request = new ChatRequest("test-model",
        [
            ChatMessage.Text(MessageRole.System, "You are helpful."),
            ChatMessage.Text(MessageRole.User, "Hello"),
            ChatMessage.Text(MessageRole.Assistant, "Hi!"),
        ]);

        var json = OpenAiRequestSerializer.Serialize(request);
        using var document = JsonDocument.Parse(json);
        var root = document.RootElement;

        Assert.Equal("test-model", root.GetProperty("model").GetString());
        Assert.True(root.GetProperty("stream").GetBoolean());
        Assert.True(root.GetProperty("stream_options").GetProperty("include_usage").GetBoolean());

        var messages = root.GetProperty("messages");
        Assert.Equal(3, messages.GetArrayLength());
        Assert.Equal("system", messages[0].GetProperty("role").GetString());
        Assert.Equal("You are helpful.", messages[0].GetProperty("content").GetString());
        Assert.Equal("user", messages[1].GetProperty("role").GetString());
        Assert.Equal("assistant", messages[2].GetProperty("role").GetString());
    }

    [Fact]
    public void ConcatenatesTextPartsIntoStringContent()
    {
        var message = new ChatMessage(MessageRole.User,
        [
            new TextContentPart("part one "),
            new TextContentPart("part two"),
        ]);

        var json = OpenAiRequestSerializer.Serialize(new ChatRequest("m", [message]));
        using var document = JsonDocument.Parse(json);

        Assert.Equal(
            "part one part two",
            document.RootElement.GetProperty("messages")[0].GetProperty("content").GetString());
    }

    [Theory]
    [InlineData("https://api.example.com/v1", "https://api.example.com/v1/chat/completions")]
    [InlineData("https://api.example.com/v1/", "https://api.example.com/v1/chat/completions")]
    public void BuildsChatCompletionsUrl(string baseUrl, string expected)
    {
        Assert.Equal(expected, OpenAiRequestSerializer.BuildChatCompletionsUrl(baseUrl));
    }
}
