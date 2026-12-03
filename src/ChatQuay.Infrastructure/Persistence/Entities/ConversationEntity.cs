namespace ChatQuay.Infrastructure.Persistence.Entities;

public sealed class ConversationEntity
{
    public Guid Id { get; set; }

    public string Title { get; set; } = string.Empty;

    public DateTimeOffset CreatedAt { get; set; }

    public DateTimeOffset UpdatedAt { get; set; }

    public Guid? AssistantId { get; set; }

    public string? ProviderId { get; set; }

    public string? ModelId { get; set; }

    public string? SystemPrompt { get; set; }

    public double? Temperature { get; set; }

    public double? TopP { get; set; }

    public int? MaxOutputTokens { get; set; }

    public int? ContextTokenLimit { get; set; }

    public bool IsConfigured { get; set; }

    public List<MessageEntity> Messages { get; set; } = [];
}
