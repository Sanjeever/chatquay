using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;

namespace ChatQuay.Core.Conversations;

/// <summary>
/// Conversation use cases used by the UI.
/// </summary>
public sealed class ConversationService(IConversationRepository repository)
{
    public Task<IReadOnlyList<Conversation>> ListAsync(CancellationToken cancellationToken = default) =>
        repository.ListAsync(cancellationToken);

    public Task<Conversation?> GetAsync(Guid id, CancellationToken cancellationToken = default) =>
        repository.GetAsync(id, cancellationToken);

    public Task<Conversation> CreateAsync(CancellationToken cancellationToken = default) =>
        repository.CreateAsync(cancellationToken);

    public Task RenameAsync(Guid id, string title, CancellationToken cancellationToken = default) =>
        repository.UpdateTitleAsync(id, title.Trim(), cancellationToken);

    public Task DeleteAsync(Guid id, CancellationToken cancellationToken = default) =>
        repository.DeleteAsync(id, cancellationToken);

    /// <summary>
    /// Stores the generation settings snapshot taken when a conversation first sends.
    /// </summary>
    public Task UpdateConfigAsync(
        Guid conversationId,
        ConversationConfig config,
        CancellationToken cancellationToken = default) =>
        repository.UpdateConfigAsync(conversationId, config, cancellationToken);

    /// <summary>
    /// Updates a user message and removes every message that followed it.
    /// </summary>
    public async Task UpdateUserMessageAsync(
        Guid conversationId,
        Guid messageId,
        string text,
        IReadOnlyList<ContentPart>? preservedAttachments = null,
        CancellationToken cancellationToken = default)
    {
        List<ContentPart> content = [new TextContentPart(text)];
        if (preservedAttachments is { Count: > 0 })
        {
            content.AddRange(preservedAttachments);
        }

        await repository.UpdateMessageAsync(
            messageId,
            content,
            usage: null,
            cancellationToken).ConfigureAwait(false);

        await repository.DeleteMessagesFromAsync(
            conversationId,
            messageId,
            includeMessage: false,
            cancellationToken).ConfigureAwait(false);
    }

    public Task DeleteFromMessageAsync(
        Guid conversationId,
        Guid messageId,
        CancellationToken cancellationToken = default) =>
        repository.DeleteMessagesFromAsync(conversationId, messageId, includeMessage: true, cancellationToken);

    public Task DeleteAfterMessageAsync(
        Guid conversationId,
        Guid messageId,
        CancellationToken cancellationToken = default) =>
        repository.DeleteMessagesFromAsync(conversationId, messageId, includeMessage: false, cancellationToken);

    /// <summary>
    /// Appends a user message and, if the conversation has no title yet,
    /// derives one from the message text.
    /// </summary>
    public async Task<Message> AppendUserMessageAsync(
        Conversation conversation,
        string text,
        string? modelId,
        CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(conversation);

        var message = await repository.AppendMessageAsync(
            conversation.Id,
            MessageRole.User,
            [new TextContentPart(text)],
            modelId,
            usage: null,
            cancellationToken).ConfigureAwait(false);

        if (string.IsNullOrWhiteSpace(conversation.Title))
        {
            var title = ConversationTitles.FromUserText(text);
            if (title.Length > 0)
            {
                await repository.UpdateTitleAsync(conversation.Id, title, cancellationToken).ConfigureAwait(false);
            }
        }

        return message;
    }

    /// <summary>
    /// Appends a user message with optional image or document parts.
    /// </summary>
    public async Task<Message> AppendUserMessageAsync(
        Conversation conversation,
        string text,
        IReadOnlyList<ContentPart> attachments,
        string? modelId,
        CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(conversation);
        ArgumentNullException.ThrowIfNull(attachments);

        List<ContentPart> content = [];
        if (!string.IsNullOrWhiteSpace(text))
        {
            content.Add(new TextContentPart(text));
        }

        content.AddRange(attachments);

        var message = await repository.AppendMessageAsync(
            conversation.Id,
            MessageRole.User,
            content,
            modelId,
            usage: null,
            cancellationToken).ConfigureAwait(false);

        if (string.IsNullOrWhiteSpace(conversation.Title))
        {
            var title = ConversationTitles.FromUserText(text);
            if (title.Length > 0)
            {
                await repository.UpdateTitleAsync(conversation.Id, title, cancellationToken).ConfigureAwait(false);
            }
        }

        return message;
    }

    /// <summary>
    /// Appends an assistant response. Streaming may be stopped early, in which
    /// case the partial text is still stored.
    /// </summary>
    public Task<Message> AppendAssistantMessageAsync(
        Guid conversationId,
        string text,
        string? modelId,
        TokenUsage? usage,
        CancellationToken cancellationToken = default) =>
        repository.AppendMessageAsync(
            conversationId,
            MessageRole.Assistant,
            [new TextContentPart(text)],
            modelId,
            usage,
            cancellationToken);

    /// <summary>
    /// Appends an assistant response that optionally carries model reasoning
    /// and display-only tool call metadata.
    /// </summary>
    public Task<Message> AppendAssistantMessageAsync(
        Guid conversationId,
        string text,
        string? reasoning,
        IReadOnlyList<ContentPart>? extraParts,
        string? modelId,
        TokenUsage? usage,
        CancellationToken cancellationToken = default)
    {
        List<ContentPart> content = [new TextContentPart(text)];
        if (!string.IsNullOrWhiteSpace(reasoning))
        {
            content.Add(new ReasoningContentPart(reasoning));
        }

        if (extraParts is { Count: > 0 })
        {
            content.AddRange(extraParts);
        }

        return repository.AppendMessageAsync(
            conversationId,
            MessageRole.Assistant,
            content,
            modelId,
            usage,
            cancellationToken);
    }

    public Task<Message> AppendAssistantMessageAsync(
        Guid conversationId,
        string text,
        string? reasoning,
        string? modelId,
        TokenUsage? usage,
        CancellationToken cancellationToken = default) =>
        AppendAssistantMessageAsync(
            conversationId,
            text,
            reasoning,
            extraParts: null,
            modelId,
            usage,
            cancellationToken);
}
