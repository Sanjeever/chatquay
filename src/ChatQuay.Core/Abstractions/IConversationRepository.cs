using ChatQuay.Core.Models;

namespace ChatQuay.Core.Abstractions;

/// <summary>
/// Persistence for conversations and their messages.
/// </summary>
public interface IConversationRepository
{
    Task<IReadOnlyList<Conversation>> ListAsync(CancellationToken cancellationToken = default);

    Task<Conversation?> GetAsync(Guid id, CancellationToken cancellationToken = default);

    Task<Conversation> CreateAsync(CancellationToken cancellationToken = default);

    Task UpdateTitleAsync(Guid id, string title, CancellationToken cancellationToken = default);

    Task UpdateConfigAsync(Guid id, ConversationConfig config, CancellationToken cancellationToken = default);

    Task DeleteAsync(Guid id, CancellationToken cancellationToken = default);

    Task<Message> AppendMessageAsync(
        Guid conversationId,
        MessageRole role,
        IReadOnlyList<ContentPart> content,
        string? modelId,
        TokenUsage? usage,
        CancellationToken cancellationToken = default);

    Task UpdateMessageAsync(
        Guid messageId,
        IReadOnlyList<ContentPart> content,
        TokenUsage? usage,
        CancellationToken cancellationToken = default);

    Task DeleteMessagesFromAsync(
        Guid conversationId,
        Guid messageId,
        bool includeMessage,
        CancellationToken cancellationToken = default);
}
