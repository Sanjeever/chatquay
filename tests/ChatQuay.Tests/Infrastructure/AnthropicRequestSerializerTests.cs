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
    public void SerializesToolsAndToolBlocks()
    {
        var request = new ChatRequest("m",
        [
            ChatMessage.Text(MessageRole.User, "time?"),
            new ChatMessage(MessageRole.Assistant,
            [
                new TextContentPart("checking"),
                new ToolCallContentPart("call_1", "get_current_time", "{}"),
            ]),
            new ChatMessage(MessageRole.Tool,
            [
                new ToolResultContentPart("call_1", "get_current_time", "{\"utc\":\"2026-01-01T00:00:00Z\"}"),
            ]),
        ])
        {
            Tools =
            [
                new ToolDefinition(
                    "get_current_time",
                    "Get the current time.",
                    "{\"type\":\"object\",\"properties\":{}}"),
            ],
        };

        var json = AnthropicRequestSerializer.Serialize(request);
        using var document = JsonDocument.Parse(json);
        var root = document.RootElement;

        var tools = root.GetProperty("tools");
        Assert.Equal("get_current_time", tools[0].GetProperty("name").GetString());
        Assert.Equal("object", tools[0].GetProperty("input_schema").GetProperty("type").GetString());

        var messages = root.GetProperty("messages");
        var assistantContent = messages[1].GetProperty("content");
        Assert.Equal("tool_use", assistantContent[1].GetProperty("type").GetString());
        Assert.Equal("call_1", assistantContent[1].GetProperty("id").GetString());
        Assert.Equal("get_current_time", assistantContent[1].GetProperty("name").GetString());

        var toolContent = messages[2].GetProperty("content");
        Assert.Equal("tool_result", toolContent[0].GetProperty("type").GetString());
        Assert.Equal("call_1", toolContent[0].GetProperty("tool_use_id").GetString());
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
