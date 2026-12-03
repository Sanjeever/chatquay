using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Logging;

namespace ChatQuay.Infrastructure.Persistence;

/// <summary>
/// Creates the database and applies pending schema migrations.
/// </summary>
public sealed class DatabaseInitializer(
    IDbContextFactory<ChatQuayDbContext> contextFactory,
    ILogger<DatabaseInitializer> logger)
{
    public async Task InitializeAsync(CancellationToken cancellationToken = default)
    {
        await using var db = await contextFactory.CreateDbContextAsync(cancellationToken).ConfigureAwait(false);
        logger.LogInformation("Applying database migrations.");
        await db.Database.MigrateAsync(cancellationToken).ConfigureAwait(false);
    }
}
