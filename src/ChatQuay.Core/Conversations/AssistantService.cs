using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;

namespace ChatQuay.Core.Conversations;

public enum AssistantValidationError
{
    NameRequired = 0,
    TemperatureOutOfRange,
    TopPOutOfRange,
    MaxOutputTokensOutOfRange,
    ContextTokenLimitOutOfRange,
}

public sealed class AssistantValidationException(AssistantValidationError error)
    : Exception($"Assistant validation failed: {error}.")
{
    public AssistantValidationError Error { get; } = error;
}

/// <summary>
/// Assistant management use cases. The default assistant is created lazily so
/// a fresh database always has something for the chat page to select.
/// </summary>
public sealed class AssistantService(IAssistantRepository repository)
{
    public Task<IReadOnlyList<Assistant>> ListAsync(CancellationToken cancellationToken = default) =>
        repository.ListAsync(cancellationToken);

    public Task<Assistant?> GetAsync(Guid id, CancellationToken cancellationToken = default) =>
        repository.GetAsync(id, cancellationToken);

    public async Task<Assistant> SaveAsync(AssistantDraft draft, CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(draft);

        var name = draft.Name.Trim();
        if (name.Length == 0)
        {
            throw new AssistantValidationException(AssistantValidationError.NameRequired);
        }

        if (draft.Temperature is < 0 or > 2)
        {
            throw new AssistantValidationException(AssistantValidationError.TemperatureOutOfRange);
        }

        if (draft.TopP is < 0 or > 1)
        {
            throw new AssistantValidationException(AssistantValidationError.TopPOutOfRange);
        }

        if (draft.MaxOutputTokens is <= 0)
        {
            throw new AssistantValidationException(AssistantValidationError.MaxOutputTokensOutOfRange);
        }

        if (draft.ContextTokenLimit is <= 0)
        {
            throw new AssistantValidationException(AssistantValidationError.ContextTokenLimitOutOfRange);
        }

        var existing = Guid.TryParse(draft.Id, out var id)
            ? await repository.GetAsync(id, cancellationToken).ConfigureAwait(false)
            : null;

        var now = DateTimeOffset.UtcNow;
        var assistant = new Assistant(
            existing?.Id ?? Guid.NewGuid(),
            name,
            draft.SystemPrompt.Trim(),
            string.IsNullOrWhiteSpace(draft.ProviderId) ? null : draft.ProviderId.Trim(),
            string.IsNullOrWhiteSpace(draft.Model) ? null : draft.Model.Trim(),
            draft.Temperature,
            draft.TopP,
            draft.MaxOutputTokens,
            existing?.CreatedAt ?? now,
            now)
        {
            ContextTokenLimit = draft.ContextTokenLimit,
        };

        await repository.SaveAsync(assistant, cancellationToken).ConfigureAwait(false);
        return assistant;
    }

    public Task DeleteAsync(Guid id, CancellationToken cancellationToken = default) =>
        repository.DeleteAsync(id, cancellationToken);

    /// <summary>
    /// Returns the first assistant, creating <paramref name="defaultName"/> when
    /// the database has none yet.
    /// </summary>
    public async Task<Assistant> EnsureDefaultAsync(
        string defaultName,
        CancellationToken cancellationToken = default)
    {
        var assistants = await repository.ListAsync(cancellationToken).ConfigureAwait(false);
        if (assistants.Count > 0)
        {
            return assistants[0];
        }

        var now = DateTimeOffset.UtcNow;
        var assistant = new Assistant(
            Guid.NewGuid(),
            defaultName,
            string.Empty,
            null,
            null,
            null,
            null,
            null,
            now,
            now);

        await repository.SaveAsync(assistant, cancellationToken).ConfigureAwait(false);
        return assistant;
    }
}
