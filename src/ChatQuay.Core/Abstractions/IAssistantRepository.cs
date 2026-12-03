using ChatQuay.Core.Models;

namespace ChatQuay.Core.Abstractions;

/// <summary>
/// Persists assistant configurations. API keys never live here.
/// </summary>
public interface IAssistantRepository
{
    Task<IReadOnlyList<Assistant>> ListAsync(CancellationToken cancellationToken = default);

    Task<Assistant?> GetAsync(Guid id, CancellationToken cancellationToken = default);

    Task SaveAsync(Assistant assistant, CancellationToken cancellationToken = default);

    Task DeleteAsync(Guid id, CancellationToken cancellationToken = default);
}
