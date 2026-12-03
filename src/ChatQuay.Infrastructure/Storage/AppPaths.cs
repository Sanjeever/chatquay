namespace ChatQuay.Infrastructure.Storage;

/// <summary>
/// Locations used by the application at runtime.
/// </summary>
public sealed class AppPaths
{
    public AppPaths(string rootDirectory, string webAssetsDirectory)
    {
        RootDirectory = rootDirectory;
        WebAssetsDirectory = webAssetsDirectory;
        DatabasePath = Path.Combine(rootDirectory, "chatquay.db");
        LogDirectory = Path.Combine(rootDirectory, "logs");
    }

    public string RootDirectory { get; }

    public string DatabasePath { get; }

    public string LogDirectory { get; }

    /// <summary>
    /// Directory containing the local HTML/CSS/JS used by the chat renderer.
    /// </summary>
    public string WebAssetsDirectory { get; }

    public static AppPaths CreateDefault() => new(
        Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "ChatQuay"),
        Path.Combine(AppContext.BaseDirectory, "Assets", "Web"));

    public void EnsureCreated()
    {
        Directory.CreateDirectory(RootDirectory);
        Directory.CreateDirectory(LogDirectory);
    }
}
