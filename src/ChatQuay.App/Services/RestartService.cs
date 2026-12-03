using System.Diagnostics;
using Microsoft.UI.Xaml;

namespace ChatQuay.App.Services;

public interface IRestartService
{
    void Restart();
}

/// <summary>
/// Relaunches the current executable. Used after a language change because
/// WinUI does not reliably re-localize already loaded XAML at runtime.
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

        Process.Start(new ProcessStartInfo(processPath) { UseShellExecute = true });
        Application.Current.Exit();
    }
}
