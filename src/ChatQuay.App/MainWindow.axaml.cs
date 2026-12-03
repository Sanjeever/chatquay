using Avalonia.Controls;
using ChatQuay.App.Services;
using ChatQuay.App.Views;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Logging;

namespace ChatQuay.App;

public sealed partial class MainWindow : Window
{
    private readonly IServiceProvider _services;
    private readonly NavigationService _navigation;
    private readonly ILogger<MainWindow> _logger;
    private string? _currentTag;
    private bool _navigating;

    public MainWindow(
        IServiceProvider services,
        NavigationService navigation,
        ILogger<MainWindow> logger)
    {
        _services = services;
        _navigation = navigation;
        _logger = logger;

        InitializeComponent();

        _navigation.NavigationRequested += OnNavigationRequested;
        Closed += (_, _) => _navigation.NavigationRequested -= OnNavigationRequested;

        Navigate("chat");
    }

    private void OnNavigationRequested(object? sender, string tag) => Navigate(tag);

    private void Navigate(string tag)
    {
        if (_currentTag == tag || _navigating)
        {
            return;
        }

        _navigating = true;
        try
        {
            Control? page = tag switch
            {
                "chat" => _services.GetRequiredService<ChatPage>(),
                "settings" => _services.GetRequiredService<SettingsPage>(),
                _ => null,
            };

            if (page is null)
            {
                return;
            }

            ContentHost.Content = page;
            _currentTag = tag;
            UpdateActiveNav(tag);
        }
        catch (Exception ex)
        {
            _logger.LogCritical(ex, "Navigation to '{Tag}' failed.", tag);
            CrashDiagnostics.Write(ex, $"Navigation to {tag}");
        }
        finally
        {
            _navigating = false;
        }
    }

    private void UpdateActiveNav(string tag)
    {
        ChatButton.Classes.Set("active", tag == "chat");
        SettingsButton.Classes.Set("active", tag == "settings");
    }

    private void ChatButton_Click(object? sender, Avalonia.Interactivity.RoutedEventArgs e) =>
        _navigation.Navigate("chat");

    private void SettingsButton_Click(object? sender, Avalonia.Interactivity.RoutedEventArgs e) =>
        _navigation.Navigate("settings");
}
