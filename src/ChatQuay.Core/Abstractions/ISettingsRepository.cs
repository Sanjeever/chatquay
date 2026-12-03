using ChatQuay.Core.Models;

namespace ChatQuay.Core.Abstractions;

/// <summary>
/// Persistence for application settings.
/// </summary>
public interface ISettingsRepository
{
    Task<AppSettings> LoadAsync(CancellationToken cancellationToken = default);

    Task SaveAsync(AppSettings settings, CancellationToken cancellationToken = default);
}
