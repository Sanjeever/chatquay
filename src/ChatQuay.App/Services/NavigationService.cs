namespace ChatQuay.App.Services;

/// <summary>
/// Lets pages ask the shell to navigate without holding a reference to the window.
/// </summary>
public sealed class NavigationService
{
    public event EventHandler<string>? NavigationRequested;

    public void Navigate(string tag) => NavigationRequested?.Invoke(this, tag);
}
