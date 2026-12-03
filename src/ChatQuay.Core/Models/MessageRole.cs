namespace ChatQuay.Core.Models;

/// <summary>
/// The author of a chat message.
/// </summary>
public enum MessageRole
{
    System = 0,
    User = 1,
    Assistant = 2,
    Tool = 3,
}
