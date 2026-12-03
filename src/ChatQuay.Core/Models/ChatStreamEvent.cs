namespace ChatQuay.Core.Models;

/// <summary>
/// Events produced while streaming a chat completion.
/// </summary>
public abstract record ChatStreamEvent
{
    /// <summary>An incremental piece of assistant text.</summary>
    public sealed record TextDelta(string Text) : ChatStreamEvent;

    /// <summary>An incremental piece of model reasoning, when the provider exposes it.</summary>
    public sealed record ReasoningDelta(string Text) : ChatStreamEvent;

    /// <summary>A tool call that the generation loop is about to execute.</summary>
    public sealed record ToolCallStarted(ToolCall Call) : ChatStreamEvent;

    /// <summary>The result returned by a tool call.</summary>
    public sealed record ToolResultReady(ToolCall Call, string Result) : ChatStreamEvent;

    /// <summary>Updated token usage reported by the provider.</summary>
    public sealed record UsageUpdated(TokenUsage Usage) : ChatStreamEvent;

    /// <summary>The provider finished the response.</summary>
    public sealed record Completed(string? FinishReason) : ChatStreamEvent;

    /// <summary>The provider failed or returned an invalid response.</summary>
    public sealed record Failed(ChatError Error) : ChatStreamEvent;
}
