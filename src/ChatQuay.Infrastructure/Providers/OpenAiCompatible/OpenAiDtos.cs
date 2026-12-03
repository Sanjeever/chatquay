using System.Text.Json.Serialization;

namespace ChatQuay.Infrastructure.Providers.OpenAiCompatible;

internal sealed record OpenAiRequestPayload(
    [property: JsonPropertyName("model")] string Model,
    [property: JsonPropertyName("messages")] IReadOnlyList<OpenAiRequestMessage> Messages,
    [property: JsonPropertyName("stream")] bool Stream,
    [property: JsonPropertyName("stream_options")] OpenAiStreamOptions? StreamOptions,
    [property: JsonPropertyName("temperature")] double? Temperature,
    [property: JsonPropertyName("top_p")] double? TopP,
    [property: JsonPropertyName("max_tokens")] int? MaxTokens);

internal sealed record OpenAiRequestMessage(
    [property: JsonPropertyName("role")] string Role,
    [property: JsonPropertyName("content")] object Content);

internal sealed record OpenAiTextContentPart(
    [property: JsonPropertyName("type")] string Type,
    [property: JsonPropertyName("text")] string Text);

internal sealed record OpenAiImageContentPart(
    [property: JsonPropertyName("type")] string Type,
    [property: JsonPropertyName("image_url")] OpenAiImageUrl ImageUrl);

internal sealed record OpenAiImageUrl(
    [property: JsonPropertyName("url")] string Url);

internal sealed record OpenAiStreamOptions(
    [property: JsonPropertyName("include_usage")] bool IncludeUsage);

internal sealed class OpenAiChunk
{
    [JsonPropertyName("choices")]
    public List<OpenAiChoice>? Choices { get; init; }

    [JsonPropertyName("usage")]
    public OpenAiUsage? Usage { get; init; }

    [JsonPropertyName("error")]
    public OpenAiError? Error { get; init; }
}

internal sealed class OpenAiChoice
{
    [JsonPropertyName("delta")]
    public OpenAiDelta? Delta { get; init; }

    [JsonPropertyName("finish_reason")]
    public string? FinishReason { get; init; }
}

internal sealed class OpenAiDelta
{
    [JsonPropertyName("content")]
    public string? Content { get; init; }

    [JsonPropertyName("reasoning_content")]
    public string? ReasoningContent { get; init; }

    [JsonPropertyName("reasoning")]
    public string? Reasoning { get; init; }
}

internal sealed class OpenAiUsage
{
    [JsonPropertyName("prompt_tokens")]
    public int? PromptTokens { get; init; }

    [JsonPropertyName("completion_tokens")]
    public int? CompletionTokens { get; init; }

    [JsonPropertyName("total_tokens")]
    public int? TotalTokens { get; init; }
}

internal sealed class OpenAiError
{
    [JsonPropertyName("message")]
    public string? Message { get; init; }

    [JsonPropertyName("type")]
    public string? Type { get; init; }
}
