using System.Net;
using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Tools;
using Microsoft.Extensions.Logging.Abstractions;

namespace ChatQuay.Tests.Infrastructure;

public sealed class WebSearchToolTests
{
    [Fact]
    public async Task CallsTavilyAndFormatsResults()
    {
        const string body =
            "{\"results\":[{\"title\":\"Example\",\"url\":\"https://example.com\",\"content\":\"snippet\"}]}";
        var handler = new MockHttpMessageHandler((_, _) => Task.FromResult(new HttpResponseMessage(HttpStatusCode.OK)
        {
            Content = new StringContent(body),
        }));

        var tool = new WebSearchTool(
            new FakeHttpClientFactory(new HttpClient(handler)),
            new FakeSecretStore("secret"),
            new FakeSettingsRepository(new AppSettings { WebSearchProvider = WebSearchProviders.Tavily }),
            NullLogger<WebSearchTool>.Instance);

        var result = await tool.ExecuteAsync("{\"query\":\"test query\"}");

        Assert.Contains("\"provider\":\"tavily\"", result);
        Assert.Contains("\"title\":\"Example\"", result);
        Assert.Contains("https://example.com", result);
        Assert.Equal("https://api.tavily.com/search", handler.LastRequest!.RequestUri!.ToString());
        Assert.Contains("test query", handler.LastRequestBody);
    }

    [Fact]
    public async Task ReturnsErrorWhenNoKeyIsStored()
    {
        var handler = new MockHttpMessageHandler((_, _) =>
            Task.FromResult(new HttpResponseMessage(HttpStatusCode.OK)));
        var tool = new WebSearchTool(
            new FakeHttpClientFactory(new HttpClient(handler)),
            new FakeSecretStore(null),
            new FakeSettingsRepository(new AppSettings { WebSearchProvider = WebSearchProviders.Tavily }),
            NullLogger<WebSearchTool>.Instance);

        var result = await tool.ExecuteAsync("{\"query\":\"test\"}");

        Assert.Contains("error", result);
        Assert.Equal(0, handler.CallCount);
    }

    private sealed class FakeHttpClientFactory(HttpClient client) : IHttpClientFactory
    {
        public HttpClient CreateClient(string name) => client;
    }

    private sealed class FakeSecretStore(string? secret) : ISecretStore
    {
        public Task<string?> GetAsync(string key, CancellationToken cancellationToken = default) =>
            Task.FromResult(secret);

        public Task SetAsync(string key, string value, CancellationToken cancellationToken = default) =>
            Task.CompletedTask;

        public Task DeleteAsync(string key, CancellationToken cancellationToken = default) =>
            Task.CompletedTask;
    }

    private sealed class FakeSettingsRepository(AppSettings settings) : ISettingsRepository
    {
        public Task<AppSettings> LoadAsync(CancellationToken cancellationToken = default) =>
            Task.FromResult(settings);

        public Task SaveAsync(AppSettings settings, CancellationToken cancellationToken = default) =>
            Task.CompletedTask;
    }
}
