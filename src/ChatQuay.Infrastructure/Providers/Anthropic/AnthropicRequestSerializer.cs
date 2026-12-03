using System.Text.Json;
using System.Text.Json.Serialization;
using ChatQuay.Core.Models;

namespace ChatQuay.Infrastructure.Providers.Anthropic;

/// <summary>
/// Serializes the internal request model to the Anthropic Messages wire format.
/// </summary>
public static class AnthropicRequestSerializer
{
    private const int DefaultMaxTokens = 4096;

    private static readonly JsonSerializerOptions Options = new()
    {
        DefaultIgnoreCondition = JsonIgnoreCondition.WhenWritingNull,
    };

    public static string Serialize(ChatRequest request)
    {
        ArgumentNullException.ThrowIfNull(request);

        var system = string.Join(
            "\n\n",
            request.Messages
                .Where(message => message.Role == MessageRole.System)
                .Select(message => message.PlainText.Trim())
                .Where(text => text.Length > 0));

        var messages = new List<AnthropicRequestMessage>();
        foreach (var message in request.Messages)
        {
            if (message.Role is not (MessageRole.User or MessageRole.Assistant or MessageRole.Tool))
            {
                continue;
            }

            var content = BuildContent(message);
            if (content is string text && text.Length == 0)
            {
                continue;
            }

            var role = message.Role == MessageRole.Assistant ? "assistant" : "user";
            if (messages.Count > 0 &&
                messages[^1].Role == role &&
                messages[^1].Content is string previous &&
                content is string current)
            {
                messages[^1] = messages[^1] with { Content = string.Concat(previous, "\n\n", current) };
                continue;
            }

            messages.Add(new AnthropicRequestMessage(role, content));
        }

        var payload = new AnthropicRequestPayload(
            request.Model,
            request.MaxOutputTokens is > 0 ? request.MaxOutputTokens.Value : DefaultMaxTokens,
            messages,
            Stream: true,
            System: system.Length > 0 ? system : null,
            Temperature: request.Temperature,
            TopP: request.TopP,
            Tools: BuildTools(request.Tools));

        return JsonSerializer.Serialize(payload, Options);
    }

    private static object BuildContent(ChatMessage message)
    {
        var toolResult = message.Content.OfType<ToolResultContentPart>().FirstOrDefault();
        if (toolResult is not null)
        {
            return new List<object>
            {
                new AnthropicToolResultBlock("tool_result", toolResult.CallId, toolResult.Content),
            };
        }

        var toolCalls = message.Content.OfType<ToolCallContentPart>().ToList();
        var images = message.Content.OfType<ImageContentPart>().ToList();
        if (toolCalls.Count == 0 && images.Count == 0)
        {
            return message.PlainText;
        }

        var blocks = new List<object>();
        var text = message.PlainText;
        if (text.Length > 0)
        {
            blocks.Add(new AnthropicTextBlock("text", text));
        }

        foreach (var image in images)
        {
            if (TryParseDataUri(image.DataUri, out var mediaType, out var data))
            {
                blocks.Add(new AnthropicImageBlock(
                    "image",
                    new AnthropicImageSource("base64", mediaType, data)));
            }
        }

        foreach (var toolCall in toolCalls)
        {
            blocks.Add(new AnthropicToolUseBlock(
                "tool_use",
                toolCall.CallId,
                toolCall.Name,
                ParseArguments(toolCall.ArgumentsJson)));
        }

        return blocks;
    }

    private static IReadOnlyList<AnthropicToolDefinition>? BuildTools(IReadOnlyList<ToolDefinition>? tools)
    {
        if (tools is not { Count: > 0 })
        {
            return null;
        }

        return tools
            .Select(tool => new AnthropicToolDefinition(
                tool.Name,
                tool.Description,
                ParseArguments(tool.ParametersJson)))
            .ToList();
    }

    private static System.Text.Json.JsonElement ParseArguments(string json)
    {
        try
        {
            using var document = JsonDocument.Parse(string.IsNullOrWhiteSpace(json) ? "{}" : json);
            return document.RootElement.Clone();
        }
        catch (JsonException)
        {
            using var fallback = JsonDocument.Parse("{}");
            return fallback.RootElement.Clone();
        }
    }

    private static bool TryParseDataUri(string dataUri, out string mediaType, out string data)
    {
        mediaType = string.Empty;
        data = string.Empty;

        if (!dataUri.StartsWith("data:", StringComparison.OrdinalIgnoreCase))
        {
            return false;
        }

        var comma = dataUri.IndexOf(',');
        if (comma < 0)
        {
            return false;
        }

        var header = dataUri[5..comma];
        if (!header.EndsWith(";base64", StringComparison.OrdinalIgnoreCase))
        {
            return false;
        }

        mediaType = header[..^";base64".Length];
        data = dataUri[(comma + 1)..];
        return mediaType.Length > 0 && data.Length > 0;
    }

    public static string BuildMessagesUrl(string baseUrl)
    {
        var trimmed = baseUrl.TrimEnd('/');
        return trimmed.EndsWith("/messages", StringComparison.OrdinalIgnoreCase)
            ? trimmed
            : string.Concat(trimmed, "/messages");
    }
}
