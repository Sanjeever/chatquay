using System.Runtime.CompilerServices;
using ChatQuay.Core.Models;
using ChatQuay.Core.Providers;

namespace ChatQuay.Core.Generation;

/// <summary>
/// Builds a provider request from conversation messages and streams the result.
/// </summary>
public sealed class ChatGenerationService(ProviderRegistry registry)
{
    public async IAsyncEnumerable<ChatStreamEvent> StreamAsync(
        ProviderConfig provider,
        string model,
        IReadOnlyList<Message> messages,
        [EnumeratorCancellation] CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(provider);
        ArgumentNullException.ThrowIfNull(messages);

        if (string.IsNullOrWhiteSpace(model))
        {
            throw new ArgumentException("A model id is required.", nameof(model));
        }

        var llm = await registry.CreateAsync(provider, cancellationToken).ConfigureAwait(false);
        var request = new ChatRequest(model.Trim(), messages.Select(message => message.ToChatMessage()).ToList());

        await foreach (var streamEvent in llm.StreamChatAsync(request, cancellationToken).ConfigureAwait(false))
        {
            yield return streamEvent;
        }
    }
}
