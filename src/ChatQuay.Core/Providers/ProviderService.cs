using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using ChatQuay.Core.Security;
using ChatQuay.Core.Validation;

namespace ChatQuay.Core.Providers;

public enum ProviderValidationError
{
    NameRequired = 0,
    EndpointEmpty,
    EndpointInvalid,
    EndpointScheme,
    EndpointInsecureHost,
    EndpointCredentialsNotAllowed,
    EndpointQueryNotAllowed,
    DefaultModelRequired,
}

public sealed class ProviderValidationException(ProviderValidationError error)
    : Exception($"Provider validation failed: {error}.")
{
    public ProviderValidationError Error { get; } = error;
}

/// <summary>
/// Provider management use cases. Validates configuration and keeps API keys
/// in the platform secret store, never in SQLite.
/// </summary>
public sealed class ProviderService(IProviderRepository repository, ISecretStore secretStore)
{
    public Task<IReadOnlyList<ProviderConfig>> ListAsync(CancellationToken cancellationToken = default) =>
        repository.ListAsync(cancellationToken);

    public Task<ProviderConfig?> GetAsync(string id, CancellationToken cancellationToken = default) =>
        repository.GetAsync(id, cancellationToken);

    public async Task<ProviderConfig> SaveAsync(
        ProviderDraft draft,
        string? newApiKey,
        CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(draft);

        var name = draft.Name.Trim();
        if (name.Length == 0)
        {
            throw new ProviderValidationException(ProviderValidationError.NameRequired);
        }

        if (!EndpointValidator.TryValidate(draft.BaseUrl, out var baseUrl, out var endpointError))
        {
            throw new ProviderValidationException(ProviderValidationErrors.FromEndpoint(endpointError));
        }

        var defaultModel = draft.DefaultModel.Trim();
        if (defaultModel.Length == 0)
        {
            throw new ProviderValidationException(ProviderValidationError.DefaultModelRequired);
        }

        var models = draft.Models
            .Select(model => model.Trim())
            .Where(model => model.Length > 0)
            .Distinct(StringComparer.OrdinalIgnoreCase)
            .ToList();

        if (models.Count > 0 && !models.Contains(defaultModel, StringComparer.OrdinalIgnoreCase))
        {
            models.Insert(0, defaultModel);
        }

        var existing = string.IsNullOrWhiteSpace(draft.Id)
            ? null
            : await repository.GetAsync(draft.Id, cancellationToken).ConfigureAwait(false);

        var now = DateTimeOffset.UtcNow;
        var config = new ProviderConfig
        {
            Id = existing?.Id ?? Guid.NewGuid().ToString("N"),
            Name = name,
            ProviderType = string.IsNullOrWhiteSpace(draft.ProviderType)
                ? ProviderTypes.OpenAiCompatible
                : draft.ProviderType,
            BaseUrl = baseUrl,
            DefaultModel = defaultModel,
            Models = models,
            CreatedAt = existing?.CreatedAt ?? now,
            UpdatedAt = now,
        };

        await repository.SaveAsync(config, cancellationToken).ConfigureAwait(false);

        if (newApiKey is not null)
        {
            var secretKey = SecretKeyNames.ForProvider(config.Id);
            if (newApiKey.Length == 0)
            {
                await secretStore.DeleteAsync(secretKey, cancellationToken).ConfigureAwait(false);
            }
            else
            {
                await secretStore.SetAsync(secretKey, newApiKey, cancellationToken).ConfigureAwait(false);
            }
        }

        return config;
    }

    public async Task DeleteAsync(string id, CancellationToken cancellationToken = default)
    {
        await repository.DeleteAsync(id, cancellationToken).ConfigureAwait(false);
        await secretStore.DeleteAsync(SecretKeyNames.ForProvider(id), cancellationToken).ConfigureAwait(false);
    }
}
