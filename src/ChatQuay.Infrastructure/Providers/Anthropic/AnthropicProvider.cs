using System.Net;
using System.Net.Http.Headers;
using System.Runtime.CompilerServices;
using System.Text;
using System.Text.Json;
using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Providers.Sse;
using Microsoft.Extensions.Logging;

namespace ChatQuay.Infrastructure.Providers.Anthropic;

/// <summary>
/// Adapter for the Anthropic Messages API with streaming.
/// </summary>
public sealed class AnthropicProvider(
    string providerId,
    string baseUrl,
    string? apiKey,
    HttpClient httpClient,
    ILogger<AnthropicProvider> logger,
    TimeSpan? headerTimeout = null) : ILlmProvider
{
    private const string ApiVersion = "2023-06-01";

    private static readonly JsonSerializerOptions JsonOptions = new() { PropertyNameCaseInsensitive = true };
    private static readonly MediaTypeWithQualityHeaderValue EventStreamAccept = new("text/event-stream");

    private readonly TimeSpan _headerTimeout = headerTimeout ?? TimeSpan.FromSeconds(100);

    public string ProviderId { get; } = providerId;

    public async IAsyncEnumerable<ChatStreamEvent> StreamChatAsync(
        ChatRequest request,
        [EnumeratorCancellation] CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(request);

        using var httpRequest = new HttpRequestMessage(
            HttpMethod.Post,
            AnthropicRequestSerializer.BuildMessagesUrl(baseUrl))
        {
            Content = new StringContent(AnthropicRequestSerializer.Serialize(request), Encoding.UTF8, "application/json"),
        };

        httpRequest.Headers.Accept.Add(EventStreamAccept);
        httpRequest.Headers.TryAddWithoutValidation("anthropic-version", ApiVersion);
        if (!string.IsNullOrEmpty(apiKey))
        {
            httpRequest.Headers.TryAddWithoutValidation("x-api-key", apiKey);
        }

        HttpResponseMessage? response = null;
        ChatStreamEvent.Failed? requestFailure = null;

        using var headerTimeout = CancellationTokenSource.CreateLinkedTokenSource(cancellationToken);
        headerTimeout.CancelAfter(_headerTimeout);

        try
        {
            response = await httpClient
                .SendAsync(httpRequest, HttpCompletionOption.ResponseHeadersRead, headerTimeout.Token)
                .ConfigureAwait(false);
        }
        catch (OperationCanceledException) when (cancellationToken.IsCancellationRequested)
        {
            throw;
        }
        catch (HttpRequestException ex)
        {
            requestFailure = new ChatStreamEvent.Failed(ChatError.Network(ex.Message));
        }
        catch (OperationCanceledException)
        {
            requestFailure = new ChatStreamEvent.Failed(ChatError.Network("The request timed out."));
        }

        if (requestFailure is not null)
        {
            yield return requestFailure;
            yield break;
        }

        using (response)
        {
            if (!response!.IsSuccessStatusCode)
            {
                var body = await ReadErrorBodyAsync(response, cancellationToken).ConfigureAwait(false);
                var error = MapStatus(response.StatusCode, body);
                logger.LogWarning(
                    "Provider {ProviderId} returned HTTP {StatusCode}: {Detail}",
                    ProviderId,
                    (int)response.StatusCode,
                    error.Detail);
                yield return new ChatStreamEvent.Failed(error);
                yield break;
            }

            Stream? contentStream = null;
            ChatStreamEvent.Failed? readFailure = null;

            try
            {
                contentStream = await response.Content.ReadAsStreamAsync(cancellationToken).ConfigureAwait(false);
            }
            catch (OperationCanceledException) when (cancellationToken.IsCancellationRequested)
            {
                throw;
            }
            catch (Exception ex) when (ex is HttpRequestException or IOException)
            {
                readFailure = new ChatStreamEvent.Failed(ChatError.Network(ex.Message));
            }

            if (readFailure is not null)
            {
                yield return readFailure;
                yield break;
            }

            using var reader = new StreamReader(
                contentStream!,
                Encoding.UTF8,
                detectEncodingFromByteOrderMarks: false,
                bufferSize: 4096,
                leaveOpen: false);

            var enumerator = SseParser.ParseAsync(reader, cancellationToken).GetAsyncEnumerator(cancellationToken);
            string? finishReason = null;
            int? inputTokens = null;
            int? outputTokens = null;
            var usageEmitted = false;
            var toolCalls = new SortedDictionary<int, ToolCallBuilder>();

            try
            {
                while (true)
                {
                    var hasNext = false;
                    ChatStreamEvent.Failed? streamFailure = null;

                    try
                    {
                        hasNext = await enumerator.MoveNextAsync().ConfigureAwait(false);
                    }
                    catch (OperationCanceledException) when (cancellationToken.IsCancellationRequested)
                    {
                        throw;
                    }
                    catch (OperationCanceledException)
                    {
                        streamFailure = new ChatStreamEvent.Failed(ChatError.Network("The response timed out."));
                    }
                    catch (Exception ex) when (ex is IOException or HttpRequestException)
                    {
                        streamFailure = new ChatStreamEvent.Failed(ChatError.Network(ex.Message));
                    }

                    if (streamFailure is not null)
                    {
                        yield return streamFailure;
                        yield break;
                    }

                    if (!hasNext)
                    {
                        break;
                    }

                    var sse = enumerator.Current;
                    if (string.Equals(sse.Data.Trim(), "[DONE]", StringComparison.Ordinal))
                    {
                        break;
                    }

                    var (streamEvent, parseError) = ParseEvent(sse.Data);
                    if (parseError is not null)
                    {
                        logger.LogWarning(
                            "Provider {ProviderId} returned an invalid stream chunk: {Detail}",
                            ProviderId,
                            parseError);
                        yield return new ChatStreamEvent.Failed(
                            new ChatError(ChatErrorKind.InvalidResponse, null, parseError));
                        yield break;
                    }

                    if (streamEvent is null)
                    {
                        continue;
                    }

                    switch (streamEvent.Type)
                    {
                        case "message_start":
                            if (streamEvent.Message?.Usage is { InputTokens: > 0 } startUsage)
                            {
                                inputTokens = startUsage.InputTokens;
                            }

                            outputTokens = streamEvent.Message?.Usage?.OutputTokens ?? outputTokens;
                            break;

                        case "content_block_start":
                            if (streamEvent.ContentBlock?.Type == "tool_use" && streamEvent.Index is { } toolIndex)
                            {
                                toolCalls[toolIndex] = new ToolCallBuilder(
                                    toolIndex,
                                    streamEvent.ContentBlock.Id,
                                    streamEvent.ContentBlock.Name);
                            }

                            break;

                        case "content_block_delta":
                            if (streamEvent.Delta?.Type == "thinking_delta" &&
                                !string.IsNullOrEmpty(streamEvent.Delta.Thinking))
                            {
                                yield return new ChatStreamEvent.ReasoningDelta(streamEvent.Delta.Thinking);
                            }
                            else if (streamEvent.Delta?.Type == "text_delta" &&
                                     !string.IsNullOrEmpty(streamEvent.Delta.Text))
                            {
                                yield return new ChatStreamEvent.TextDelta(streamEvent.Delta.Text);
                            }
                            else if (streamEvent.Delta?.Type == "input_json_delta" &&
                                     streamEvent.Index is { } deltaIndex &&
                                     toolCalls.TryGetValue(deltaIndex, out var toolCallBuilder) &&
                                     !string.IsNullOrEmpty(streamEvent.Delta.PartialJson))
                            {
                                toolCallBuilder.Arguments.Append(streamEvent.Delta.PartialJson);
                            }

                            break;

                        case "content_block_stop":
                            if (streamEvent.Index is { } completedIndex &&
                                toolCalls.Remove(completedIndex, out var completedToolCall) &&
                                !string.IsNullOrWhiteSpace(completedToolCall.Name))
                            {
                                yield return new ChatStreamEvent.ToolCallStarted(
                                    new ToolCall(
                                        completedToolCall.Id ?? $"call_{completedIndex}",
                                        completedToolCall.Name,
                                        completedToolCall.Arguments.ToString()));
                            }

                            break;

                        case "message_delta":
                            if (!string.IsNullOrWhiteSpace(streamEvent.Delta?.StopReason))
                            {
                                finishReason = streamEvent.Delta.StopReason;
                            }

                            if (streamEvent.Usage is { } usage)
                            {
                                if (usage.InputTokens is > 0)
                                {
                                    inputTokens = usage.InputTokens;
                                }

                                outputTokens = usage.OutputTokens ?? outputTokens;
                            }

                            if (!usageEmitted && TryCreateUsage(inputTokens, outputTokens, out var tokenUsage))
                            {
                                usageEmitted = true;
                                yield return new ChatStreamEvent.UsageUpdated(tokenUsage);
                            }

                            break;

                        case "message_stop":
                            foreach (var pendingToolCall in BuildToolCallEvents(toolCalls))
                            {
                                yield return pendingToolCall;
                            }

                            if (!usageEmitted && TryCreateUsage(inputTokens, outputTokens, out var finalUsage))
                            {
                                yield return new ChatStreamEvent.UsageUpdated(finalUsage);
                            }

                            yield return new ChatStreamEvent.Completed(finishReason);
                            yield break;

                        case "error":
                            yield return new ChatStreamEvent.Failed(MapStreamError(streamEvent.Error));
                            yield break;

                        case "ping":
                        default:
                            break;
                    }
                }
            }
            finally
            {
                await enumerator.DisposeAsync().ConfigureAwait(false);
            }

            if (!usageEmitted && TryCreateUsage(inputTokens, outputTokens, out var usageAtEnd))
            {
                yield return new ChatStreamEvent.UsageUpdated(usageAtEnd);
            }

            yield return new ChatStreamEvent.Completed(finishReason);
        }
    }

    private static IEnumerable<ChatStreamEvent> BuildToolCallEvents(
        SortedDictionary<int, ToolCallBuilder> builders)
    {
        foreach (var builder in builders.Values)
        {
            if (string.IsNullOrWhiteSpace(builder.Name))
            {
                continue;
            }

            yield return new ChatStreamEvent.ToolCallStarted(
                new ToolCall(
                    builder.Id ?? $"call_{builder.Index}",
                    builder.Name,
                    builder.Arguments.ToString()));
        }
    }

    private sealed class ToolCallBuilder(int index, string? id, string? name)
    {
        public int Index { get; } = index;

        public string? Id { get; } = id;

        public string? Name { get; } = name;

        public StringBuilder Arguments { get; } = new();
    }

    private static bool TryCreateUsage(int? inputTokens, int? outputTokens, out TokenUsage usage)
    {
        int? total = inputTokens is null && outputTokens is null
            ? null
            : (inputTokens ?? 0) + (outputTokens ?? 0);

        var created = TokenUsage.Create(inputTokens, outputTokens, total);
        usage = created ?? new TokenUsage(null, null, null);
        return created is not null;
    }

    private static (AnthropicStreamEvent? Event, string? Error) ParseEvent(string data)
    {
        try
        {
            return (JsonSerializer.Deserialize<AnthropicStreamEvent>(data, JsonOptions), null);
        }
        catch (JsonException ex)
        {
            return (null, ex.Message);
        }
    }

    private static ChatError MapStreamError(AnthropicError? error)
    {
        var kind = error?.Type switch
        {
            "authentication_error" => ChatErrorKind.Authentication,
            "permission_error" => ChatErrorKind.Authentication,
            "rate_limit_error" => ChatErrorKind.RateLimit,
            "invalid_request_error" => ChatErrorKind.InvalidRequest,
            "not_found_error" => ChatErrorKind.InvalidRequest,
            "overloaded_error" or "api_error" => ChatErrorKind.Server,
            _ => ChatErrorKind.InvalidResponse,
        };

        return new ChatError(kind, null, error?.Message);
    }

    private static ChatError MapStatus(HttpStatusCode statusCode, string body)
    {
        var code = (int)statusCode;
        var kind = code switch
        {
            401 or 403 => ChatErrorKind.Authentication,
            429 => ChatErrorKind.RateLimit,
            >= 500 => ChatErrorKind.Server,
            >= 400 => ChatErrorKind.InvalidRequest,
            _ => ChatErrorKind.InvalidResponse,
        };

        return new ChatError(kind, code, ExtractErrorMessage(body));
    }

    private static string? ExtractErrorMessage(string body)
    {
        if (string.IsNullOrWhiteSpace(body))
        {
            return null;
        }

        try
        {
            using var document = JsonDocument.Parse(body);
            if (document.RootElement.ValueKind == JsonValueKind.Object &&
                document.RootElement.TryGetProperty("error", out var error) &&
                error.ValueKind == JsonValueKind.Object &&
                error.TryGetProperty("message", out var message) &&
                message.ValueKind == JsonValueKind.String)
            {
                return Truncate(message.GetString());
            }
        }
        catch (JsonException)
        {
            // Non-JSON error bodies are truncated below.
        }

        return Truncate(body);
    }

    private static string? Truncate(string? value)
    {
        if (string.IsNullOrWhiteSpace(value))
        {
            return null;
        }

        const int maxLength = 500;
        var trimmed = value.Trim();
        return trimmed.Length <= maxLength ? trimmed : trimmed[..maxLength];
    }

    private static async Task<string> ReadErrorBodyAsync(HttpResponseMessage response, CancellationToken cancellationToken)
    {
        try
        {
            await using var stream = await response.Content.ReadAsStreamAsync(cancellationToken).ConfigureAwait(false);
            using var reader = new StreamReader(stream, Encoding.UTF8);
            var buffer = new char[4000];
            var read = await reader.ReadAsync(buffer.AsMemory(), cancellationToken).ConfigureAwait(false);
            return new string(buffer, 0, read);
        }
        catch (Exception ex) when (ex is IOException or HttpRequestException or OperationCanceledException)
        {
            return string.Empty;
        }
    }
}
