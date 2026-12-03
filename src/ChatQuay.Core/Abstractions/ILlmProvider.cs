using ChatQuay.Core.Models;

namespace ChatQuay.Core.Abstractions;

/// <summary>
/// A chat-completion provider adapter. Implementations translate the internal
/// domain model to a concrete wire protocol and stream events back.
/// </summary>
public interface ILlmProvider
{
    string ProviderId { get; }

    IAsyncEnumerable<ChatStreamEvent> StreamChatAsync(
        ChatRequest request,
        CancellationToken cancellationToken = default);
}

/// <summary>
/// Creates provider adapters for stored configurations.
/// </summary>
public interface ILlmProviderFactory
{
    string ProviderType { get; }

    Task<ILlmProvider> CreateAsync(ProviderConfig config, CancellationToken cancellationToken = default);
}
