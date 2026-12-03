using System.Net.Http.Headers;
using System.Text;
using System.Text.Json;
using System.Text.Json.Serialization;
using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Core.Security;
using ChatQuay.Infrastructure.Providers.OpenAiCompatible;
using Microsoft.Extensions.Logging;

namespace ChatQuay.Infrastructure.Tools;

/// <summary>
/// Searches the web through a user-configured Tavily or Brave account.
/// The API key is read from the platform secret store on every call.
/// </summary>
public sealed class WebSearchTool(
    IHttpClientFactory httpClientFactory,
    ISecretStore secretStore,
    ISettingsRepository settingsRepository,
    ILogger<WebSearchTool> logger) : IChatTool
{
    private const int MaxResults = 5;
    private const int MaxSnippetLength = 1000;

    private static readonly MediaTypeWithQualityHeaderValue JsonAccept = new("application/json");

    private const string Schema = """
        {"type":"object","properties":{"query":{"type":"string","description":"The search query."}},"required":["query"],"additionalProperties":false}
        """;

    public ToolDefinition Definition { get; } = new(
        "web_search",
        "Search the web for current information. Returns titles, URLs and snippets.",
        Schema);

    public async Task<string> ExecuteAsync(string argumentsJson, CancellationToken cancellationToken = default)
    {
        var query = ReadQuery(argumentsJson);
        if (string.IsNullOrWhiteSpace(query))
        {
            return Error("A non-empty query is required.");
        }

        var settings = await settingsRepository.LoadAsync(cancellationToken).ConfigureAwait(false);
        var provider = settings.WebSearchProvider;
        if (!WebSearchProviders.IsSupported(provider))
        {
            return Error("Web search is not configured. Select a search provider in Settings.");
        }

        var apiKey = await secretStore
            .GetAsync(SecretKeyNames.ForWebSearch(provider!), cancellationToken)
            .ConfigureAwait(false);

        if (string.IsNullOrWhiteSpace(apiKey))
        {
            return Error("The web search API key is missing. Add it in Settings.");
        }

        try
        {
            return provider == WebSearchProviders.Tavily
                ? await SearchTavilyAsync(query, apiKey, cancellationToken).ConfigureAwait(false)
                : await SearchBraveAsync(query, apiKey, cancellationToken).ConfigureAwait(false);
        }
        catch (OperationCanceledException) when (cancellationToken.IsCancellationRequested)
        {
            throw;
        }
        catch (Exception ex)
        {
            logger.LogWarning(ex, "Web search through {Provider} failed.", provider);
            return Error("The web search request failed.");
        }
    }

    private async Task<string> SearchTavilyAsync(
        string query,
        string apiKey,
        CancellationToken cancellationToken)
    {
        var payload = JsonSerializer.Serialize(new
        {
            api_key = apiKey,
            query,
            max_results = MaxResults,
            include_answer = false,
        });

        using var request = new HttpRequestMessage(HttpMethod.Post, "https://api.tavily.com/search")
        {
            Content = new StringContent(payload, Encoding.UTF8, "application/json"),
        };
        request.Headers.Accept.Add(JsonAccept);

        using var document = await SendAsync(request, cancellationToken).ConfigureAwait(false);
        var results = new List<SearchResult>();
        if (document.RootElement.TryGetProperty("results", out var items) &&
            items.ValueKind == JsonValueKind.Array)
        {
            foreach (var item in items.EnumerateArray())
            {
                results.Add(new SearchResult(
                    ReadString(item, "title"),
                    ReadString(item, "url"),
                    Truncate(ReadString(item, "content"))));
            }
        }

        return JsonSerializer.Serialize(new { provider = "tavily", query, results });
    }

    private async Task<string> SearchBraveAsync(
        string query,
        string apiKey,
        CancellationToken cancellationToken)
    {
        var url = $"https://api.search.brave.com/res/v1/web/search?q={Uri.EscapeDataString(query)}&count={MaxResults}";
        using var request = new HttpRequestMessage(HttpMethod.Get, url);
        request.Headers.Accept.Add(JsonAccept);
        request.Headers.TryAddWithoutValidation("X-Subscription-Token", apiKey);

        using var document = await SendAsync(request, cancellationToken).ConfigureAwait(false);
        var results = new List<SearchResult>();
        if (document.RootElement.TryGetProperty("web", out var web) &&
            web.TryGetProperty("results", out var items) &&
            items.ValueKind == JsonValueKind.Array)
        {
            foreach (var item in items.EnumerateArray())
            {
                results.Add(new SearchResult(
                    ReadString(item, "title"),
                    ReadString(item, "url"),
                    Truncate(ReadString(item, "description"))));
            }
        }

        return JsonSerializer.Serialize(new { provider = "brave", query, results });
    }

    private async Task<JsonDocument> SendAsync(
        HttpRequestMessage request,
        CancellationToken cancellationToken)
    {
        var client = httpClientFactory.CreateClient(OpenAiCompatibleProviderFactory.HttpClientName);
        using var timeout = CancellationTokenSource.CreateLinkedTokenSource(cancellationToken);
        timeout.CancelAfter(TimeSpan.FromSeconds(30));

        using var response = await client
            .SendAsync(request, HttpCompletionOption.ResponseHeadersRead, timeout.Token)
            .ConfigureAwait(false);

        if (!response.IsSuccessStatusCode)
        {
            logger.LogWarning(
                "Web search returned HTTP {StatusCode}.",
                (int)response.StatusCode);
            throw new HttpRequestException($"Web search returned HTTP {(int)response.StatusCode}.");
        }

        await using var stream = await response.Content.ReadAsStreamAsync(cancellationToken).ConfigureAwait(false);
        return await JsonDocument.ParseAsync(stream, cancellationToken: cancellationToken).ConfigureAwait(false);
    }

    private static string? ReadQuery(string argumentsJson)
    {
        try
        {
            using var document = JsonDocument.Parse(
                string.IsNullOrWhiteSpace(argumentsJson) ? "{}" : argumentsJson);
            return document.RootElement.ValueKind == JsonValueKind.Object &&
                   document.RootElement.TryGetProperty("query", out var query) &&
                   query.ValueKind == JsonValueKind.String
                ? query.GetString()
                : null;
        }
        catch (JsonException)
        {
            return null;
        }
    }

    private static string ReadString(JsonElement element, string property) =>
        element.TryGetProperty(property, out var value) && value.ValueKind == JsonValueKind.String
            ? value.GetString() ?? string.Empty
            : string.Empty;

    private static string Truncate(string value) =>
        value.Length <= MaxSnippetLength ? value : value[..MaxSnippetLength];

    private static string Error(string message) => JsonSerializer.Serialize(new { error = message });

    private sealed record SearchResult(
        [property: JsonPropertyName("title")] string Title,
        [property: JsonPropertyName("url")] string Url,
        [property: JsonPropertyName("snippet")] string Snippet);
}
