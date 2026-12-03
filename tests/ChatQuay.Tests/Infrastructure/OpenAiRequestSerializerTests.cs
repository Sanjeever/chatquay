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

    [Fact]
    public void SerializesImagesAsContentParts()
    {
        var message = new ChatMessage(MessageRole.User,
        [
            new TextContentPart("look"),
            new ImageContentPart("image/png", "data:image/png;base64,AAAA"),
        ]);

        var json = OpenAiRequestSerializer.Serialize(new ChatRequest("m", [message]));
        using var document = JsonDocument.Parse(json);
        var content = document.RootElement.GetProperty("messages")[0].GetProperty("content");

        Assert.Equal(JsonValueKind.Array, content.ValueKind);
        Assert.Equal(2, content.GetArrayLength());
        Assert.Equal("text", content[0].GetProperty("type").GetString());
        Assert.Equal("look", content[0].GetProperty("text").GetString());
        Assert.Equal("image_url", content[1].GetProperty("type").GetString());
        Assert.Equal(
            "data:image/png;base64,AAAA",
            content[1].GetProperty("image_url").GetProperty("url").GetString());
    }

    [Fact]
    public void SerializesDocumentsAsInlinedText()
    {
        var message = new ChatMessage(MessageRole.User,
        [
            new DocumentContentPart("notes.txt", "text/plain", "hello"),
        ]);

        var json = OpenAiRequestSerializer.Serialize(new ChatRequest("m", [message]));
        using var document = JsonDocument.Parse(json);

        Assert.Equal(
            "[notes.txt]\nhello",
            document.RootElement.GetProperty("messages")[0].GetProperty("content").GetString());
    }

    [Fact]
    public void SerializesToolsAndToolMessages()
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

        var json = OpenAiRequestSerializer.Serialize(request);
        using var document = JsonDocument.Parse(json);
        var root = document.RootElement;

        Assert.Equal("auto", root.GetProperty("tool_choice").GetString());
        var tools = root.GetProperty("tools");
        Assert.Equal("function", tools[0].GetProperty("type").GetString());
        Assert.Equal("get_current_time", tools[0].GetProperty("function").GetProperty("name").GetString());
        Assert.Equal("object", tools[0].GetProperty("function").GetProperty("parameters").GetProperty("type").GetString());

        var messages = root.GetProperty("messages");
        var assistant = messages[1];
        Assert.Equal("assistant", assistant.GetProperty("role").GetString());
        Assert.Equal("call_1", assistant.GetProperty("tool_calls")[0].GetProperty("id").GetString());
        Assert.Equal(
            "get_current_time",
            assistant.GetProperty("tool_calls")[0].GetProperty("function").GetProperty("name").GetString());

        var tool = messages[2];
        Assert.Equal("tool", tool.GetProperty("role").GetString());
        Assert.Equal("call_1", tool.GetProperty("tool_call_id").GetString());
        Assert.Equal("{\"utc\":\"2026-01-01T00:00:00Z\"}", tool.GetProperty("content").GetString());
    }

    [Fact]
    public void SerializesGenerationOptionsAndOmitsUnsetValues()
    {
        var request = new ChatRequest("m", [ChatMessage.Text(MessageRole.User, "Hello")])
        {
            Temperature = 0.4,
            TopP = 0.9,
            MaxOutputTokens = 128,
        };

        var json = OpenAiRequestSerializer.Serialize(request);
        using var document = JsonDocument.Parse(json);
        var root = document.RootElement;

        Assert.Equal(0.4, root.GetProperty("temperature").GetDouble());
        Assert.Equal(0.9, root.GetProperty("top_p").GetDouble());
        Assert.Equal(128, root.GetProperty("max_tokens").GetInt32());

        var unsetJson = OpenAiRequestSerializer.Serialize(
            new ChatRequest("m", [ChatMessage.Text(MessageRole.User, "Hello")]));
        using var unsetDocument = JsonDocument.Parse(unsetJson);

        Assert.False(unsetDocument.RootElement.TryGetProperty("temperature", out _));
        Assert.False(unsetDocument.RootElement.TryGetProperty("top_p", out _));
        Assert.False(unsetDocument.RootElement.TryGetProperty("max_tokens", out _));
    }

    [Theory]
    [InlineData("https://api.example.com/v1", "https://api.example.com/v1/chat/completions")]
    [InlineData("https://api.example.com/v1/", "https://api.example.com/v1/chat/completions")]
    public void BuildsChatCompletionsUrl(string baseUrl, string expected)
    {
        Assert.Equal(expected, OpenAiRequestSerializer.BuildChatCompletionsUrl(baseUrl));
    }
}
