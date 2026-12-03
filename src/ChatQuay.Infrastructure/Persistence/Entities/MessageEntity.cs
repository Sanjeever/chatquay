namespace ChatQuay.Infrastructure.Persistence.Entities;

public sealed class MessageEntity
{
    public Guid Id { get; set; }

    public Guid ConversationId { get; set; }

    public int Sequence { get; set; }

    public int Role { get; set; }

    public string ContentJson { get; set; } = "[]";

    public DateTimeOffset CreatedAt { get; set; }

    public string? ModelId { get; set; }

    public int? PromptTokens { get; set; }

    public int? CompletionTokens { get; set; }

    public int? TotalTokens { get; set; }

    public ConversationEntity? Conversation { get; set; }
}
