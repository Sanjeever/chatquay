using System.Diagnostics;
using Avalonia;
using Avalonia.Controls.ApplicationLifetimes;

namespace ChatQuay.App.Services;

public interface IRestartService
{
    void Restart();
}

/// <summary>
/// Relaunches the current executable. Used after a language change because the
/// resource culture is applied once during startup.
/// </summary>
public sealed class RestartService : IRestartService
{
    public void Restart()
    {
        var processPath = Environment.ProcessPath;
        if (string.IsNullOrEmpty(processPath))
        {
            throw new InvalidOperationException("Cannot determine the application executable path.");
        }

        Process.Start(new ProcessStartInfo(processPath)
        {
            UseShellExecute = true,
            WorkingDirectory = AppContext.BaseDirectory,
        });

        if (Application.Current?.ApplicationLifetime is IClassicDesktopStyleApplicationLifetime desktop)
        {
            desktop.Shutdown();
        }
    }
}
