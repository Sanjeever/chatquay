using System.Text.Json;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Providers.Anthropic;

namespace ChatQuay.Tests.Infrastructure;

public sealed class AnthropicRequestSerializerTests
{
    [Fact]
    public void SerializesSystemPromptAndMessages()
    {
        var request = new ChatRequest("test-model",
        [
            ChatMessage.Text(MessageRole.System, "You are helpful."),
            ChatMessage.Text(MessageRole.User, "Hello"),
            ChatMessage.Text(MessageRole.Assistant, "Hi!"),
            ChatMessage.Text(MessageRole.User, "Again"),
        ])
        {
            MaxOutputTokens = 256,
            Temperature = 0.4,
            TopP = 0.9,
        };

        var json = AnthropicRequestSerializer.Serialize(request);
        using var document = JsonDocument.Parse(json);
        var root = document.RootElement;

        Assert.Equal("test-model", root.GetProperty("model").GetString());
        Assert.Equal(256, root.GetProperty("max_tokens").GetInt32());
        Assert.True(root.GetProperty("stream").GetBoolean());
        Assert.Equal("You are helpful.", root.GetProperty("system").GetString());
        Assert.Equal(0.4, root.GetProperty("temperature").GetDouble());
        Assert.Equal(0.9, root.GetProperty("top_p").GetDouble());

        var messages = root.GetProperty("messages");
        Assert.Equal(3, messages.GetArrayLength());
        Assert.Equal("user", messages[0].GetProperty("role").GetString());
        Assert.Equal("assistant", messages[1].GetProperty("role").GetString());
        Assert.Equal("user", messages[2].GetProperty("role").GetString());
    }

    [Fact]
    public void SerializesImagesAsBase64Blocks()
    {
        var message = new ChatMessage(MessageRole.User,
        [
            new TextContentPart("look"),
            new ImageContentPart("image/png", "data:image/png;base64,AAAA"),
        ]);

        var json = AnthropicRequestSerializer.Serialize(new ChatRequest("m", [message]));
        using var document = JsonDocument.Parse(json);
        var content = document.RootElement.GetProperty("messages")[0].GetProperty("content");

        Assert.Equal(JsonValueKind.Array, content.ValueKind);
        Assert.Equal(2, content.GetArrayLength());
        Assert.Equal("text", content[0].GetProperty("type").GetString());
        Assert.Equal("image", content[1].GetProperty("type").GetString());
        Assert.Equal("base64", content[1].GetProperty("source").GetProperty("type").GetString());
        Assert.Equal("image/png", content[1].GetProperty("source").GetProperty("media_type").GetString());
        Assert.Equal("AAAA", content[1].GetProperty("source").GetProperty("data").GetString());
    }

    [Fact]
    public void MergesConsecutiveSameRoleMessages()
    {
        var request = new ChatRequest("m",
        [
            ChatMessage.Text(MessageRole.User, "one"),
            ChatMessage.Text(MessageRole.User, "two"),
            ChatMessage.Text(MessageRole.Assistant, "three"),
        ]);

        var json = AnthropicRequestSerializer.Serialize(request);
        using var document = JsonDocument.Parse(json);
        var messages = document.RootElement.GetProperty("messages");

        Assert.Equal(2, messages.GetArrayLength());
        Assert.Equal("one\n\ntwo", messages[0].GetProperty("content").GetString());
    }

    [Theory]
    [InlineData("https://api.example.com/v1", "https://api.example.com/v1/messages")]
    [InlineData("https://api.example.com/v1/", "https://api.example.com/v1/messages")]
    [InlineData("https://api.example.com/v1/messages", "https://api.example.com/v1/messages")]
    public void BuildsMessagesUrl(string baseUrl, string expected)
    {
        Assert.Equal(expected, AnthropicRequestSerializer.BuildMessagesUrl(baseUrl));
    }
}
