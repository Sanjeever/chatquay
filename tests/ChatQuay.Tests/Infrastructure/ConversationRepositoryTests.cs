using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Persistence.Repositories;

namespace ChatQuay.Tests.Infrastructure;

public sealed class ConversationRepositoryTests
{
    [Fact]
    public async Task PersistsMessagesInOrderWithUsage()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new ConversationRepository(database.Factory);

        var conversation = await repository.CreateAsync();
        var user = await repository.AppendMessageAsync(
            conversation.Id,
            MessageRole.User,
            [new TextContentPart("Hello")],
            modelId: null,
            usage: null);
        var assistant = await repository.AppendMessageAsync(
            conversation.Id,
            MessageRole.Assistant,
            [new TextContentPart("Hi there")],
            "test-model",
            new TokenUsage(4, 6, 10));

        var loaded = await repository.GetAsync(conversation.Id);

        Assert.NotNull(loaded);
        Assert.Equal(2, loaded!.Messages.Count);
        Assert.Equal(user.Id, loaded.Messages[0].Id);
        Assert.Equal(MessageRole.User, loaded.Messages[0].Role);
        Assert.Equal("Hello", loaded.Messages[0].Text);
        Assert.Equal("test-model", loaded.Messages[1].ModelId);
        Assert.Equal(10, loaded.Messages[1].Usage!.TotalTokens);
        Assert.Equal("Hi there", loaded.Messages[1].Text);
    }

    [Fact]
    public async Task ListsConversationsByMostRecentActivity()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new ConversationRepository(database.Factory);

        var older = await repository.CreateAsync();
        await Task.Delay(20);
        var newer = await repository.CreateAsync();
        await repository.AppendMessageAsync(
            older.Id,
            MessageRole.User,
            [new TextContentPart("bump")],
            null,
            null);

        var conversations = await repository.ListAsync();

        Assert.Equal(2, conversations.Count);
        Assert.Equal(older.Id, conversations[0].Id);
        Assert.Equal(newer.Id, conversations[1].Id);
    }

    [Fact]
    public async Task RenamesConversationAndUpdatesMessage()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new ConversationRepository(database.Factory);

        var conversation = await repository.CreateAsync();
        var message = await repository.AppendMessageAsync(
            conversation.Id,
            MessageRole.Assistant,
            [new TextContentPart("partial")],
            "m",
            null);

        await repository.UpdateTitleAsync(conversation.Id, "Renamed");
        await repository.UpdateMessageAsync(message.Id, [new TextContentPart("complete")], new TokenUsage(1, 2, 3));

        var loaded = await repository.GetAsync(conversation.Id);

        Assert.Equal("Renamed", loaded!.Title);
        Assert.Equal("complete", loaded.Messages[0].Text);
        Assert.Equal(3, loaded.Messages[0].Usage!.TotalTokens);
    }

    [Fact]
    public async Task DeleteRemovesConversationAndMessages()
    {
        await using var database = await TestDatabase.CreateAsync();
        var repository = new ConversationRepository(database.Factory);

        var conversation = await repository.CreateAsync();
        await repository.AppendMessageAsync(conversation.Id, MessageRole.User, [new TextContentPart("x")], null, null);

        await repository.DeleteAsync(conversation.Id);

        Assert.Null(await repository.GetAsync(conversation.Id));

        await using var db = database.Factory.CreateDbContext();
        Assert.Equal(0, db.Messages.Count());
    }
}
