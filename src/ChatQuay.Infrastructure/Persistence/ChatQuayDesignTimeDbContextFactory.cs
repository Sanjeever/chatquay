using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Design;

namespace ChatQuay.Infrastructure.Persistence;

/// <summary>
/// Used only by the EF Core tools when creating migrations.
/// </summary>
public sealed class ChatQuayDesignTimeDbContextFactory : IDesignTimeDbContextFactory<ChatQuayDbContext>
{
    public ChatQuayDbContext CreateDbContext(string[] args)
    {
        var options = new DbContextOptionsBuilder<ChatQuayDbContext>()
            .UseSqlite("Data Source=chatquay-design.db")
            .Options;

        return new ChatQuayDbContext(options);
    }
}
