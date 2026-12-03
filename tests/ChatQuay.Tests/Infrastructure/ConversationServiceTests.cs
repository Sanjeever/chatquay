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
    public async Task UpdatingUserMessageRemovesFollowingMessages()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new ConversationRepository(database.Factory);
        var service = new ConversationService(repository);

        var conversation = await service.CreateAsync();
        var user = await service.AppendUserMessageAsync(conversation, "original", null);
        await service.AppendAssistantMessageAsync(conversation.Id, "reply", "m", null);
        await service.AppendUserMessageAsync(conversation, "next", null);

        await service.UpdateUserMessageAsync(conversation.Id, user.Id, "edited");

        var loaded = await service.GetAsync(conversation.Id);
        Assert.Single(loaded!.Messages);
        Assert.Equal("edited", loaded.Messages[0].Text);
    }

    [Fact]
    public async Task PersistsUserMessageAttachments()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new ConversationRepository(database.Factory);
        var service = new ConversationService(repository);

        var conversation = await service.CreateAsync();
        await service.AppendUserMessageAsync(
            conversation,
            "see image",
            [new ImageContentPart("image/png", "data:image/png;base64,AAAA")],
            "m");

        var loaded = await service.GetAsync(conversation.Id);

        Assert.Single(loaded!.Messages);
        Assert.Contains(loaded.Messages[0].Content, part => part is ImageContentPart);
        Assert.Equal("see image", loaded.Messages[0].Text);
    }

    [Fact]
    public async Task PersistsAssistantToolMetadataForDisplay()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new ConversationRepository(database.Factory);
        var service = new ConversationService(repository);

        var conversation = await service.CreateAsync();
        await service.AppendAssistantMessageAsync(
            conversation.Id,
            "answer",
            null,
            [
                new ToolCallContentPart("call_1", "get_current_time", "{}"),
                new ToolResultContentPart("call_1", "get_current_time", "{\"utc\":\"now\"}"),
            ],
            "m",
            null);

        var loaded = await service.GetAsync(conversation.Id);

        Assert.Single(loaded!.Messages);
        Assert.Contains(loaded.Messages[0].Content, part => part is ToolCallContentPart);
        Assert.Contains(loaded.Messages[0].Content, part => part is ToolResultContentPart);
        Assert.Equal("answer", loaded.Messages[0].Text);
    }

    [Fact]
    public async Task EditingUserMessagePreservesAttachments()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new ConversationRepository(database.Factory);
        var service = new ConversationService(repository);

        var conversation = await service.CreateAsync();
        var image = new ImageContentPart("image/png", "data:image/png;base64,AAAA");
        var user = await service.AppendUserMessageAsync(conversation, "see", [image], "m");

        await service.UpdateUserMessageAsync(conversation.Id, user.Id, "edited", [image]);

        var loaded = await service.GetAsync(conversation.Id);
        Assert.Single(loaded!.Messages);
        Assert.Equal("edited", loaded.Messages[0].Text);
        Assert.Contains(loaded.Messages[0].Content, part => part is ImageContentPart);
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
