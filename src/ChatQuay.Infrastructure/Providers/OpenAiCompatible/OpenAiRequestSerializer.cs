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
                .Select(message => new OpenAiRequestMessage(MapRole(message.Role), message.PlainText))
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

    private static string MapRole(MessageRole role) => role switch
    {
        MessageRole.System => "system",
        MessageRole.User => "user",
        MessageRole.Assistant => "assistant",
        MessageRole.Tool => "tool",
        _ => "user",
    };
}
