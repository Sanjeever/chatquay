namespace ChatQuay.Core.Models;

/// <summary>
/// A provider-facing chat message. It carries only what a provider needs to
/// serialize a request, independent from persistence metadata.
/// </summary>
public sealed record ChatMessage(MessageRole Role, IReadOnlyList<ContentPart> Content)
{
    public static ChatMessage Text(MessageRole role, string text) =>
        new(role, [new TextContentPart(text)]);

    /// <summary>
    /// Concatenated text parts. Non-text parts are ignored for now.
    /// </summary>
    public string PlainText => string.Concat(Content.OfType<TextContentPart>().Select(part => part.Text));
}
