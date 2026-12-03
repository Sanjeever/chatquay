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

    protected override void OnModelCreating(ModelBuilder modelBuilder)
    {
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
