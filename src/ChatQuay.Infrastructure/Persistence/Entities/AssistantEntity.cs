namespace ChatQuay.Infrastructure.Persistence.Entities;

public sealed class AssistantEntity
{
    public Guid Id { get; set; }

    public string Name { get; set; } = string.Empty;

    public string SystemPrompt { get; set; } = string.Empty;

    public string? ProviderId { get; set; }

    public string? Model { get; set; }

    public double? Temperature { get; set; }

    public double? TopP { get; set; }

    public int? MaxOutputTokens { get; set; }

    public int? ContextTokenLimit { get; set; }

    public DateTimeOffset CreatedAt { get; set; }

    public DateTimeOffset UpdatedAt { get; set; }
}
