using System.Net;
using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Providers.Anthropic;
using Microsoft.Extensions.Logging.Abstractions;

namespace ChatQuay.Tests.Infrastructure;

public sealed class AnthropicProviderTests
{
    private const string BaseUrl = "https://api.example.com/v1";

    private static AnthropicProvider CreateProvider(
        MockHttpMessageHandler handler,
        string? apiKey = "secret-key")
    {
        return new AnthropicProvider(
            "provider-1",
            BaseUrl,
            apiKey,
            new HttpClient(handler),
            NullLogger<AnthropicProvider>.Instance);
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
    public async Task StreamsThinkingTextUsageAndCompletion()
    {
        const string body =
            "event: message_start\n" +
            "data: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tokens\":0,\"output_tokens\":0}}}\n\n" +
            "event: content_block_delta\n" +
            "data: {\"type\":\"content_block_delta\",\"delta\":{\"type\":\"thinking_delta\",\"thinking\":\"plan\"}}\n\n" +
            "event: content_block_delta\n" +
            "data: {\"type\":\"content_block_delta\",\"delta\":{\"type\":\"text_delta\",\"text\":\"Hello\"}}\n\n" +
            "event: message_delta\n" +
            "data: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"},\"usage\":{\"input_tokens\":10,\"output_tokens\":5}}\n\n" +
            "event: message_stop\n" +
            "data: {\"type\":\"message_stop\"}\n\n";

        var handler = new MockHttpMessageHandler((_, _) =>
            Task.FromResult(MockHttpMessageHandler.SseResponse(body)));
        var provider = CreateProvider(handler);

        var events = await CollectAsync(provider);

        Assert.Collection(
            events,
            item => Assert.Equal("plan", Assert.IsType<ChatStreamEvent.ReasoningDelta>(item).Text),
            item => Assert.Equal("Hello", Assert.IsType<ChatStreamEvent.TextDelta>(item).Text),
            item =>
            {
                var usage = Assert.IsType<ChatStreamEvent.UsageUpdated>(item).Usage;
                Assert.Equal(10, usage.PromptTokens);
                Assert.Equal(5, usage.CompletionTokens);
                Assert.Equal(15, usage.TotalTokens);
            },
            item => Assert.Equal("end_turn", Assert.IsType<ChatStreamEvent.Completed>(item).FinishReason));
    }

    [Fact]
    public async Task StreamsToolUseBlocks()
    {
        const string body =
            "event: message_start\n" +
            "data: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tokens\":10,\"output_tokens\":0}}}\n\n" +
            "event: content_block_start\n" +
            "data: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"tool_use\",\"id\":\"call_1\",\"name\":\"get_current_time\"}}\n\n" +
            "event: content_block_delta\n" +
            "data: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"input_json_delta\",\"partial_json\":\"{}\"}}\n\n" +
            "event: content_block_stop\n" +
            "data: {\"type\":\"content_block_stop\",\"index\":0}\n\n" +
            "event: message_delta\n" +
            "data: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"tool_use\"},\"usage\":{\"output_tokens\":5}}\n\n" +
            "event: message_stop\n" +
            "data: {\"type\":\"message_stop\"}\n\n";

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
            item => Assert.IsType<ChatStreamEvent.UsageUpdated>(item),
            item => Assert.Equal("tool_use", Assert.IsType<ChatStreamEvent.Completed>(item).FinishReason));
    }

    [Fact]
    public async Task SendsApiKeyVersionAndExpectedRequest()
    {
        var handler = new MockHttpMessageHandler((_, _) =>
            Task.FromResult(MockHttpMessageHandler.SseResponse("event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")));
        var provider = CreateProvider(handler);

        await CollectAsync(provider);

        Assert.NotNull(handler.LastRequest);
        Assert.Equal("https://api.example.com/v1/messages", handler.LastRequest!.RequestUri!.ToString());
        Assert.Equal("secret-key", handler.LastRequest.Headers.GetValues("x-api-key").Single());
        Assert.Equal("2023-06-01", handler.LastRequest.Headers.GetValues("anthropic-version").Single());
        Assert.Contains("\"stream\":true", handler.LastRequestBody);
        Assert.Contains("\"max_tokens\":4096", handler.LastRequestBody);
    }

    [Fact]
    public async Task OmitsApiKeyWhenMissing()
    {
        var handler = new MockHttpMessageHandler((_, _) =>
            Task.FromResult(MockHttpMessageHandler.SseResponse("event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n")));
        var provider = CreateProvider(handler, apiKey: null);

        await CollectAsync(provider);

        Assert.False(handler.LastRequest!.Headers.Contains("x-api-key"));
    }

    [Theory]
    [InlineData(HttpStatusCode.Unauthorized, ChatErrorKind.Authentication)]
    [InlineData(HttpStatusCode.TooManyRequests, ChatErrorKind.RateLimit)]
    [InlineData(HttpStatusCode.BadRequest, ChatErrorKind.InvalidRequest)]
    [InlineData(HttpStatusCode.InternalServerError, ChatErrorKind.Server)]
    public async Task MapsHttpStatusToErrorKind(HttpStatusCode status, ChatErrorKind expected)
    {
        var handler = new MockHttpMessageHandler((_, _) => Task.FromResult(new HttpResponseMessage(status)
        {
            Content = new StringContent("{\"error\":{\"message\":\"upstream failed\"}}"),
        }));
        var provider = CreateProvider(handler);

        var events = await CollectAsync(provider);

        var failed = Assert.IsType<ChatStreamEvent.Failed>(Assert.Single(events));
        Assert.Equal(expected, failed.Error.Kind);
        Assert.Contains("upstream failed", failed.Error.Detail);
    }
}
