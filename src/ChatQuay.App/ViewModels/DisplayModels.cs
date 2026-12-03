using ChatQuay.Core.Models;
using CommunityToolkit.Mvvm.ComponentModel;

namespace ChatQuay.App.ViewModels;

/// <summary>
/// A message ready to be pushed into the HTML renderer.
/// </summary>
public sealed record DisplayMessage(
    string Id,
    string RoleClass,
    string RoleLabel,
    string Html,
    string Meta,
    string ReasoningHtml = "",
    string ReasoningLabel = "",
    string ToolsHtml = "",
    string ToolsLabel = "");

public sealed record DisplayDocument(IReadOnlyList<DisplayMessage> Messages);

public sealed record StreamingUpdate(string Html, string ReasoningHtml, string ToolsHtml);

public sealed record ChatMessageAction(string Action, string MessageId);

public sealed record PendingAttachment(string Name, ContentPart Part)
{
    public bool IsImage => Part is ImageContentPart;
}

public sealed partial class ConversationListItem : ObservableObject
{
    public ConversationListItem(Guid id, string title, string updatedLabel)
    {
        Id = id;
        Title = title;
        UpdatedLabel = updatedLabel;
    }

    public Guid Id { get; }

    [ObservableProperty]
    public partial string Title { get; set; }

    [ObservableProperty]
    public partial string UpdatedLabel { get; set; }
}
