using System.Text.Json;
using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Persistence.Entities;
using Microsoft.EntityFrameworkCore;

namespace ChatQuay.Infrastructure.Persistence.Repositories;

public sealed class ProviderRepository(IDbContextFactory<ChatQuayDbContext> contextFactory) : IProviderRepository
{
    public async Task<IReadOnlyList<ProviderConfig>> ListAsync(CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var rows = await db.Providers
            .AsNoTracking()
            .OrderBy(provider => provider.Name)
            .ToListAsync(cancellationToken)
            .ConfigureAwait(false);

        return rows.Select(Map).ToList();
    }

    public async Task<ProviderConfig?> GetAsync(string id, CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var row = await db.Providers
            .AsNoTracking()
            .SingleOrDefaultAsync(provider => provider.Id == id, cancellationToken)
            .ConfigureAwait(false);

        return row is null ? null : Map(row);
    }

    public async Task SaveAsync(ProviderConfig config, CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        var row = await db.Providers.SingleOrDefaultAsync(provider => provider.Id == config.Id, cancellationToken).ConfigureAwait(false);

        if (row is null)
        {
            row = new ProviderEntity { Id = config.Id };
            db.Providers.Add(row);
        }

        row.Name = config.Name;
        row.ProviderType = config.ProviderType;
        row.BaseUrl = config.BaseUrl;
        row.DefaultModel = config.DefaultModel;
        row.ModelsJson = JsonSerializer.Serialize(config.Models);
        row.CreatedAt = config.CreatedAt;
        row.UpdatedAt = config.UpdatedAt;

        await db.SaveChangesAsync(cancellationToken).ConfigureAwait(false);
    }

    public async Task DeleteAsync(string id, CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        await db.Providers.Where(provider => provider.Id == id).ExecuteDeleteAsync(cancellationToken).ConfigureAwait(false);
    }

    private static ProviderConfig Map(ProviderEntity entity) => new()
    {
        Id = entity.Id,
        Name = entity.Name,
        ProviderType = entity.ProviderType,
        BaseUrl = entity.BaseUrl,
        DefaultModel = entity.DefaultModel,
        Models = JsonSerializer.Deserialize<List<string>>(entity.ModelsJson) ?? [],
        CreatedAt = entity.CreatedAt,
        UpdatedAt = entity.UpdatedAt,
    };
}
