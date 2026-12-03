using System.Text.Json;
using ChatQuay.Core.Models;

namespace ChatQuay.Infrastructure.Providers.OpenAiCompatible;

/// <summary>
/// Serializes the internal request model to the OpenAI Chat Completions wire format.
/// </summary>
public static class OpenAiRequestSerializer
{
    private static readonly JsonSerializerOptions Options = new()
    {
        DefaultIgnoreCondition = System.Text.Json.Serialization.JsonIgnoreCondition.WhenWritingNull,
    };

    public static string Serialize(ChatRequest request)
    {
        ArgumentNullException.ThrowIfNull(request);

        var payload = new OpenAiRequestPayload(
            request.Model,
            request.Messages
                .Select(BuildMessage)
                .ToList(),
            Stream: true,
            StreamOptions: new OpenAiStreamOptions(IncludeUsage: true),
            Temperature: request.Temperature,
            TopP: request.TopP,
            MaxTokens: request.MaxOutputTokens,
            Tools: BuildTools(request.Tools),
            ToolChoice: request.Tools is { Count: > 0 } ? "auto" : null);

        return JsonSerializer.Serialize(payload, Options);
    }

    public static string BuildChatCompletionsUrl(string baseUrl) =>
        string.Concat(baseUrl.TrimEnd('/'), "/chat/completions");

    private static OpenAiRequestMessage BuildMessage(ChatMessage message)
    {
        var toolResult = message.Content.OfType<ToolResultContentPart>().FirstOrDefault();
        if (message.Role == MessageRole.Tool && toolResult is not null)
        {
            return new OpenAiRequestMessage("tool", toolResult.Content, null, toolResult.CallId);
        }

        var toolCalls = message.Content
            .OfType<ToolCallContentPart>()
            .Select(call => new OpenAiToolCall(
                call.CallId,
                "function",
                new OpenAiFunctionCall(call.Name, call.ArgumentsJson)))
            .ToList();

        var content = BuildContent(message);
        if (toolCalls.Count > 0 && content is string text && text.Length == 0)
        {
            content = null;
        }

        return new OpenAiRequestMessage(
            MapRole(message.Role),
            content,
            toolCalls.Count > 0 ? toolCalls : null,
            null);
    }

    private static IReadOnlyList<OpenAiToolDefinition>? BuildTools(IReadOnlyList<ToolDefinition>? tools)
    {
        if (tools is not { Count: > 0 })
        {
            return null;
        }

        return tools
            .Select(tool => new OpenAiToolDefinition(
                "function",
                new OpenAiFunctionDefinition(tool.Name, tool.Description, ParseSchema(tool.ParametersJson))))
            .ToList();
    }

    private static System.Text.Json.JsonElement ParseSchema(string json)
    {
        try
        {
            using var document = JsonDocument.Parse(json);
            return document.RootElement.Clone();
        }
        catch (JsonException)
        {
            using var fallback = JsonDocument.Parse("{\"type\":\"object\",\"properties\":{}}");
            return fallback.RootElement.Clone();
        }
    }

    private static object? BuildContent(ChatMessage message)
    {
        var images = message.Content.OfType<ImageContentPart>().ToList();
        if (images.Count == 0)
        {
            return message.PlainText;
        }

        var parts = new List<object>();
        var text = message.PlainText;
        if (text.Length > 0)
        {
            parts.Add(new OpenAiTextContentPart("text", text));
        }

        foreach (var image in images)
        {
            parts.Add(new OpenAiImageContentPart("image_url", new OpenAiImageUrl(image.DataUri)));
        }

        return parts;
    }

    private static string MapRole(MessageRole role) => role switch
    {
        MessageRole.System => "system",
        MessageRole.User => "user",
        MessageRole.Assistant => "assistant",
        MessageRole.Tool => "tool",
        _ => "user",
    };
}
