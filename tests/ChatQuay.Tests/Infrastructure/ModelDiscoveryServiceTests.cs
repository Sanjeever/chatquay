using System.Net;
using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Infrastructure.Providers;
using Microsoft.Extensions.Logging.Abstractions;

namespace ChatQuay.Tests.Infrastructure;

public sealed class ModelDiscoveryServiceTests
{
    [Fact]
    public async Task FetchesSortsAndDeduplicatesModels()
    {
        const string body = "{\"data\":[{\"id\":\"b\"},{\"id\":\"a\"},{\"id\":\"A\"}]}";
        var handler = new MockHttpMessageHandler((_, _) => Task.FromResult(new HttpResponseMessage(HttpStatusCode.OK)
        {
            Content = new StringContent(body),
        }));

        var service = new ModelDiscoveryService(
            new FakeHttpClientFactory(new HttpClient(handler)),
            new FakeSecretStore("secret"),
            NullLogger<ModelDiscoveryService>.Instance);

        var models = await service.ListModelsAsync(Provider(ProviderTypes.OpenAiCompatible));

        Assert.Equal(["a", "b"], models);
        Assert.Equal("https://example.com/v1/models", handler.LastRequest!.RequestUri!.ToString());
        Assert.Equal("Bearer", handler.LastRequest.Headers.Authorization!.Scheme);
        Assert.Equal("secret", handler.LastRequest.Headers.Authorization.Parameter);
    }

    [Fact]
    public async Task UsesApiKeyHeaderForAnthropic()
    {
        var handler = new MockHttpMessageHandler((_, _) => Task.FromResult(new HttpResponseMessage(HttpStatusCode.OK)
        {
            Content = new StringContent("{\"data\":[{\"id\":\"claude\"}]}"),
        }));

        var service = new ModelDiscoveryService(
            new FakeHttpClientFactory(new HttpClient(handler)),
            new FakeSecretStore("secret"),
            NullLogger<ModelDiscoveryService>.Instance);

        var models = await service.ListModelsAsync(Provider(ProviderTypes.Anthropic));

        Assert.Equal(["claude"], models);
        Assert.Equal("secret", handler.LastRequest!.Headers.GetValues("x-api-key").Single());
        Assert.Null(handler.LastRequest.Headers.Authorization);
    }

    private static ProviderConfig Provider(string type) => new()
    {
        Id = "p1",
        Name = "Test",
        ProviderType = type,
        BaseUrl = "https://example.com/v1",
        DefaultModel = "m",
        CreatedAt = DateTimeOffset.UtcNow,
        UpdatedAt = DateTimeOffset.UtcNow,
    };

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
}
