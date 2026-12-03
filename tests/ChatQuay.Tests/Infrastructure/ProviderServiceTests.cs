using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Core.Providers;
using ChatQuay.Core.Security;
using ChatQuay.Infrastructure.Persistence.Repositories;

namespace ChatQuay.Tests.Infrastructure;

public sealed class ProviderServiceTests
{
    [Fact]
    public async Task SavesConfigAndSecretSeparately()
    {
        await using var database = await TestDatabase.CreateAsync();
        var secrets = new InMemorySecretStore();
        var service = new ProviderService(new ProviderRepository(database.Factory), secrets);

        var config = await service.SaveAsync(
            new ProviderDraft(
                Id: null,
                Name: "  Local  ",
                BaseUrl: "http://localhost:11434/v1/",
                DefaultModel: " llama3 ",
                Models: ["llama3", "mistral", "llama3"]),
            newApiKey: "key-123");

        Assert.Equal("Local", config.Name);
        Assert.Equal("http://localhost:11434/v1", config.BaseUrl);
        Assert.Equal("llama3", config.DefaultModel);
        Assert.Equal(["llama3", "mistral"], config.Models);
        Assert.Equal("key-123", await secrets.GetAsync(SecretKeyNames.ForProvider(config.Id)));

        var stored = Assert.Single(await service.ListAsync());
        Assert.Equal(config.Id, stored.Id);
    }

    [Fact]
    public async Task NullApiKeyKeepsExistingSecretAndEmptyApiKeyClearsIt()
    {
        await using var database = await TestDatabase.CreateAsync();
        var secrets = new InMemorySecretStore();
        var service = new ProviderService(new ProviderRepository(database.Factory), secrets);

        var draft = new ProviderDraft(null, "P", "https://example.com/v1", "m", []);
        var config = await service.SaveAsync(draft, "secret");

        await service.SaveAsync(draft with { Id = config.Id, Name = "P2" }, newApiKey: null);
        Assert.Equal("secret", await secrets.GetAsync(SecretKeyNames.ForProvider(config.Id)));

        await service.SaveAsync(draft with { Id = config.Id }, newApiKey: string.Empty);
        Assert.Null(await secrets.GetAsync(SecretKeyNames.ForProvider(config.Id)));
    }

    [Theory]
    [InlineData("", "https://example.com/v1", "m", ProviderValidationError.NameRequired)]
    [InlineData("P", "", "m", ProviderValidationError.EndpointEmpty)]
    [InlineData("P", "http://example.com/v1", "m", ProviderValidationError.EndpointInsecureHost)]
    [InlineData("P", "ftp://example.com/v1", "m", ProviderValidationError.EndpointScheme)]
    [InlineData("P", "https://user:pass@example.com/v1", "m", ProviderValidationError.EndpointCredentialsNotAllowed)]
    [InlineData("P", "https://example.com/v1?x=1", "m", ProviderValidationError.EndpointQueryNotAllowed)]
    [InlineData("P", "https://example.com/v1", " ", ProviderValidationError.DefaultModelRequired)]
    public async Task RejectsInvalidDrafts(string name, string baseUrl, string model, ProviderValidationError expected)
    {
        await using var database = await TestDatabase.CreateAsync();
        var service = new ProviderService(new ProviderRepository(database.Factory), new InMemorySecretStore());

        var exception = await Assert.ThrowsAsync<ProviderValidationException>(() =>
            service.SaveAsync(new ProviderDraft(null, name, baseUrl, model, []), null));

        Assert.Equal(expected, exception.Error);
    }

    [Fact]
    public async Task DeleteRemovesConfigAndSecret()
    {
        await using var database = await TestDatabase.CreateAsync();
        var secrets = new InMemorySecretStore();
        var service = new ProviderService(new ProviderRepository(database.Factory), secrets);

        var config = await service.SaveAsync(
            new ProviderDraft(null, "P", "https://example.com/v1", "m", []),
            "secret");

        await service.DeleteAsync(config.Id);

        Assert.Empty(await service.ListAsync());
        Assert.Null(await secrets.GetAsync(SecretKeyNames.ForProvider(config.Id)));
    }

    private sealed class InMemorySecretStore : ISecretStore
    {
        private readonly Dictionary<string, string> _values = new(StringComparer.Ordinal);

        public Task<string?> GetAsync(string key, CancellationToken cancellationToken = default) =>
            Task.FromResult(_values.GetValueOrDefault(key));

        public Task SetAsync(string key, string secret, CancellationToken cancellationToken = default)
        {
            _values[key] = secret;
            return Task.CompletedTask;
        }

        public Task DeleteAsync(string key, CancellationToken cancellationToken = default)
        {
            _values.Remove(key);
            return Task.CompletedTask;
        }
    }
}
