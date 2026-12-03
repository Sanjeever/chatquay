using System.Text.Json.Serialization;

namespace ChatQuay.Core.Models;

/// <summary>
/// A single unit of message content. The abstraction keeps room for images,
/// audio and tool payloads while the MVP only produces text parts.
/// </summary>
[JsonPolymorphic(TypeDiscriminatorPropertyName = "type")]
[JsonDerivedType(typeof(TextContentPart), "text")]
public abstract record ContentPart;

/// <summary>
/// Plain text content.
/// </summary>
public sealed record TextContentPart(string Text) : ContentPart;
