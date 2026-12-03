using System.Text.Json.Serialization;

namespace ChatQuay.Infrastructure.Providers.Anthropic;

internal sealed record AnthropicRequestPayload(
    [property: JsonPropertyName("model")] string Model,
    [property: JsonPropertyName("max_tokens")] int MaxTokens,
    [property: JsonPropertyName("messages")] IReadOnlyList<AnthropicRequestMessage> Messages,
    [property: JsonPropertyName("stream")] bool Stream,
    [property: JsonPropertyName("system")] string? System,
    [property: JsonPropertyName("temperature")] double? Temperature,
    [property: JsonPropertyName("top_p")] double? TopP,
    [property: JsonPropertyName("tools")] IReadOnlyList<AnthropicToolDefinition>? Tools);

internal sealed record AnthropicToolDefinition(
    [property: JsonPropertyName("name")] string Name,
    [property: JsonPropertyName("description")] string Description,
    [property: JsonPropertyName("input_schema")] System.Text.Json.JsonElement InputSchema);

internal sealed record AnthropicRequestMessage(
    [property: JsonPropertyName("role")] string Role,
    [property: JsonPropertyName("content")] object Content);

internal sealed record AnthropicTextBlock(
    [property: JsonPropertyName("type")] string Type,
    [property: JsonPropertyName("text")] string Text);

internal sealed record AnthropicImageBlock(
    [property: JsonPropertyName("type")] string Type,
    [property: JsonPropertyName("source")] AnthropicImageSource Source);

internal sealed record AnthropicImageSource(
    [property: JsonPropertyName("type")] string Type,
    [property: JsonPropertyName("media_type")] string MediaType,
    [property: JsonPropertyName("data")] string Data);

internal sealed record AnthropicToolUseBlock(
    [property: JsonPropertyName("type")] string Type,
    [property: JsonPropertyName("id")] string Id,
    [property: JsonPropertyName("name")] string Name,
    [property: JsonPropertyName("input")] System.Text.Json.JsonElement Input);

internal sealed record AnthropicToolResultBlock(
    [property: JsonPropertyName("type")] string Type,
    [property: JsonPropertyName("tool_use_id")] string ToolUseId,
    [property: JsonPropertyName("content")] string Content);

internal sealed class AnthropicStreamEvent
{
    [JsonPropertyName("type")]
    public string? Type { get; init; }

    [JsonPropertyName("index")]
    public int? Index { get; init; }

    [JsonPropertyName("message")]
    public AnthropicMessagePayload? Message { get; init; }

    [JsonPropertyName("delta")]
    public AnthropicDelta? Delta { get; init; }

    [JsonPropertyName("content_block")]
    public AnthropicContentBlock? ContentBlock { get; init; }

    [JsonPropertyName("usage")]
    public AnthropicUsage? Usage { get; init; }

    [JsonPropertyName("error")]
    public AnthropicError? Error { get; init; }
}

internal sealed class AnthropicMessagePayload
{
    [JsonPropertyName("usage")]
    public AnthropicUsage? Usage { get; init; }
}

internal sealed class AnthropicDelta
{
    [JsonPropertyName("type")]
    public string? Type { get; init; }

    [JsonPropertyName("text")]
    public string? Text { get; init; }

    [JsonPropertyName("thinking")]
    public string? Thinking { get; init; }

    [JsonPropertyName("stop_reason")]
    public string? StopReason { get; init; }

    [JsonPropertyName("partial_json")]
    public string? PartialJson { get; init; }
}

internal sealed class AnthropicContentBlock
{
    [JsonPropertyName("type")]
    public string? Type { get; init; }

    [JsonPropertyName("id")]
    public string? Id { get; init; }

    [JsonPropertyName("name")]
    public string? Name { get; init; }
}

internal sealed class AnthropicUsage
{
    [JsonPropertyName("input_tokens")]
    public int? InputTokens { get; init; }

    [JsonPropertyName("output_tokens")]
    public int? OutputTokens { get; init; }
}

internal sealed class AnthropicError
{
    [JsonPropertyName("type")]
    public string? Type { get; init; }

    [JsonPropertyName("message")]
    public string? Message { get; init; }
}
