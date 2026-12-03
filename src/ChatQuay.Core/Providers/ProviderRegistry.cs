using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;

namespace ChatQuay.Core.Providers;

/// <summary>
/// Resolves a provider adapter from its stored provider type. Adapter
/// implementations stay independent; the registry only routes by type name.
/// </summary>
public sealed class ProviderRegistry
{
    private readonly object _gate = new();
    private readonly Dictionary<string, ILlmProviderFactory> _factories = new(StringComparer.OrdinalIgnoreCase);

    public void Register(ILlmProviderFactory factory)
    {
        ArgumentNullException.ThrowIfNull(factory);

        lock (_gate)
        {
            if (!_factories.TryAdd(factory.ProviderType, factory))
            {
                throw new InvalidOperationException($"A provider factory for type '{factory.ProviderType}' is already registered.");
            }
        }
    }

    public bool Supports(string providerType)
    {
        lock (_gate)
        {
            return _factories.ContainsKey(providerType);
        }
    }

    public Task<ILlmProvider> CreateAsync(ProviderConfig config, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(config);

        ILlmProviderFactory factory;
        lock (_gate)
        {
            if (!_factories.TryGetValue(config.ProviderType, out var found))
            {
                throw new NotSupportedException($"Provider type '{config.ProviderType}' is not registered.");
            }

            factory = found;
        }

        return factory.CreateAsync(config, cancellationToken);
    }
}
