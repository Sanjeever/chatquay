using ChatQuay.Infrastructure.Persistence;
using Microsoft.Data.Sqlite;
using Microsoft.EntityFrameworkCore;

namespace ChatQuay.Tests.Infrastructure;

internal sealed class TestDatabase : IAsyncDisposable
{
    private readonly SqliteConnection _connection;

    private TestDatabase(SqliteConnection connection, IDbContextFactory<ChatQuayDbContext> factory)
    {
        _connection = connection;
        Factory = factory;
    }

    public IDbContextFactory<ChatQuayDbContext> Factory { get; }

    public static async Task<TestDatabase> CreateAsync()
    {
        var connection = new SqliteConnection("Data Source=:memory:");
        await connection.OpenAsync();

        var options = new DbContextOptionsBuilder<ChatQuayDbContext>()
            .UseSqlite(connection)
            .Options;

        var factory = new TestDbContextFactory(options);
        await using (var db = factory.CreateDbContext())
        {
            await db.Database.MigrateAsync();
        }

        return new TestDatabase(connection, factory);
    }

    public async ValueTask DisposeAsync() => await _connection.DisposeAsync();

    private sealed class TestDbContextFactory(DbContextOptions<ChatQuayDbContext> options)
        : IDbContextFactory<ChatQuayDbContext>
    {
        public ChatQuayDbContext CreateDbContext() => new(options);

        public Task<ChatQuayDbContext> CreateDbContextAsync(CancellationToken cancellationToken = default) =>
            Task.FromResult(CreateDbContext());
    }
}
