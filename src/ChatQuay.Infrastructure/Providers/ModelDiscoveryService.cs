using System.Net.Http.Headers;
using System.Text.Json;
using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Core.Security;
using ChatQuay.Core.Validation;
using ChatQuay.Core.Providers;
using ChatQuay.Infrastructure.Providers.OpenAiCompatible;
using Microsoft.Extensions.Logging;

namespace ChatQuay.Infrastructure.Providers;

/// <summary>
/// Fetches the model list from a provider's <c>/models</c> endpoint.
/// </summary>
public sealed class ModelDiscoveryService(
    IHttpClientFactory httpClientFactory,
    ISecretStore secretStore,
    ILogger<ModelDiscoveryService> logger)
{
    private static readonly MediaTypeWithQualityHeaderValue JsonAccept = new("application/json");

    public async Task<IReadOnlyList<string>> ListModelsAsync(
        ProviderConfig provider,
        CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(provider);

        if (!EndpointValidator.TryValidate(provider.BaseUrl, out var baseUrl, out var endpointError))
        {
            throw new ProviderValidationException(ProviderValidationErrors.FromEndpoint(endpointError));
        }

        var apiKey = await secretStore
            .GetAsync(SecretKeyNames.ForProvider(provider.Id), cancellationToken)
            .ConfigureAwait(false);

        var httpClient = httpClientFactory.CreateClient(OpenAiCompatibleProviderFactory.HttpClientName);
        using var request = new HttpRequestMessage(HttpMethod.Get, BuildModelsUrl(baseUrl));
        request.Headers.Accept.Add(JsonAccept);

        if (string.Equals(provider.ProviderType, ProviderTypes.Anthropic, StringComparison.OrdinalIgnoreCase))
        {
            request.Headers.TryAddWithoutValidation("anthropic-version", "2023-06-01");
            if (!string.IsNullOrEmpty(apiKey))
            {
                request.Headers.TryAddWithoutValidation("x-api-key", apiKey);
            }
        }
        else if (!string.IsNullOrEmpty(apiKey))
        {
            request.Headers.Authorization = new AuthenticationHeaderValue("Bearer", apiKey);
        }

        using var timeout = CancellationTokenSource.CreateLinkedTokenSource(cancellationToken);
        timeout.CancelAfter(TimeSpan.FromSeconds(30));

        using var response = await httpClient
            .SendAsync(request, HttpCompletionOption.ResponseHeadersRead, timeout.Token)
            .ConfigureAwait(false);

        if (!response.IsSuccessStatusCode)
        {
            logger.LogWarning(
                "Model discovery for provider {ProviderId} returned HTTP {StatusCode}.",
                provider.Id,
                (int)response.StatusCode);
            throw new InvalidOperationException(
                $"Model discovery returned HTTP {(int)response.StatusCode}.");
        }

        await using var stream = await response.Content.ReadAsStreamAsync(cancellationToken).ConfigureAwait(false);
        using var document = await JsonDocument.ParseAsync(stream, cancellationToken: cancellationToken).ConfigureAwait(false);

        var models = new List<string>();
        if (document.RootElement.ValueKind == JsonValueKind.Object &&
            document.RootElement.TryGetProperty("data", out var data) &&
            data.ValueKind == JsonValueKind.Array)
        {
            foreach (var item in data.EnumerateArray())
            {
                if (item.ValueKind == JsonValueKind.Object &&
                    item.TryGetProperty("id", out var id) &&
                    id.ValueKind == JsonValueKind.String &&
                    !string.IsNullOrWhiteSpace(id.GetString()))
                {
                    models.Add(id.GetString()!);
                }
            }
        }

        return models
            .Distinct(StringComparer.OrdinalIgnoreCase)
            .OrderBy(model => model, StringComparer.OrdinalIgnoreCase)
            .ToList();
    }

    private static string BuildModelsUrl(string baseUrl)
    {
        var trimmed = baseUrl.TrimEnd('/');
        return trimmed.EndsWith("/models", StringComparison.OrdinalIgnoreCase)
            ? trimmed
            : string.Concat(trimmed, "/models");
    }
}
