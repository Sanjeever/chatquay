namespace ChatQuay.Core.Models;

/// <summary>
/// A persisted message in a conversation.
/// </summary>
public sealed record Message(
    Guid Id,
    MessageRole Role,
    IReadOnlyList<ContentPart> Content,
    DateTimeOffset CreatedAt,
    string? ModelId = null,
    TokenUsage? Usage = null)
{
    /// <summary>
    /// Concatenated text parts. Reasoning parts are kept separate.
    /// </summary>
    public string Text => string.Concat(Content.OfType<TextContentPart>().Select(part => part.Text));

    /// <summary>
    /// Concatenated reasoning parts, if the model exposed any.
    /// </summary>
    public string Reasoning => string.Concat(Content.OfType<ReasoningContentPart>().Select(part => part.Text));

    public ChatMessage ToChatMessage(bool includeToolParts = true)
    {
        if (includeToolParts)
        {
            return new ChatMessage(Role, Content);
        }

        return new ChatMessage(
            Role,
            Content.Where(part => part is not (ToolCallContentPart or ToolResultContentPart)).ToList());
    }
}
