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
                .Select(message => new OpenAiRequestMessage(MapRole(message.Role), BuildContent(message)))
                .ToList(),
            Stream: true,
            StreamOptions: new OpenAiStreamOptions(IncludeUsage: true),
            Temperature: request.Temperature,
            TopP: request.TopP,
            MaxTokens: request.MaxOutputTokens);

        return JsonSerializer.Serialize(payload, Options);
    }

    public static string BuildChatCompletionsUrl(string baseUrl) =>
        string.Concat(baseUrl.TrimEnd('/'), "/chat/completions");

    private static object BuildContent(ChatMessage message)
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
