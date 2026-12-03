using ChatQuay.App.Services;
using ChatQuay.App.Views;
using ChatQuay.Core.Models;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Logging;
using Microsoft.UI;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Media;
using Windows.UI;

namespace ChatQuay.App;

public sealed partial class MainWindow : Window
{
    private readonly IServiceProvider _services;
    private readonly AppSettingsService _settings;
    private readonly ILocalizer _localizer;
    private readonly NavigationService _navigation;
    private readonly ILogger<MainWindow> _logger;
    private string? _currentTag;
    private bool _navigating;

    public MainWindow(
        IServiceProvider services,
        AppSettingsService settings,
        ILocalizer localizer,
        NavigationService navigation,
        ILogger<MainWindow> logger)
    {
        _services = services;
        _settings = settings;
        _localizer = localizer;
        _navigation = navigation;
        _logger = logger;

        InitializeComponent();

        Title = localizer.Get("AppTitle");
        SystemBackdrop = new MicaBackdrop();
        ExtendsContentIntoTitleBar = true;
        SetTitleBar(AppTitleBar);

        ApplyTheme(settings.Current.Theme);
        settings.Changed += OnSettingsChanged;
        _navigation.NavigationRequested += OnNavigationRequested;
        RootGrid.ActualThemeChanged += (_, _) => UpdateCaptionButtons();

        Nav.SelectedItem = ChatNavItem;
        Navigate("chat");
    }

    private void OnSettingsChanged(object? sender, AppSettings settings) => ApplyTheme(settings.Theme);

    private void OnNavigationRequested(object? sender, string tag)
    {
        Nav.SelectedItem = tag == "settings" ? SettingsNavItem : ChatNavItem;
    }

    private void ApplyTheme(AppTheme theme)
    {
        RootGrid.RequestedTheme = theme switch
        {
            AppTheme.Light => ElementTheme.Light,
            AppTheme.Dark => ElementTheme.Dark,
            _ => ElementTheme.Default,
        };

        DispatcherQueue.TryEnqueue(UpdateCaptionButtons);
    }

    private void UpdateCaptionButtons()
    {
        var titleBar = AppWindow.TitleBar;
        var isDark = RootGrid.ActualTheme == ElementTheme.Dark;

        titleBar.ButtonBackgroundColor = Colors.Transparent;
        titleBar.ButtonInactiveBackgroundColor = Colors.Transparent;
        titleBar.ButtonForegroundColor = isDark ? Colors.White : Colors.Black;
        titleBar.ButtonHoverForegroundColor = isDark ? Colors.White : Colors.Black;
        titleBar.ButtonPressedForegroundColor = isDark ? Colors.White : Colors.Black;
        titleBar.ButtonInactiveForegroundColor = isDark
            ? Color.FromArgb(255, 160, 160, 160)
            : Color.FromArgb(255, 90, 90, 90);
        titleBar.ButtonHoverBackgroundColor = isDark
            ? Color.FromArgb(30, 255, 255, 255)
            : Color.FromArgb(20, 0, 0, 0);
        titleBar.ButtonPressedBackgroundColor = isDark
            ? Color.FromArgb(50, 255, 255, 255)
            : Color.FromArgb(35, 0, 0, 0);
    }

    private void Nav_SelectionChanged(NavigationView sender, NavigationViewSelectionChangedEventArgs args)
    {
        if (args.SelectedItem is NavigationViewItem { Tag: string tag })
        {
            Navigate(tag);
        }
    }

    private void Navigate(string tag)
    {
        if (_currentTag == tag || _navigating)
        {
            return;
        }

        _navigating = true;
        try
        {
            var page = tag switch
            {
                "settings" => _services.GetRequiredService<SettingsPage>(),
                _ => (object)_services.GetRequiredService<ChatPage>(),
            };

            ContentFrame.Content = page;
            _currentTag = tag;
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
}
