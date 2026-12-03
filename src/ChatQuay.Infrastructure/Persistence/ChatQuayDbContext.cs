using ChatQuay.Infrastructure.Persistence.Entities;
using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Storage.ValueConversion;

namespace ChatQuay.Infrastructure.Persistence;

public sealed class ChatQuayDbContext(DbContextOptions<ChatQuayDbContext> options) : DbContext(options)
{
    // SQLite cannot sort or compare DateTimeOffset values directly, so they are
    // persisted as UTC ticks and reconstructed as UTC offsets.
    private static readonly ValueConverter<DateTimeOffset, long> DateTimeOffsetConverter = new(
        value => value.UtcTicks,
        value => new DateTimeOffset(value, TimeSpan.Zero));

    public DbSet<ProviderEntity> Providers => Set<ProviderEntity>();

    public DbSet<ConversationEntity> Conversations => Set<ConversationEntity>();

    public DbSet<MessageEntity> Messages => Set<MessageEntity>();

    public DbSet<SettingEntity> Settings => Set<SettingEntity>();

    public DbSet<AssistantEntity> Assistants => Set<AssistantEntity>();

    protected override void OnModelCreating(ModelBuilder modelBuilder)
    {
        modelBuilder.Entity<AssistantEntity>(entity =>
        {
            entity.ToTable("assistants");
            entity.HasKey(assistant => assistant.Id);
            entity.Property(assistant => assistant.Id).HasColumnName("id");
            entity.Property(assistant => assistant.Name).HasColumnName("name").HasMaxLength(200).IsRequired();
            entity.Property(assistant => assistant.SystemPrompt).HasColumnName("system_prompt").IsRequired();
            entity.Property(assistant => assistant.ProviderId).HasColumnName("provider_id").HasMaxLength(64);
            entity.Property(assistant => assistant.Model).HasColumnName("model").HasMaxLength(200);
            entity.Property(assistant => assistant.Temperature).HasColumnName("temperature");
            entity.Property(assistant => assistant.TopP).HasColumnName("top_p");
            entity.Property(assistant => assistant.MaxOutputTokens).HasColumnName("max_output_tokens");
            entity.Property(assistant => assistant.ContextTokenLimit).HasColumnName("context_token_limit");
            entity.Property(assistant => assistant.CreatedAt).HasColumnName("created_at").HasConversion(DateTimeOffsetConverter);
            entity.Property(assistant => assistant.UpdatedAt).HasColumnName("updated_at").HasConversion(DateTimeOffsetConverter);
            entity.HasIndex(assistant => assistant.UpdatedAt);
        });

        modelBuilder.Entity<ProviderEntity>(entity =>
        {
            entity.ToTable("providers");
            entity.HasKey(provider => provider.Id);
            entity.Property(provider => provider.Id).HasColumnName("id").HasMaxLength(64);
            entity.Property(provider => provider.Name).HasColumnName("name").HasMaxLength(200).IsRequired();
            entity.Property(provider => provider.ProviderType).HasColumnName("provider_type").HasMaxLength(100).IsRequired();
            entity.Property(provider => provider.BaseUrl).HasColumnName("base_url").HasMaxLength(2048).IsRequired();
            entity.Property(provider => provider.DefaultModel).HasColumnName("default_model").HasMaxLength(200).IsRequired();
            entity.Property(provider => provider.ModelsJson).HasColumnName("models_json").IsRequired();
            entity.Property(provider => provider.CreatedAt).HasColumnName("created_at").HasConversion(DateTimeOffsetConverter);
            entity.Property(provider => provider.UpdatedAt).HasColumnName("updated_at").HasConversion(DateTimeOffsetConverter);
            entity.HasIndex(provider => provider.UpdatedAt);
        });

        modelBuilder.Entity<ConversationEntity>(entity =>
        {
            entity.ToTable("conversations");
            entity.HasKey(conversation => conversation.Id);
            entity.Property(conversation => conversation.Id).HasColumnName("id");
            entity.Property(conversation => conversation.Title).HasColumnName("title").HasMaxLength(200).IsRequired();
            entity.Property(conversation => conversation.CreatedAt).HasColumnName("created_at").HasConversion(DateTimeOffsetConverter);
            entity.Property(conversation => conversation.UpdatedAt).HasColumnName("updated_at").HasConversion(DateTimeOffsetConverter);
            entity.Property(conversation => conversation.AssistantId).HasColumnName("assistant_id");
            entity.Property(conversation => conversation.ProviderId).HasColumnName("provider_id").HasMaxLength(64);
            entity.Property(conversation => conversation.ModelId).HasColumnName("model_id").HasMaxLength(200);
            entity.Property(conversation => conversation.SystemPrompt).HasColumnName("system_prompt");
            entity.Property(conversation => conversation.Temperature).HasColumnName("temperature");
            entity.Property(conversation => conversation.TopP).HasColumnName("top_p");
            entity.Property(conversation => conversation.MaxOutputTokens).HasColumnName("max_output_tokens");
            entity.Property(conversation => conversation.ContextTokenLimit).HasColumnName("context_token_limit");
            entity.Property(conversation => conversation.IsConfigured).HasColumnName("is_configured");
            entity.HasIndex(conversation => conversation.UpdatedAt);
            entity.HasMany(conversation => conversation.Messages)
                .WithOne(message => message.Conversation)
                .HasForeignKey(message => message.ConversationId)
                .OnDelete(DeleteBehavior.Cascade);
        });

        modelBuilder.Entity<MessageEntity>(entity =>
        {
            entity.ToTable("messages");
            entity.HasKey(message => message.Id);
            entity.Property(message => message.Id).HasColumnName("id");
            entity.Property(message => message.ConversationId).HasColumnName("conversation_id");
            entity.Property(message => message.Sequence).HasColumnName("sequence");
            entity.Property(message => message.Role).HasColumnName("role");
            entity.Property(message => message.ContentJson).HasColumnName("content_json").IsRequired();
            entity.Property(message => message.CreatedAt).HasColumnName("created_at").HasConversion(DateTimeOffsetConverter);
            entity.Property(message => message.ModelId).HasColumnName("model_id").HasMaxLength(200);
            entity.Property(message => message.PromptTokens).HasColumnName("prompt_tokens");
            entity.Property(message => message.CompletionTokens).HasColumnName("completion_tokens");
            entity.Property(message => message.TotalTokens).HasColumnName("total_tokens");
            entity.HasIndex(message => new { message.ConversationId, message.Sequence }).IsUnique();
        });

        modelBuilder.Entity<SettingEntity>(entity =>
        {
            entity.ToTable("settings");
            entity.HasKey(setting => setting.Key);
            entity.Property(setting => setting.Key).HasColumnName("key").HasMaxLength(100);
            entity.Property(setting => setting.Value).HasColumnName("value").IsRequired();
        });
    }
}
