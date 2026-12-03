using System.Globalization;
using System.Runtime.InteropServices;
using ChatQuay.App.Services;
using ChatQuay.App.ViewModels;
using ChatQuay.App.Views;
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
using Microsoft.UI.Xaml;

namespace ChatQuay.App;

public partial class App : Application
{
    private IHost? _host;
    private MainWindow? _window;

    /// <summary>
    /// The active window, used by file pickers that need a window handle.
    /// </summary>
    public static Window? CurrentWindow { get; private set; }

    public App()
    {
        InitializeComponent();
        UnhandledException += OnUnhandledException;
        AppDomain.CurrentDomain.UnhandledException += OnAppDomainUnhandledException;
        TaskScheduler.UnobservedTaskException += OnUnobservedTaskException;
    }

    protected override void OnLaunched(LaunchActivatedEventArgs args)
    {
        try
        {
            BuildHost();
            var services = _host!.Services;

            services.GetRequiredService<DatabaseInitializer>().InitializeAsync().GetAwaiter().GetResult();

            var settings = services.GetRequiredService<AppSettingsService>();
            settings.InitializeAsync().GetAwaiter().GetResult();
            ApplyLanguage(settings.Current.Language);

            var registry = services.GetRequiredService<ProviderRegistry>();
            registry.Register(services.GetRequiredService<OpenAiCompatibleProviderFactory>());
            registry.Register(services.GetRequiredService<AnthropicProviderFactory>());

            _window = services.GetRequiredService<MainWindow>();
            CurrentWindow = _window;
            _window.Closed += OnWindowClosed;
            _window.Activate();
        }
        catch (Exception ex)
        {
            TryLogFatal(ex);
            ShowStartupError();
        }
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
        builder.Services.AddSingleton<ChatPage>();
        builder.Services.AddTransient<SettingsPage>();
        builder.Services.AddTransient<MainWindow>();

        _host = builder.Build();
        _host.StartAsync().GetAwaiter().GetResult();
    }

    private void ApplyLanguage(AppLanguage language)
    {
        var cultureCode = language.ToCultureCode();

        try
        {
            Microsoft.Windows.Globalization.ApplicationLanguages.PrimaryLanguageOverride = cultureCode;
        }
        catch (Exception ex)
        {
            _host?.Services.GetService<ILogger<App>>()?.LogWarning(
                ex,
                "Failed to set the primary language override to {Language}.",
                cultureCode);
        }

        var culture = CultureInfo.GetCultureInfo(cultureCode);
        CultureInfo.DefaultThreadCurrentCulture = culture;
        CultureInfo.DefaultThreadCurrentUICulture = culture;
        CultureInfo.CurrentCulture = culture;
        CultureInfo.CurrentUICulture = culture;
    }

    private void OnWindowClosed(object sender, WindowEventArgs args)
    {
        CurrentWindow = null;
        if (_window is not null)
        {
            _window.Closed -= OnWindowClosed;
            _window = null;
        }

        // Do not block the UI thread while the window is being torn down; a
        // blocking shutdown can itself fail fast inside WinUI composition.
        var host = _host;
        _host = null;
        if (host is null)
        {
            return;
        }

        _ = Task.Run(async () =>
        {
            try
            {
                await host.StopAsync(TimeSpan.FromSeconds(2)).ConfigureAwait(false);
            }
            catch (Exception)
            {
                // Shutdown should proceed even if hosted services fail to stop.
            }
            finally
            {
                if (host is IAsyncDisposable asyncDisposable)
                {
                    await asyncDisposable.DisposeAsync().ConfigureAwait(false);
                }
                else
                {
                    host.Dispose();
                }
            }
        });
    }

    private void OnUnhandledException(object sender, Microsoft.UI.Xaml.UnhandledExceptionEventArgs e)
    {
        CrashDiagnostics.Write(e.Exception, "Application.UnhandledException");
        _host?.Services.GetService<ILogger<App>>()?.LogCritical(e.Exception, "Unhandled UI exception.");
    }

    private static void OnAppDomainUnhandledException(object sender, System.UnhandledExceptionEventArgs e)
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
        try
        {
            _host?.Services.GetService<ILogger<App>>()?.LogCritical(exception, "Application startup failed.");
        }
        catch (Exception)
        {
            // There is nowhere left to log to.
        }
    }

    private static void ShowStartupError()
    {
        string message;
        try
        {
            message = new Microsoft.Windows.ApplicationModel.Resources.ResourceLoader().GetString("StartupErrorMessage");
        }
        catch (Exception)
        {
            message = "ChatQuay failed to start. Details were written to the application log.";
        }

        if (string.IsNullOrWhiteSpace(message))
        {
            message = "ChatQuay failed to start. Details were written to the application log.";
        }

        MessageBox(IntPtr.Zero, message, "ChatQuay", 0x00000010);
    }

    [DllImport("user32.dll", CharSet = CharSet.Unicode)]
    private static extern int MessageBox(IntPtr hWnd, string text, string caption, uint type);
}
