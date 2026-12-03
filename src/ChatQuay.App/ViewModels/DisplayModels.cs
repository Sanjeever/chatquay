using CommunityToolkit.Mvvm.ComponentModel;

namespace ChatQuay.App.ViewModels;

/// <summary>
/// A message ready to be pushed into the HTML renderer.
/// </summary>
public sealed record DisplayMessage(string Id, string RoleClass, string RoleLabel, string Html, string Meta);

public sealed record DisplayDocument(IReadOnlyList<DisplayMessage> Messages);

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
