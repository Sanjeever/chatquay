using System.Net;
using System.Net.Http.Headers;
using System.Runtime.CompilerServices;
using System.Text;
using System.Text.Json;
using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Providers.Sse;
using Microsoft.Extensions.Logging;

namespace ChatQuay.Infrastructure.Providers.OpenAiCompatible;

/// <summary>
/// Adapter for OpenAI-compatible Chat Completions endpoints with streaming.
/// </summary>
public sealed class OpenAiCompatibleProvider(
    string providerId,
    string baseUrl,
    string? apiKey,
    HttpClient httpClient,
    ILogger<OpenAiCompatibleProvider> logger,
    TimeSpan? headerTimeout = null) : ILlmProvider
{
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
            OpenAiRequestSerializer.BuildChatCompletionsUrl(baseUrl))
        {
            Content = new StringContent(OpenAiRequestSerializer.Serialize(request), Encoding.UTF8, "application/json"),
        };

        httpRequest.Headers.Accept.Add(EventStreamAccept);
        if (!string.IsNullOrEmpty(apiKey))
        {
            httpRequest.Headers.Authorization = new AuthenticationHeaderValue("Bearer", apiKey);
        }

        HttpResponseMessage? response = null;
        ChatStreamEvent.Failed? requestFailure = null;

        // Bound the wait for response headers without limiting the lifetime of
        // the streamed body. The user can still cancel at any time.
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
                        foreach (var toolCallEvent in BuildToolCallEvents(toolCalls))
                        {
                            yield return toolCallEvent;
                        }

                        yield return new ChatStreamEvent.Completed(finishReason);
                        yield break;
                    }

                    var (chunk, parseError) = ParseChunk(sse.Data);
                    if (parseError is not null)
                    {
                        logger.LogWarning(
                            "Provider {ProviderId} returned an invalid stream chunk: {Detail}",
                            ProviderId,
                            parseError);
                        yield return new ChatStreamEvent.Failed(new ChatError(ChatErrorKind.InvalidResponse, null, parseError));
                        yield break;
                    }

                    if (chunk is null)
                    {
                        continue;
                    }

                    if (!string.IsNullOrWhiteSpace(chunk.Error?.Message))
                    {
                        yield return new ChatStreamEvent.Failed(
                            new ChatError(ChatErrorKind.InvalidRequest, null, chunk.Error.Message));
                        yield break;
                    }

                    if (chunk.Usage is { } usage)
                    {
                        var tokenUsage = TokenUsage.Create(usage.PromptTokens, usage.CompletionTokens, usage.TotalTokens);
                        if (tokenUsage is not null)
                        {
                            yield return new ChatStreamEvent.UsageUpdated(tokenUsage);
                        }
                    }

                    if (chunk.Choices is not { Count: > 0 })
                    {
                        continue;
                    }

                    foreach (var choice in chunk.Choices)
                    {
                        var reasoning = choice.Delta?.ReasoningContent ?? choice.Delta?.Reasoning;
                        if (!string.IsNullOrEmpty(reasoning))
                        {
                            yield return new ChatStreamEvent.ReasoningDelta(reasoning);
                        }

                        if (!string.IsNullOrEmpty(choice.Delta?.Content))
                        {
                            yield return new ChatStreamEvent.TextDelta(choice.Delta.Content);
                        }

                        if (choice.Delta?.ToolCalls is { Count: > 0 } toolCallDeltas)
                        {
                            foreach (var toolCallDelta in toolCallDeltas)
                            {
                                if (!toolCalls.TryGetValue(toolCallDelta.Index, out var builder))
                                {
                                    builder = new ToolCallBuilder(toolCallDelta.Index);
                                    toolCalls[toolCallDelta.Index] = builder;
                                }

                                builder.Append(toolCallDelta);
                            }
                        }

                        if (!string.IsNullOrWhiteSpace(choice.FinishReason))
                        {
                            finishReason = choice.FinishReason;
                        }
                    }
                }
            }
            finally
            {
                await enumerator.DisposeAsync().ConfigureAwait(false);
            }

            foreach (var toolCallEvent in BuildToolCallEvents(toolCalls))
            {
                yield return toolCallEvent;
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
                new ToolCall(builder.Id ?? $"call_{builder.Index}", builder.Name, builder.Arguments.ToString()));
        }
    }

    private sealed class ToolCallBuilder(int index)
    {
        private readonly StringBuilder _arguments = new();

        public int Index { get; } = index;

        public string? Id { get; private set; }

        public string? Name { get; private set; }

        public StringBuilder Arguments => _arguments;

        public void Append(OpenAiToolCallDelta delta)
        {
            if (!string.IsNullOrEmpty(delta.Id))
            {
                Id = delta.Id;
            }

            if (!string.IsNullOrEmpty(delta.Function?.Name))
            {
                Name = delta.Function.Name;
            }

            if (!string.IsNullOrEmpty(delta.Function?.Arguments))
            {
                _arguments.Append(delta.Function.Arguments);
            }
        }
    }

    private static (OpenAiChunk? Chunk, string? Error) ParseChunk(string data)
    {
        try
        {
            var chunk = JsonSerializer.Deserialize<OpenAiChunk>(data, JsonOptions);
            return chunk is null
                ? (null, "The provider returned an empty JSON chunk.")
                : (chunk, null);
        }
        catch (JsonException ex)
        {
            return (null, ex.Message);
        }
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
                document.RootElement.TryGetProperty("error", out var error))
            {
                if (error.ValueKind == JsonValueKind.Object &&
                    error.TryGetProperty("message", out var message) &&
                    message.ValueKind == JsonValueKind.String)
                {
                    return Truncate(message.GetString());
                }

                if (error.ValueKind == JsonValueKind.String)
                {
                    return Truncate(error.GetString());
                }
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
