using ChatQuay.Core.Models;

namespace ChatQuay.Core.Abstractions;

/// <summary>
/// Persistence for provider configurations. API keys are stored separately.
/// </summary>
public interface IProviderRepository
{
    Task<IReadOnlyList<ProviderConfig>> ListAsync(CancellationToken cancellationToken = default);

    Task<ProviderConfig?> GetAsync(string id, CancellationToken cancellationToken = default);

    Task SaveAsync(ProviderConfig config, CancellationToken cancellationToken = default);

    Task DeleteAsync(string id, CancellationToken cancellationToken = default);
}
