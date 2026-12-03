namespace ChatQuay.Core.Models;

/// <summary>
/// A tool exposed to the model.
/// </summary>
public sealed record ToolDefinition(string Name, string Description, string ParametersJson);

/// <summary>
/// A fully assembled tool call emitted by a provider.
/// </summary>
public sealed record ToolCall(string Id, string Name, string ArgumentsJson);

/// <summary>
/// A tool implementation that can be invoked by the generation loop.
/// </summary>
public interface IChatTool
{
    ToolDefinition Definition { get; }

    Task<string> ExecuteAsync(string argumentsJson, CancellationToken cancellationToken = default);
}
