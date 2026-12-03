using ChatQuay.Core.Conversations;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Persistence.Repositories;

namespace ChatQuay.Tests.Infrastructure;

public sealed class ConversationServiceTests
{
    [Fact]
    public async Task GeneratesTitleFromFirstUserMessageOnly()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new ConversationRepository(database.Factory);
        var service = new ConversationService(repository);

        var conversation = await service.CreateAsync();
        await service.AppendUserMessageAsync(conversation, "  Hello   there, this is   a test message  ", null);

        var loaded = await service.GetAsync(conversation.Id);
        Assert.Equal("Hello there, this is a test message", loaded!.Title);

        await service.AppendUserMessageAsync(loaded, "A second message should not rename it", null);
        var reloaded = await service.GetAsync(conversation.Id);
        Assert.Equal("Hello there, this is a test message", reloaded!.Title);
    }

    [Fact]
    public async Task TruncatesLongTitles()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new ConversationRepository(database.Factory);
        var service = new ConversationService(repository);

        var conversation = await service.CreateAsync();
        var longText = string.Join(' ', Enumerable.Repeat("word", 40));
        await service.AppendUserMessageAsync(conversation, longText, null);

        var loaded = await service.GetAsync(conversation.Id);
        Assert.True(loaded!.Title.Length <= ConversationTitles.MaxLength + 1);
        Assert.EndsWith("…", loaded.Title);
    }
}
