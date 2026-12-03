using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Persistence.Entities;
using Microsoft.EntityFrameworkCore;

namespace ChatQuay.Infrastructure.Persistence.Repositories;

public sealed class AssistantRepository(IDbContextFactory<ChatQuayDbContext> contextFactory) : IAssistantRepository
{
    public async Task<IReadOnlyList<Assistant>> ListAsync(CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var rows = await db.Assistants
            .AsNoTracking()
            .OrderBy(assistant => assistant.Name)
            .ThenBy(assistant => assistant.CreatedAt)
            .ToListAsync(cancellationToken)
            .ConfigureAwait(false);

        return rows.Select(Map).ToList();
    }

    public async Task<Assistant?> GetAsync(Guid id, CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var row = await db.Assistants
            .AsNoTracking()
            .SingleOrDefaultAsync(assistant => assistant.Id == id, cancellationToken)
            .ConfigureAwait(false);

        return row is null ? null : Map(row);
    }

    public async Task SaveAsync(Assistant assistant, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(assistant);

        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var row = await db.Assistants
            .SingleOrDefaultAsync(existing => existing.Id == assistant.Id, cancellationToken)
            .ConfigureAwait(false);

        if (row is null)
        {
            row = new AssistantEntity { Id = assistant.Id };
            db.Assistants.Add(row);
        }

        row.Name = assistant.Name;
        row.SystemPrompt = assistant.SystemPrompt;
        row.ProviderId = assistant.ProviderId;
        row.Model = assistant.Model;
        row.Temperature = assistant.Temperature;
        row.TopP = assistant.TopP;
        row.MaxOutputTokens = assistant.MaxOutputTokens;
        row.ContextTokenLimit = assistant.ContextTokenLimit;
        row.CreatedAt = assistant.CreatedAt;
        row.UpdatedAt = assistant.UpdatedAt;

        await db.SaveChangesAsync(cancellationToken).ConfigureAwait(false);
    }

    public async Task DeleteAsync(Guid id, CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        await db.Assistants.Where(assistant => assistant.Id == id).ExecuteDeleteAsync(cancellationToken).ConfigureAwait(false);
    }

    private static Assistant Map(AssistantEntity entity) =>
        new(
            entity.Id,
            entity.Name,
            entity.SystemPrompt,
            entity.ProviderId,
            entity.Model,
            entity.Temperature,
            entity.TopP,
            entity.MaxOutputTokens,
            entity.CreatedAt,
            entity.UpdatedAt)
        {
            ContextTokenLimit = entity.ContextTokenLimit,
        };
}
