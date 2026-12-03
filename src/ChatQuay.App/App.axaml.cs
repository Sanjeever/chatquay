using System.Globalization;
using Avalonia;
using Avalonia.Controls;
using Avalonia.Controls.ApplicationLifetimes;
using Avalonia.Markup.Xaml;
using Avalonia.Styling;
using Avalonia.Threading;
using ChatQuay.App.Services;
using ChatQuay.App.ViewModels;
using ChatQuay.Core.Conversations;
using ChatQuay.Core.Generation;
using ChatQuay.Core.Models;
using ChatQuay.Core.Providers;
using ChatQuay.Infrastructure.DependencyInjection;
using ChatQuay.Infrastructure.Persistence;
using ChatQuay.Infrastructure.Providers.Anthropic;
using ChatQuay.Infrastructure.Providers.OpenAiCompatible;
using ChatQuay.Infrastructure.Storage;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Hosting;
using Microsoft.Extensions.Logging;

namespace ChatQuay.App;

public partial class App : Application
{
    private IHost? _host;
    private MainWindow? _window;

    public App()
    {
        Dispatcher.UIThread.UnhandledException += OnDispatcherUnhandledException;
        AppDomain.CurrentDomain.UnhandledException += OnAppDomainUnhandledException;
        TaskScheduler.UnobservedTaskException += OnUnobservedTaskException;
    }

    public override void Initialize() => AvaloniaXamlLoader.Load(this);

    public override void OnFrameworkInitializationCompleted()
    {
        if (ApplicationLifetime is IClassicDesktopStyleApplicationLifetime desktop)
        {
            desktop.Exit += OnApplicationExit;

            try
            {
                BuildHost();
                var services = _host!.Services;

                LocalizationProvider.Current = services.GetRequiredService<ILocalizer>();

                services.GetRequiredService<DatabaseInitializer>().InitializeAsync().GetAwaiter().GetResult();

                var settings = services.GetRequiredService<AppSettingsService>();
                settings.InitializeAsync().GetAwaiter().GetResult();
                ApplyLanguage(settings.Current.Language);
                ApplyTheme(settings.Current.Theme);
                settings.Changed += (_, updated) => ApplyTheme(updated.Theme);

                var registry = services.GetRequiredService<ProviderRegistry>();
                registry.Register(services.GetRequiredService<OpenAiCompatibleProviderFactory>());
                registry.Register(services.GetRequiredService<AnthropicProviderFactory>());

                _window = services.GetRequiredService<MainWindow>();
                desktop.MainWindow = _window;
            }
            catch (Exception ex)
            {
                TryLogFatal(ex);
                ShowStartupError(desktop);
            }
        }

        base.OnFrameworkInitializationCompleted();
    }

    private void BuildHost()
    {
        var paths = AppPaths.CreateDefault();

        var builder = Host.CreateApplicationBuilder(new HostApplicationBuilderSettings
        {
            DisableDefaults = true,
        });

        builder.Logging.ClearProviders();
        builder.Logging.SetMinimumLevel(LogLevel.Information);
        builder.Logging.AddFilter("Microsoft", LogLevel.Warning);
        builder.Logging.AddFilter("System.Net.Http", LogLevel.Warning);
        builder.Logging.AddChatQuayFileLogging(paths);

        builder.Services.AddChatQuayInfrastructure(paths);
        builder.Services.AddSingleton<ProviderRegistry>();
        builder.Services.AddSingleton<ConversationService>();
        builder.Services.AddSingleton<AssistantService>();
        builder.Services.AddSingleton<ChatGenerationService>();
        builder.Services.AddSingleton<ProviderService>();
        builder.Services.AddSingleton<AppSettingsService>();
        builder.Services.AddSingleton<ILocalizer, LocalizationService>();
        builder.Services.AddSingleton<IRestartService, RestartService>();
        builder.Services.AddSingleton<NavigationService>();
        builder.Services.AddSingleton<ChatViewModel>();
        builder.Services.AddTransient<SettingsViewModel>();
        builder.Services.AddSingleton<Views.ChatPage>();
        builder.Services.AddTransient<Views.SettingsPage>();
        builder.Services.AddTransient<MainWindow>();

        _host = builder.Build();
        _host.StartAsync().GetAwaiter().GetResult();
    }

    private void ApplyLanguage(AppLanguage language)
    {
        var culture = CultureInfo.GetCultureInfo(language.ToCultureCode());
        CultureInfo.DefaultThreadCurrentCulture = culture;
        CultureInfo.DefaultThreadCurrentUICulture = culture;
        CultureInfo.CurrentCulture = culture;
        CultureInfo.CurrentUICulture = culture;
    }

    private static void ApplyTheme(AppTheme theme) =>
        Application.Current!.RequestedThemeVariant = theme switch
        {
            AppTheme.Light => ThemeVariant.Light,
            AppTheme.Dark => ThemeVariant.Dark,
            _ => ThemeVariant.Default,
        };

    private void OnApplicationExit(object? sender, ControlledApplicationLifetimeExitEventArgs e)
    {
        var host = _host;
        _host = null;
        if (host is null)
        {
            return;
        }

        try
        {
            host.StopAsync(TimeSpan.FromSeconds(2)).GetAwaiter().GetResult();
        }
        catch (Exception)
        {
            // Shutdown should proceed even if hosted services fail to stop.
        }

        if (host is IAsyncDisposable asyncDisposable)
        {
            asyncDisposable.DisposeAsync().AsTask().GetAwaiter().GetResult();
        }
        else
        {
            host.Dispose();
        }
    }

    private void OnDispatcherUnhandledException(object? sender, DispatcherUnhandledExceptionEventArgs e)
    {
        CrashDiagnostics.Write(e.Exception, "Dispatcher.UnhandledException");
        _host?.Services.GetService<ILogger<App>>()?.LogCritical(e.Exception, "Unhandled UI exception.");
    }

    private static void OnAppDomainUnhandledException(object sender, UnhandledExceptionEventArgs e)
    {
        CrashDiagnostics.Write(e.ExceptionObject as Exception, "AppDomain.UnhandledException");
    }

    private static void OnUnobservedTaskException(object? sender, UnobservedTaskExceptionEventArgs e)
    {
        CrashDiagnostics.Write(e.Exception, "TaskScheduler.UnobservedTaskException");
        e.SetObserved();
    }

    private void TryLogFatal(Exception exception)
    {
        CrashDiagnostics.Write(exception, "Application startup failed.");
        try
        {
            _host?.Services.GetService<ILogger<App>>()?.LogCritical(exception, "Application startup failed.");
        }
        catch (Exception)
        {
            // There is nowhere left to log to.
        }
    }

    private static void ShowStartupError(IClassicDesktopStyleApplicationLifetime desktop)
    {
        var message = LocalizationProvider.Current?.Get("StartupErrorMessage");
        if (string.IsNullOrWhiteSpace(message))
        {
            message = "ChatQuay failed to start. Details were written to the application log.";
        }

        var window = new Window
        {
            Title = "ChatQuay",
            Width = 480,
            Height = 180,
            CanResize = false,
            Content = new TextBlock
            {
                Text = message,
                Margin = new Thickness(24),
                TextWrapping = Avalonia.Media.TextWrapping.Wrap,
            },
        };

        desktop.MainWindow = window;
        window.Show();
    }
}
