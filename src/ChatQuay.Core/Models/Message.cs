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
    /// Concatenated text parts. Non-text parts are ignored for now.
    /// </summary>
    public string Text => string.Concat(Content.OfType<TextContentPart>().Select(part => part.Text));

    public ChatMessage ToChatMessage() => new(Role, Content);
}
