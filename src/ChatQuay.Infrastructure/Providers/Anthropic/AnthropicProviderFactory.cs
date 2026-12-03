using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Core.Providers;
using ChatQuay.Core.Security;
using ChatQuay.Core.Validation;
using Microsoft.Extensions.Logging;

namespace ChatQuay.Infrastructure.Providers.Anthropic;

/// <summary>
/// Creates Anthropic Messages adapters and resolves their API key from the
/// Windows credential store.
/// </summary>
public sealed class AnthropicProviderFactory(
    IHttpClientFactory httpClientFactory,
    ISecretStore secretStore,
    ILoggerFactory loggerFactory) : ILlmProviderFactory
{
    public string ProviderType => ProviderTypes.Anthropic;

    public async Task<ILlmProvider> CreateAsync(ProviderConfig config, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(config);

        if (!string.Equals(config.ProviderType, ProviderType, StringComparison.OrdinalIgnoreCase))
        {
            throw new NotSupportedException($"Provider type '{config.ProviderType}' is not supported by this factory.");
        }

        if (!EndpointValidator.TryValidate(config.BaseUrl, out var normalizedBaseUrl, out var endpointError))
        {
            throw new ProviderValidationException(ProviderValidationErrors.FromEndpoint(endpointError));
        }

        var apiKey = await secretStore
            .GetAsync(SecretKeyNames.ForProvider(config.Id), cancellationToken)
            .ConfigureAwait(false);

        var httpClient = httpClientFactory.CreateClient(OpenAiCompatible.OpenAiCompatibleProviderFactory.HttpClientName);
        var logger = loggerFactory.CreateLogger<AnthropicProvider>();

        return new AnthropicProvider(config.Id, normalizedBaseUrl, apiKey, httpClient, logger);
    }
}
