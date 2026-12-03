using System.Net;
using System.Net.Http.Headers;
using System.Text;
using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Providers.OpenAiCompatible;
using Microsoft.Extensions.Logging.Abstractions;

namespace ChatQuay.Tests.Infrastructure;

public sealed class OpenAiCompatibleProviderTests
{
    private const string BaseUrl = "https://api.example.com/v1";

    private static OpenAiCompatibleProvider CreateProvider(
        MockHttpMessageHandler handler,
        string? apiKey = "secret-key",
        TimeSpan? headerTimeout = null)
    {
        var httpClient = new HttpClient(handler);
        return new OpenAiCompatibleProvider(
            "provider-1",
            BaseUrl,
            apiKey,
            httpClient,
            NullLogger<OpenAiCompatibleProvider>.Instance,
            headerTimeout);
    }

    private static async Task<List<ChatStreamEvent>> CollectAsync(
        ILlmProvider provider,
        CancellationToken cancellationToken = default)
    {
        var events = new List<ChatStreamEvent>();
        await foreach (var streamEvent in provider.StreamChatAsync(
            new ChatRequest("test-model", [ChatMessage.Text(MessageRole.User, "Hi")]),
            cancellationToken))
        {
            events.Add(streamEvent);
        }

        return events;
    }

    [Fact]
    public async Task StreamsTextUsageAndCompletion()
    {
        const string body =
            "data: {\"choices\":[{\"delta\":{\"content\":\"Hel\"},\"finish_reason\":null}]}\n\n" +
            "data: {\"choices\":[{\"delta\":{\"content\":\"lo\"},\"finish_reason\":\"stop\"}]}\n\n" +
            "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":3,\"completion_tokens\":2,\"total_tokens\":5}}\n\n" +
            "data: [DONE]\n\n";

        var handler = new MockHttpMessageHandler((_, _) =>
            Task.FromResult(MockHttpMessageHandler.SseResponse(body)));
        var provider = CreateProvider(handler);

        var events = await CollectAsync(provider);

        Assert.Collection(
            events,
            item => Assert.Equal("Hel", Assert.IsType<ChatStreamEvent.TextDelta>(item).Text),
            item => Assert.Equal("lo", Assert.IsType<ChatStreamEvent.TextDelta>(item).Text),
            item =>
            {
                var usage = Assert.IsType<ChatStreamEvent.UsageUpdated>(item).Usage;
                Assert.Equal(3, usage.PromptTokens);
                Assert.Equal(2, usage.CompletionTokens);
                Assert.Equal(5, usage.TotalTokens);
            },
            item => Assert.Equal("stop", Assert.IsType<ChatStreamEvent.Completed>(item).FinishReason));
    }

    [Fact]
    public async Task StreamsReasoningContentBeforeText()
    {
        const string body =
            "data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"think \"}}]}\n\n" +
            "data: {\"choices\":[{\"delta\":{\"content\":\"answer\"}}]}\n\n" +
            "data: [DONE]\n\n";

        var handler = new MockHttpMessageHandler((_, _) =>
            Task.FromResult(MockHttpMessageHandler.SseResponse(body)));
        var provider = CreateProvider(handler);

        var events = await CollectAsync(provider);

        Assert.Collection(
            events,
            item => Assert.Equal("think ", Assert.IsType<ChatStreamEvent.ReasoningDelta>(item).Text),
            item => Assert.Equal("answer", Assert.IsType<ChatStreamEvent.TextDelta>(item).Text),
            item => Assert.IsType<ChatStreamEvent.Completed>(item));
    }

    [Fact]
    public async Task AssemblesStreamedToolCalls()
    {
        const string body =
            "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"call_1\",\"type\":\"function\",\"function\":{\"name\":\"get_current_time\",\"arguments\":\"\"}}]}}]}\n\n" +
            "data: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"function\":{\"arguments\":\"{}\"}}]}}]}\n\n" +
            "data: {\"choices\":[{\"delta\":{},\"finish_reason\":\"tool_calls\"}]}\n\n" +
            "data: [DONE]\n\n";

        var handler = new MockHttpMessageHandler((_, _) =>
            Task.FromResult(MockHttpMessageHandler.SseResponse(body)));
        var provider = CreateProvider(handler);

        var events = await CollectAsync(provider);

        Assert.Collection(
            events,
            item =>
            {
                var call = Assert.IsType<ChatStreamEvent.ToolCallStarted>(item).Call;
                Assert.Equal("call_1", call.Id);
                Assert.Equal("get_current_time", call.Name);
                Assert.Equal("{}", call.ArgumentsJson);
            },
            item => Assert.Equal("tool_calls", Assert.IsType<ChatStreamEvent.Completed>(item).FinishReason));
    }

    [Fact]
    public async Task SendsBearerTokenAndExpectedRequest()
    {
        var handler = new MockHttpMessageHandler((_, _) =>
            Task.FromResult(MockHttpMessageHandler.SseResponse("data: [DONE]\n\n")));
        var provider = CreateProvider(handler);

        await CollectAsync(provider);

        Assert.NotNull(handler.LastRequest);
        Assert.Equal("https://api.example.com/v1/chat/completions", handler.LastRequest!.RequestUri!.ToString());
        Assert.Equal(new AuthenticationHeaderValue("Bearer", "secret-key"), handler.LastRequest.Headers.Authorization);
        Assert.Contains("\"stream\":true", handler.LastRequestBody);
        Assert.Contains("\"include_usage\":true", handler.LastRequestBody);
    }

    [Fact]
    public async Task OmitsAuthorizationHeaderWithoutApiKey()
    {
        var handler = new MockHttpMessageHandler((_, _) =>
            Task.FromResult(MockHttpMessageHandler.SseResponse("data: [DONE]\n\n")));
        var provider = CreateProvider(handler, apiKey: null);

        await CollectAsync(provider);

        Assert.Null(handler.LastRequest!.Headers.Authorization);
    }

    [Theory]
    [InlineData(HttpStatusCode.Unauthorized, ChatErrorKind.Authentication)]
    [InlineData(HttpStatusCode.Forbidden, ChatErrorKind.Authentication)]
    [InlineData(HttpStatusCode.TooManyRequests, ChatErrorKind.RateLimit)]
    [InlineData(HttpStatusCode.BadRequest, ChatErrorKind.InvalidRequest)]
    [InlineData(HttpStatusCode.InternalServerError, ChatErrorKind.Server)]
    public async Task MapsHttpStatusToErrorKind(HttpStatusCode status, ChatErrorKind expected)
    {
        var handler = new MockHttpMessageHandler((_, _) => Task.FromResult(new HttpResponseMessage(status)
        {
            Content = new StringContent(
                "{\"error\":{\"message\":\"upstream failed\"}}",
                Encoding.UTF8,
                "application/json"),
        }));
        var provider = CreateProvider(handler);

        var events = await CollectAsync(provider);

        var failed = Assert.IsType<ChatStreamEvent.Failed>(Assert.Single(events));
        Assert.Equal(expected, failed.Error.Kind);
        Assert.Equal((int)status, failed.Error.StatusCode);
        Assert.Contains("upstream failed", failed.Error.Detail);
    }

    [Fact]
    public async Task ReportsInvalidJsonChunk()
    {
        var handler = new MockHttpMessageHandler((_, _) =>
            Task.FromResult(MockHttpMessageHandler.SseResponse("data: {not-json}\n\n")));
        var provider = CreateProvider(handler);

        var events = await CollectAsync(provider);

        var failed = Assert.IsType<ChatStreamEvent.Failed>(Assert.Single(events));
        Assert.Equal(ChatErrorKind.InvalidResponse, failed.Error.Kind);
    }

    [Fact]
    public async Task ReportsProviderErrorObjectInStream()
    {
        var handler = new MockHttpMessageHandler((_, _) =>
            Task.FromResult(MockHttpMessageHandler.SseResponse(
                "data: {\"error\":{\"message\":\"model not found\"}}\n\n")));
        var provider = CreateProvider(handler);

        var events = await CollectAsync(provider);

        var failed = Assert.IsType<ChatStreamEvent.Failed>(Assert.Single(events));
        Assert.Equal(ChatErrorKind.InvalidRequest, failed.Error.Kind);
        Assert.Contains("model not found", failed.Error.Detail);
    }

    [Fact]
    public async Task ReportsHeaderTimeoutAsNetworkFailure()
    {
        var handler = new MockHttpMessageHandler(async (_, token) =>
        {
            await Task.Delay(Timeout.InfiniteTimeSpan, token);
            throw new InvalidOperationException("Unreachable.");
        });
        var provider = CreateProvider(handler, headerTimeout: TimeSpan.FromMilliseconds(100));

        var events = await CollectAsync(provider);

        var failed = Assert.IsType<ChatStreamEvent.Failed>(Assert.Single(events));
        Assert.Equal(ChatErrorKind.Network, failed.Error.Kind);
    }

    [Fact]
    public async Task ReportsNetworkFailure()
    {
        var handler = new MockHttpMessageHandler((_, _) =>
            throw new HttpRequestException("connection refused"));
        var provider = CreateProvider(handler);

        var events = await CollectAsync(provider);

        var failed = Assert.IsType<ChatStreamEvent.Failed>(Assert.Single(events));
        Assert.Equal(ChatErrorKind.Network, failed.Error.Kind);
    }

    [Fact]
    public async Task CancellationStopsStreaming()
    {
        var handler = new MockHttpMessageHandler((_, _) => Task.FromResult(new HttpResponseMessage(HttpStatusCode.OK)
        {
            Content = new StreamContent(new PendingStream(
                "data: {\"choices\":[{\"delta\":{\"content\":\"first\"}}]}\n\n")),
        }));
        var provider = CreateProvider(handler);
        using var cancellation = new CancellationTokenSource();

        var received = new List<ChatStreamEvent>();
        await Assert.ThrowsAnyAsync<OperationCanceledException>(async () =>
        {
            await foreach (var streamEvent in provider.StreamChatAsync(
                new ChatRequest("m", [ChatMessage.Text(MessageRole.User, "Hi")]),
                cancellation.Token))
            {
                received.Add(streamEvent);
                cancellation.Cancel();
            }
        });

        var delta = Assert.IsType<ChatStreamEvent.TextDelta>(Assert.Single(received));
        Assert.Equal("first", delta.Text);
    }

    private sealed class PendingStream(string prefix) : Stream
    {
        private readonly byte[] _prefix = Encoding.UTF8.GetBytes(prefix);
        private int _position;

        public override bool CanRead => true;

        public override bool CanSeek => false;

        public override bool CanWrite => false;

        public override long Length => throw new NotSupportedException();

        public override long Position
        {
            get => throw new NotSupportedException();
            set => throw new NotSupportedException();
        }

        public override void Flush()
        {
        }

        public override int Read(byte[] buffer, int offset, int count) =>
            Read(buffer.AsSpan(offset, count));

        public override int Read(Span<byte> buffer)
        {
            if (_position >= _prefix.Length)
            {
                Thread.Sleep(Timeout.Infinite);
            }

            var take = Math.Min(buffer.Length, _prefix.Length - _position);
            _prefix.AsSpan(_position, take).CopyTo(buffer);
            _position += take;
            return take;
        }

        public override async ValueTask<int> ReadAsync(Memory<byte> buffer, CancellationToken cancellationToken = default)
        {
            if (_position < _prefix.Length)
            {
                var take = Math.Min(buffer.Length, _prefix.Length - _position);
                _prefix.AsSpan(_position, take).CopyTo(buffer.Span);
                _position += take;
                return take;
            }

            await Task.Delay(Timeout.InfiniteTimeSpan, cancellationToken);
            return 0;
        }

        public override long Seek(long offset, SeekOrigin origin) => throw new NotSupportedException();

        public override void SetLength(long value) => throw new NotSupportedException();

        public override void Write(byte[] buffer, int offset, int count) => throw new NotSupportedException();
    }
}
