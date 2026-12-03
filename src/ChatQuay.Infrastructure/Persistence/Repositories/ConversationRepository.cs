using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Persistence.Entities;
using Microsoft.EntityFrameworkCore;

namespace ChatQuay.Infrastructure.Persistence.Repositories;

public sealed class ConversationRepository(IDbContextFactory<ChatQuayDbContext> contextFactory) : IConversationRepository
{
    public async Task<IReadOnlyList<Conversation>> ListAsync(CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var rows = await db.Conversations
            .AsNoTracking()
            .OrderByDescending(conversation => conversation.UpdatedAt)
            .ToListAsync(cancellationToken)
            .ConfigureAwait(false);

        return rows.Select(row => MapConversation(row, [])).ToList();
    }

    public async Task<Conversation?> GetAsync(Guid id, CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var row = await db.Conversations
            .AsNoTracking()
            .Include(conversation => conversation.Messages)
            .SingleOrDefaultAsync(conversation => conversation.Id == id, cancellationToken)
            .ConfigureAwait(false);

        if (row is null)
        {
            return null;
        }

        var messages = row.Messages
            .OrderBy(message => message.Sequence)
            .Select(MapMessage)
            .ToList();

        return MapConversation(row, messages);
    }

    public async Task<Conversation> CreateAsync(CancellationToken cancellationToken = default)
    {
        var now = DateTimeOffset.UtcNow;
        var entity = new ConversationEntity
        {
            Id = Guid.NewGuid(),
            Title = string.Empty,
            CreatedAt = now,
            UpdatedAt = now,
        };

        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        db.Conversations.Add(entity);
        await db.SaveChangesAsync(cancellationToken).ConfigureAwait(false);

        return MapConversation(entity, []);
    }

    public async Task UpdateTitleAsync(Guid id, string title, CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var entity = await db.Conversations.SingleOrDefaultAsync(conversation => conversation.Id == id, cancellationToken).ConfigureAwait(false);
        if (entity is null)
        {
            return;
        }

        entity.Title = title;
        await db.SaveChangesAsync(cancellationToken).ConfigureAwait(false);
    }

    public async Task UpdateConfigAsync(Guid id, ConversationConfig config, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(config);

        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var entity = await db.Conversations.SingleOrDefaultAsync(conversation => conversation.Id == id, cancellationToken).ConfigureAwait(false);
        if (entity is null)
        {
            return;
        }

        entity.AssistantId = config.AssistantId;
        entity.ProviderId = config.ProviderId;
        entity.ModelId = config.ModelId;
        entity.SystemPrompt = config.SystemPrompt;
        entity.Temperature = config.Temperature;
        entity.TopP = config.TopP;
        entity.MaxOutputTokens = config.MaxOutputTokens;
        entity.ContextTokenLimit = config.ContextTokenLimit;
        entity.IsConfigured = true;
        await db.SaveChangesAsync(cancellationToken).ConfigureAwait(false);
    }

    public async Task DeleteAsync(Guid id, CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        await using var transaction = await db.Database.BeginTransactionAsync(cancellationToken).ConfigureAwait(false);

        await db.Messages.Where(message => message.ConversationId == id).ExecuteDeleteAsync(cancellationToken).ConfigureAwait(false);
        await db.Conversations.Where(conversation => conversation.Id == id).ExecuteDeleteAsync(cancellationToken).ConfigureAwait(false);

        await transaction.CommitAsync(cancellationToken).ConfigureAwait(false);
    }

    public async Task<Message> AppendMessageAsync(
        Guid conversationId,
        MessageRole role,
        IReadOnlyList<ContentPart> content,
        string? modelId,
        TokenUsage? usage,
        CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var conversation = await db.Conversations
            .SingleOrDefaultAsync(row => row.Id == conversationId, cancellationToken)
            .ConfigureAwait(false)
            ?? throw new InvalidOperationException("Conversation not found.");

        var lastSequence = await db.Messages
            .Where(message => message.ConversationId == conversationId)
            .MaxAsync(message => (int?)message.Sequence, cancellationToken)
            .ConfigureAwait(false) ?? 0;

        var now = DateTimeOffset.UtcNow;
        var entity = new MessageEntity
        {
            Id = Guid.NewGuid(),
            ConversationId = conversationId,
            Sequence = lastSequence + 1,
            Role = (int)role,
            ContentJson = MessageContentSerializer.Serialize(content),
            CreatedAt = now,
            ModelId = modelId,
            PromptTokens = usage?.PromptTokens,
            CompletionTokens = usage?.CompletionTokens,
            TotalTokens = usage?.TotalTokens,
        };

        db.Messages.Add(entity);
        conversation.UpdatedAt = now;
        await db.SaveChangesAsync(cancellationToken).ConfigureAwait(false);

        return MapMessage(entity);
    }

    public async Task UpdateMessageAsync(
        Guid messageId,
        IReadOnlyList<ContentPart> content,
        TokenUsage? usage,
        CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var entity = await db.Messages.SingleOrDefaultAsync(message => message.Id == messageId, cancellationToken).ConfigureAwait(false);
        if (entity is null)
        {
            return;
        }

        entity.ContentJson = MessageContentSerializer.Serialize(content);
        entity.PromptTokens = usage?.PromptTokens;
        entity.CompletionTokens = usage?.CompletionTokens;
        entity.TotalTokens = usage?.TotalTokens;
        await db.SaveChangesAsync(cancellationToken).ConfigureAwait(false);
    }

    public async Task DeleteMessagesFromAsync(
        Guid conversationId,
        Guid messageId,
        bool includeMessage,
        CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var target = await db.Messages
            .AsNoTracking()
            .SingleOrDefaultAsync(
                message => message.Id == messageId && message.ConversationId == conversationId,
                cancellationToken)
            .ConfigureAwait(false);

        if (target is null)
        {
            return;
        }

        var query = db.Messages.Where(message => message.ConversationId == conversationId);
        query = includeMessage
            ? query.Where(message => message.Sequence >= target.Sequence)
            : query.Where(message => message.Sequence > target.Sequence);

        await query.ExecuteDeleteAsync(cancellationToken).ConfigureAwait(false);

        var conversation = await db.Conversations
            .SingleOrDefaultAsync(row => row.Id == conversationId, cancellationToken)
            .ConfigureAwait(false);
        if (conversation is not null)
        {
            conversation.UpdatedAt = DateTimeOffset.UtcNow;
            await db.SaveChangesAsync(cancellationToken).ConfigureAwait(false);
        }
    }

    private static Conversation MapConversation(ConversationEntity entity, IReadOnlyList<Message> messages) =>
        new(entity.Id, entity.Title, entity.CreatedAt, entity.UpdatedAt, messages)
        {
            AssistantId = entity.AssistantId,
            ProviderId = entity.ProviderId,
            ModelId = entity.ModelId,
            SystemPrompt = entity.SystemPrompt,
            Temperature = entity.Temperature,
            TopP = entity.TopP,
            MaxOutputTokens = entity.MaxOutputTokens,
            ContextTokenLimit = entity.ContextTokenLimit,
            IsConfigured = entity.IsConfigured,
        };

    private static Message MapMessage(MessageEntity entity) =>
        new(
            entity.Id,
            (MessageRole)entity.Role,
            MessageContentSerializer.Deserialize(entity.ContentJson),
            entity.CreatedAt,
            entity.ModelId,
            TokenUsage.Create(entity.PromptTokens, entity.CompletionTokens, entity.TotalTokens));
}
