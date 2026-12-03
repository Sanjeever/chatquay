namespace ChatQuay.Infrastructure.Persistence.Entities;

public sealed class ConversationEntity
{
    public Guid Id { get; set; }

    public string Title { get; set; } = string.Empty;

    public DateTimeOffset CreatedAt { get; set; }

    public DateTimeOffset UpdatedAt { get; set; }

    public List<MessageEntity> Messages { get; set; } = [];
}
