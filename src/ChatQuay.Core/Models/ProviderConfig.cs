namespace ChatQuay.Core.Models;

/// <summary>
/// Supported provider adapter types.
/// </summary>
public static class ProviderTypes
{
    public const string OpenAiCompatible = "openai-compatible";

    public const string Anthropic = "anthropic";
}

/// <summary>
/// Stored provider configuration. Secrets are never part of this model.
/// </summary>
public sealed record ProviderConfig
{
    public required string Id { get; init; }

    public required string Name { get; init; }

    public required string ProviderType { get; init; }

    public required string BaseUrl { get; init; }

    public required string DefaultModel { get; init; }

    public IReadOnlyList<string> Models { get; init; } = [];

    public DateTimeOffset CreatedAt { get; init; }

    public DateTimeOffset UpdatedAt { get; init; }

    /// <summary>
    /// Models shown in the UI, always including the default model.
    /// </summary>
    public IReadOnlyList<string> EffectiveModels
    {
        get
        {
            if (Models.Count == 0)
            {
                return [DefaultModel];
            }

            return Models.Contains(DefaultModel, StringComparer.OrdinalIgnoreCase)
                ? Models
                : [DefaultModel, .. Models];
        }
    }
}

/// <summary>
/// Editable provider fields submitted from the UI.
/// </summary>
public sealed record ProviderDraft(
    string? Id,
    string Name,
    string BaseUrl,
    string DefaultModel,
    IReadOnlyList<string> Models,
    string ProviderType = ProviderTypes.OpenAiCompatible);
