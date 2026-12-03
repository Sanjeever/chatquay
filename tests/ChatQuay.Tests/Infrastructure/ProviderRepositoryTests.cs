using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Persistence.Repositories;

namespace ChatQuay.Tests.Infrastructure;

public sealed class ProviderRepositoryTests
{
    [Fact]
    public async Task SavesListsUpdatesAndDeletesProviders()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new ProviderRepository(database.Factory);
        var now = DateTimeOffset.UtcNow;

        var config = new ProviderConfig
        {
            Id = "p1",
            Name = "Local",
            ProviderType = ProviderTypes.OpenAiCompatible,
            BaseUrl = "http://localhost:11434/v1",
            DefaultModel = "llama3",
            Models = ["llama3", "mistral"],
            CreatedAt = now,
            UpdatedAt = now,
        };

        await repository.SaveAsync(config);

        var loaded = await repository.GetAsync("p1");
        Assert.NotNull(loaded);
        Assert.Equal("Local", loaded!.Name);
        Assert.Equal(["llama3", "mistral"], loaded.Models);

        var updated = config with { Name = "Local 2", DefaultModel = "mistral" };
        await repository.SaveAsync(updated);

        var list = await repository.ListAsync();
        Assert.Single(list);
        Assert.Equal("Local 2", list[0].Name);
        Assert.Equal("mistral", list[0].DefaultModel);

        await repository.DeleteAsync("p1");
        Assert.Empty(await repository.ListAsync());
    }
}
