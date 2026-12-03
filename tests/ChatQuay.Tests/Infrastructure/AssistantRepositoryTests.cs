using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Persistence.Repositories;

namespace ChatQuay.Tests.Infrastructure;

public sealed class AssistantRepositoryTests
{
    [Fact]
    public async Task SavesListsAndDeletesAssistants()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new AssistantRepository(database.Factory);
        var now = DateTimeOffset.UtcNow;
        var assistant = new Assistant(
            Guid.NewGuid(),
            "Researcher",
            "Cite sources.",
            "p1",
            "m1",
            0.3,
            0.9,
            2048,
            now,
            now)
        {
            ContextTokenLimit = 64000,
        };

        await repository.SaveAsync(assistant);

        var loaded = await repository.GetAsync(assistant.Id);
        var list = await repository.ListAsync();

        Assert.NotNull(loaded);
        Assert.Equal("Researcher", loaded!.Name);
        Assert.Equal("Cite sources.", loaded.SystemPrompt);
        Assert.Equal(0.3, loaded.Temperature);
        Assert.Equal(0.9, loaded.TopP);
        Assert.Equal(2048, loaded.MaxOutputTokens);
        Assert.Equal(64000, loaded.ContextTokenLimit);
        Assert.Single(list);

        await repository.DeleteAsync(assistant.Id);
        Assert.Null(await repository.GetAsync(assistant.Id));
    }
}
