using System.Text.Json.Serialization;

namespace ChatQuay.Core.Models;

/// <summary>
/// A single unit of message content. The abstraction keeps room for images,
/// audio and tool payloads while the MVP only produces text and reasoning.
/// </summary>
[JsonPolymorphic(TypeDiscriminatorPropertyName = "type")]
[JsonDerivedType(typeof(TextContentPart), "text")]
[JsonDerivedType(typeof(ReasoningContentPart), "reasoning")]
[JsonDerivedType(typeof(ImageContentPart), "image")]
[JsonDerivedType(typeof(DocumentContentPart), "document")]
[JsonDerivedType(typeof(ToolCallContentPart), "tool_call")]
[JsonDerivedType(typeof(ToolResultContentPart), "tool_result")]
public abstract record ContentPart;

/// <summary>
/// Plain text content.
/// </summary>
public sealed record TextContentPart(string Text) : ContentPart;

/// <summary>
/// Model reasoning or "thinking" output, shown separately from the answer and
/// not sent back to providers as ordinary message text.
/// </summary>
public sealed record ReasoningContentPart(string Text) : ContentPart;

/// <summary>
/// An image supplied by the user, stored as a data URI so it can be replayed
/// to vision-capable providers and rendered locally.
/// </summary>
public sealed record ImageContentPart(string MediaType, string DataUri) : ContentPart;

/// <summary>
/// A text document attached to a message. The extracted text is sent to the
/// provider; the original file is not stored.
/// </summary>
public sealed record DocumentContentPart(string FileName, string MediaType, string Text) : ContentPart;

/// <summary>
/// A tool invocation requested by the model.
/// </summary>
public sealed record ToolCallContentPart(string CallId, string Name, string ArgumentsJson) : ContentPart;

/// <summary>
/// The output of a tool invocation, sent back to the model.
/// </summary>
public sealed record ToolResultContentPart(string CallId, string Name, string Content) : ContentPart;
