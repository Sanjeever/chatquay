using System.Text.Json.Serialization;

namespace ChatQuay.Core.Models;

/// <summary>
/// A single unit of message content. The abstraction keeps room for images,
/// audio and tool payloads while the MVP only produces text and reasoning.
/// </summary>
[JsonPolymorphic(TypeDiscriminatorPropertyName = "type")]
[JsonDerivedType(typeof(TextContentPart), "text")]
[JsonDerivedType(typeof(ReasoningContentPart), "reasoning")]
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
