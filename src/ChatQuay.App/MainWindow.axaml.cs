using Avalonia.Controls;
using ChatQuay.App.Services;

namespace ChatQuay.App;

public sealed partial class MainWindow : Window
{
    private readonly NavigationService _navigation;

    public MainWindow(NavigationService navigation)
    {
        _navigation = navigation;
        InitializeComponent();

        _navigation.NavigationRequested += OnNavigationRequested;
        Closed += (_, _) => _navigation.NavigationRequested -= OnNavigationRequested;
    }

    private void OnNavigationRequested(object? sender, string tag)
    {
        // Pages are registered when their views are ported.
    }

    private void ChatButton_Click(object? sender, Avalonia.Interactivity.RoutedEventArgs e) =>
        _navigation.Navigate("chat");

    private void SettingsButton_Click(object? sender, Avalonia.Interactivity.RoutedEventArgs e) =>
        _navigation.Navigate("settings");
}
