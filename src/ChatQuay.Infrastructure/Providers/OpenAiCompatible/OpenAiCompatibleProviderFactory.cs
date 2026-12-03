using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Core.Providers;
using ChatQuay.Core.Security;
using ChatQuay.Core.Validation;
using Microsoft.Extensions.Logging;

namespace ChatQuay.Infrastructure.Providers.OpenAiCompatible;

/// <summary>
/// Creates OpenAI-compatible adapters and resolves their API key from the
/// Windows credential store.
/// </summary>
public sealed class OpenAiCompatibleProviderFactory(
    IHttpClientFactory httpClientFactory,
    ISecretStore secretStore,
    ILoggerFactory loggerFactory) : ILlmProviderFactory
{
    public const string HttpClientName = "chatquay.llm";

    public string ProviderType => ProviderTypes.OpenAiCompatible;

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

        var httpClient = httpClientFactory.CreateClient(HttpClientName);
        var logger = loggerFactory.CreateLogger<OpenAiCompatibleProvider>();

        return new OpenAiCompatibleProvider(config.Id, normalizedBaseUrl, apiKey, httpClient, logger);
    }
}
