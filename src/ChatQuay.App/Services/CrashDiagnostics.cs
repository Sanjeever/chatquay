namespace ChatQuay.App.Services;

/// <summary>
/// Best-effort crash logging that does not depend on the DI container or the
/// asynchronous logger. It exists so a fatal UI exception leaves a trace.
/// </summary>
public static class CrashDiagnostics
{
    private static readonly object Gate = new();

    private static string CrashLogPath => Path.Combine(
        Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),
        "ChatQuay",
        "logs",
        "crash.log");

    public static void Write(Exception? exception, string context)
    {
        try
        {
            var directory = Path.GetDirectoryName(CrashLogPath);
            if (!string.IsNullOrEmpty(directory))
            {
                Directory.CreateDirectory(directory);
            }

            var entry = $"{DateTimeOffset.Now:O} {context}{Environment.NewLine}{exception}{Environment.NewLine}{Environment.NewLine}";

            lock (Gate)
            {
                File.AppendAllText(CrashLogPath, entry);
            }
        }
        catch (Exception)
        {
            // Diagnostics must never throw.
        }
    }
}
