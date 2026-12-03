using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Generation;
using ChatQuay.Core.Models;
using ChatQuay.Core.Providers;

namespace ChatQuay.Tests.Infrastructure;

public sealed class ChatGenerationServiceTests
{
    private static readonly ProviderConfig Provider = new()
    {
        Id = "p1",
        Name = "Test",
        ProviderType = ProviderTypes.OpenAiCompatible,
        BaseUrl = "https://example.com/v1",
        DefaultModel = "m",
        CreatedAt = DateTimeOffset.UtcNow,
        UpdatedAt = DateTimeOffset.UtcNow,
    };

    [Fact]
    public async Task MapsConversationMessagesToProviderRequest()
    {
        var factory = new RecordingFactory();
        var registry = new ProviderRegistry();
        registry.Register(factory);
        var service = new ChatGenerationService(registry);

        var messages = new List<Message>
        {
            new(Guid.NewGuid(), MessageRole.User, [new TextContentPart("Hello")], DateTimeOffset.UtcNow),
            new(Guid.NewGuid(), MessageRole.Assistant, [new TextContentPart("Hi")], DateTimeOffset.UtcNow, "old-model"),
        };

        var events = new List<ChatStreamEvent>();
        await foreach (var streamEvent in service.StreamAsync(Provider, "test-model", messages))
        {
            events.Add(streamEvent);
        }

        Assert.NotNull(factory.LastRequest);
        Assert.Equal("test-model", factory.LastRequest!.Model);
        Assert.Equal(2, factory.LastRequest.Messages.Count);
        Assert.Equal(MessageRole.User, factory.LastRequest.Messages[0].Role);
        Assert.Equal("Hello", factory.LastRequest.Messages[0].PlainText);

        Assert.IsType<ChatStreamEvent.TextDelta>(events[0]);
        Assert.IsType<ChatStreamEvent.Completed>(events[1]);
    }

    [Fact]
    public async Task PrependsSystemPromptAndForwardsGenerationOptions()
    {
        var factory = new RecordingFactory();
        var registry = new ProviderRegistry();
        registry.Register(factory);
        var service = new ChatGenerationService(registry);

        var messages = new List<Message>
        {
            new(Guid.NewGuid(), MessageRole.User, [new TextContentPart("Hello")], DateTimeOffset.UtcNow),
        };

        var options = new ChatOptions
        {
            SystemPrompt = "Be brief.",
            Temperature = 0.4,
            TopP = 0.9,
            MaxOutputTokens = 128,
        };

        await foreach (var _ in service.StreamAsync(Provider, "test-model", messages, options))
        {
        }

        Assert.NotNull(factory.LastRequest);
        Assert.Equal(2, factory.LastRequest!.Messages.Count);
        Assert.Equal(MessageRole.System, factory.LastRequest.Messages[0].Role);
        Assert.Equal("Be brief.", factory.LastRequest.Messages[0].PlainText);
        Assert.Equal(0.4, factory.LastRequest.Temperature);
        Assert.Equal(0.9, factory.LastRequest.TopP);
        Assert.Equal(128, factory.LastRequest.MaxOutputTokens);
    }

    [Fact]
    public async Task DoesNotReplayPersistedToolMetadata()
    {
        var factory = new RecordingFactory();
        var registry = new ProviderRegistry();
        registry.Register(factory);
        var service = new ChatGenerationService(registry);

        var messages = new List<Message>
        {
            new(
                Guid.NewGuid(),
                MessageRole.Assistant,
                [
                    new TextContentPart("answer"),
                    new ToolCallContentPart("call_1", "get_current_time", "{}"),
                    new ToolResultContentPart("call_1", "get_current_time", "{}"),
                ],
                DateTimeOffset.UtcNow),
            new(Guid.NewGuid(), MessageRole.User, [new TextContentPart("next")], DateTimeOffset.UtcNow),
        };

        await foreach (var _ in service.StreamAsync(Provider, "test-model", messages))
        {
        }

        Assert.NotNull(factory.LastRequest);
        Assert.DoesNotContain(
            factory.LastRequest!.Messages[0].Content,
            part => part is ToolCallContentPart or ToolResultContentPart);
    }

    [Fact]
    public async Task ExecutesToolsAndSendsResultsBackToProvider()
    {
        var factory = new ToolFlowFactory();
        var registry = new ProviderRegistry();
        registry.Register(factory);
        var service = new ChatGenerationService(registry);

        var messages = new List<Message>
        {
            new(Guid.NewGuid(), MessageRole.User, [new TextContentPart("What time is it?")], DateTimeOffset.UtcNow),
        };

        var events = new List<ChatStreamEvent>();
        await foreach (var streamEvent in service.StreamAsync(
            Provider,
            "test-model",
            messages,
            new ChatOptions { Tools = [new EchoTool()] }))
        {
            events.Add(streamEvent);
        }

        Assert.Contains(events, item => item is ChatStreamEvent.ToolCallStarted);
        Assert.Contains(events, item => item is ChatStreamEvent.ToolResultReady { Result: "{\"ok\":true}" });
        Assert.Contains(events, item => item is ChatStreamEvent.TextDelta { Text: "final" });
        Assert.Equal(2, factory.Requests.Count);

        var secondRequest = factory.Requests[1];
        Assert.Contains(secondRequest.Messages, message =>
            message.Role == MessageRole.Assistant &&
            message.Content.OfType<ToolCallContentPart>().Any());
        Assert.Contains(secondRequest.Messages, message =>
            message.Role == MessageRole.Tool &&
            message.Content.OfType<ToolResultContentPart>().Any(result => result.CallId == "call_1"));
    }

    [Fact]
    public async Task RejectsEmptyModelWhenEnumerated()
    {
        var registry = new ProviderRegistry();
        registry.Register(new RecordingFactory());
        var service = new ChatGenerationService(registry);

        await Assert.ThrowsAsync<ArgumentException>(async () =>
        {
            await foreach (var _ in service.StreamAsync(Provider, "   ", []))
            {
            }
        });
    }

    private sealed class EchoTool : IChatTool
    {
        public ToolDefinition Definition { get; } = new(
            "echo",
            "Echo the request.",
            "{\"type\":\"object\",\"properties\":{}}");

        public Task<string> ExecuteAsync(string argumentsJson, CancellationToken cancellationToken = default) =>
            Task.FromResult("{\"ok\":true}");
    }

    private sealed class ToolFlowFactory : ILlmProviderFactory
    {
        public string ProviderType => ProviderTypes.OpenAiCompatible;

        public List<ChatRequest> Requests { get; } = [];

        public Task<ILlmProvider> CreateAsync(ProviderConfig config, CancellationToken cancellationToken = default) =>
            Task.FromResult<ILlmProvider>(new ToolFlowProvider(this));

        private sealed class ToolFlowProvider(ToolFlowFactory factory) : ILlmProvider
        {
            public string ProviderId => "p1";

            public async IAsyncEnumerable<ChatStreamEvent> StreamChatAsync(
                ChatRequest request,
                [System.Runtime.CompilerServices.EnumeratorCancellation] CancellationToken cancellationToken = default)
            {
                factory.Requests.Add(request);
                if (factory.Requests.Count == 1)
                {
                    yield return new ChatStreamEvent.ToolCallStarted(new ToolCall("call_1", "echo", "{}"));
                    yield return new ChatStreamEvent.Completed("tool_calls");
                }
                else
                {
                    yield return new ChatStreamEvent.TextDelta("final");
                    yield return new ChatStreamEvent.Completed("stop");
                }

                await Task.Yield();
            }
        }
    }

    private sealed class RecordingFactory : ILlmProviderFactory
    {
        public string ProviderType => ProviderTypes.OpenAiCompatible;

        public ChatRequest? LastRequest { get; private set; }

        public Task<ILlmProvider> CreateAsync(ProviderConfig config, CancellationToken cancellationToken = default) =>
            Task.FromResult<ILlmProvider>(new RecordingProvider(this));

        private sealed class RecordingProvider(RecordingFactory factory) : ILlmProvider
        {
            public string ProviderId => "p1";

            public async IAsyncEnumerable<ChatStreamEvent> StreamChatAsync(
                ChatRequest request,
                [System.Runtime.CompilerServices.EnumeratorCancellation] CancellationToken cancellationToken = default)
            {
                factory.LastRequest = request;
                yield return new ChatStreamEvent.TextDelta("ok");
                await Task.Yield();
                yield return new ChatStreamEvent.Completed("stop");
            }
        }
    }
}
