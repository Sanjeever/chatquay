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
    /// Provider-facing text. Text parts are concatenated and document parts
    /// are inlined with their file names so providers receive their contents.
    /// </summary>
    public string PlainText
    {
        get
        {
            var builder = new System.Text.StringBuilder();
            foreach (var part in Content)
            {
                switch (part)
                {
                    case TextContentPart text:
                        builder.Append(text.Text);
                        break;
                    case DocumentContentPart document:
                        if (builder.Length > 0)
                        {
                            builder.Append("\n\n");
                        }

                        builder.Append('[').Append(document.FileName).Append("]\n").Append(document.Text);
                        break;
                }
            }

            return builder.ToString();
        }
    }
}
