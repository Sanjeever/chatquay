using ChatQuay.Infrastructure.Providers.Sse;

namespace ChatQuay.Tests.Infrastructure;

public sealed class SseParserTests
{
    private static async Task<List<SseServerEvent>> ParseAsync(string input)
    {
        var results = new List<SseServerEvent>();
        await foreach (var item in SseParser.ParseAsync(new StringReader(input)))
        {
            results.Add(item);
        }

        return results;
    }

    [Fact]
    public async Task ParsesEventsSeparatedByBlankLines()
    {
        var events = await ParseAsync("data: one\n\ndata: two\n\n");

        Assert.Equal(2, events.Count);
        Assert.Equal("one", events[0].Data);
        Assert.Equal("two", events[1].Data);
    }

    [Fact]
    public async Task JoinsMultiLineDataWithNewlines()
    {
        var events = await ParseAsync("data: first\ndata: second\n\n");

        Assert.Single(events);
        Assert.Equal("first\nsecond", events[0].Data);
    }

    [Fact]
    public async Task IgnoresCommentsAndRetryFields()
    {
        var events = await ParseAsync(": keep-alive\nretry: 1000\ndata: payload\n\n");

        Assert.Single(events);
        Assert.Equal("payload", events[0].Data);
    }

    [Fact]
    public async Task CapturesEventType()
    {
        var events = await ParseAsync("event: message\ndata: payload\n\n");

        Assert.Single(events);
        Assert.Equal("message", events[0].EventType);
    }

    [Fact]
    public async Task HandlesCarriageReturnLineFeed()
    {
        var events = await ParseAsync("data: one\r\n\r\ndata: two\r\n\r\n");

        Assert.Equal(2, events.Count);
        Assert.Equal("one", events[0].Data);
        Assert.Equal("two", events[1].Data);
    }

    [Fact]
    public async Task FlushesPendingDataAtEndOfStream()
    {
        var events = await ParseAsync("data: tail");

        Assert.Single(events);
        Assert.Equal("tail", events[0].Data);
    }

    [Fact]
    public async Task DropsEventWithoutData()
    {
        var events = await ParseAsync("event: ping\n\n");

        Assert.Empty(events);
    }
}
