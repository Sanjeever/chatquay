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
            if (message.Role is not (MessageRole.User or MessageRole.Assistant))
            {
                continue;
            }

            var text = message.PlainText;
            if (string.IsNullOrWhiteSpace(text))
            {
                continue;
            }

            var role = message.Role == MessageRole.User ? "user" : "assistant";
            if (messages.Count > 0 && messages[^1].Role == role)
            {
                messages[^1] = messages[^1] with { Content = string.Concat(messages[^1].Content, "\n\n", text) };
                continue;
            }

            messages.Add(new AnthropicRequestMessage(role, text));
        }

        var payload = new AnthropicRequestPayload(
            request.Model,
            request.MaxOutputTokens is > 0 ? request.MaxOutputTokens.Value : DefaultMaxTokens,
            messages,
            Stream: true,
            System: system.Length > 0 ? system : null,
            Temperature: request.Temperature,
            TopP: request.TopP);

        return JsonSerializer.Serialize(payload, Options);
    }

    public static string BuildMessagesUrl(string baseUrl)
    {
        var trimmed = baseUrl.TrimEnd('/');
        return trimmed.EndsWith("/messages", StringComparison.OrdinalIgnoreCase)
            ? trimmed
            : string.Concat(trimmed, "/messages");
    }
}
