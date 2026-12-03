using ChatQuay.Core.Conversations;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Persistence.Repositories;

namespace ChatQuay.Tests.Infrastructure;

public sealed class AssistantServiceTests
{
    [Fact]
    public async Task CreatesDefaultAssistantOnlyWhenNoneExist()
    {
        await using var database = await TestDatabase.CreateAsync();
        var service = new AssistantService(new AssistantRepository(database.Factory));

        var assistant = await service.EnsureDefaultAsync("Default");
        var again = await service.EnsureDefaultAsync("Other");

        Assert.Equal("Default", assistant.Name);
        Assert.Equal(assistant.Id, again.Id);
        Assert.Single(await service.ListAsync());
    }

    [Fact]
    public async Task SavesAndUpdatesAssistantPreservingCreatedAt()
    {
        await using var database = await TestDatabase.CreateAsync();
        var service = new AssistantService(new AssistantRepository(database.Factory));

        var created = await service.SaveAsync(new AssistantDraft(
            null,
            "Writer",
            "Be creative.",
            "p1",
            "m1",
            0.9,
            0.95,
            4096));

        var updated = await service.SaveAsync(new AssistantDraft(
            created.Id.ToString(),
            "Editor",
            "Be precise.",
            "p2",
            "m2",
            0.2,
            0.5,
            1024));

        var loaded = await service.GetAsync(created.Id);

        Assert.Equal(created.Id, updated.Id);
        Assert.Equal(created.CreatedAt, updated.CreatedAt);
        Assert.NotNull(loaded);
        Assert.Equal("Editor", loaded!.Name);
        Assert.Equal("Be precise.", loaded.SystemPrompt);
        Assert.Equal("p2", loaded.ProviderId);
        Assert.Equal(0.2, loaded.Temperature);
    }

    [Theory]
    [InlineData("", null, null, null)]
    [InlineData("Name", -0.1, null, null)]
    [InlineData("Name", 2.1, null, null)]
    [InlineData("Name", null, -0.1, null)]
    [InlineData("Name", null, 1.1, null)]
    [InlineData("Name", null, null, 0)]
    public async Task RejectsInvalidFields(
        string name,
        double? temperature,
        double? topP,
        int? maxOutputTokens)
    {
        await using var database = await TestDatabase.CreateAsync();
        var service = new AssistantService(new AssistantRepository(database.Factory));

        await Assert.ThrowsAsync<AssistantValidationException>(() =>
            service.SaveAsync(new AssistantDraft(
                null,
                name,
                "",
                null,
                null,
                temperature,
                topP,
                maxOutputTokens)));
    }
}
