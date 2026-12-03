using System.Net;
using System.Net.Sockets;
using System.Text;

namespace ChatQuay.App.Services;

/// <summary>
/// Serves the local chat renderer assets to the web view over a loopback-only
/// HTTP endpoint. A real origin keeps the page CSP ('self') and the web
/// engines' local file restrictions out of the picture on both Windows and
/// macOS. Only GET requests for files inside the assets directory are served.
/// </summary>
internal sealed class ChatAssetServer : IAsyncDisposable
{
    private static readonly IReadOnlyDictionary<string, string> ContentTypes =
        new Dictionary<string, string>(StringComparer.OrdinalIgnoreCase)
        {
            [".html"] = "text/html; charset=utf-8",
            [".css"] = "text/css; charset=utf-8",
            [".js"] = "text/javascript; charset=utf-8",
            [".json"] = "application/json; charset=utf-8",
            [".woff2"] = "font/woff2",
            [".woff"] = "font/woff",
            [".ttf"] = "font/ttf",
            [".png"] = "image/png",
            [".jpg"] = "image/jpeg",
            [".jpeg"] = "image/jpeg",
            [".gif"] = "image/gif",
            [".svg"] = "image/svg+xml",
            [".webp"] = "image/webp",
            [".ico"] = "image/x-icon",
        };

    private readonly string _rootDirectory;
    private readonly TcpListener _listener;
    private readonly CancellationTokenSource _cancellation = new();
    private readonly Task _acceptLoop;

    private ChatAssetServer(string rootDirectory, TcpListener listener)
    {
        _rootDirectory = Path.GetFullPath(rootDirectory);
        _listener = listener;
        var endpoint = (IPEndPoint)listener.LocalEndpoint;
        BaseUri = new Uri($"http://127.0.0.1:{endpoint.Port}/");
        _acceptLoop = Task.Run(AcceptLoopAsync);
    }

    public Uri BaseUri { get; }

    public static ChatAssetServer Start(string rootDirectory)
    {
        if (!Directory.Exists(rootDirectory))
        {
            throw new DirectoryNotFoundException(
                $"Chat renderer assets were not found at '{rootDirectory}'.");
        }

        var listener = new TcpListener(IPAddress.Loopback, 0);
        listener.Start();
        return new ChatAssetServer(rootDirectory, listener);
    }

    public bool IsLocal(Uri uri) =>
        uri.Scheme == BaseUri.Scheme &&
        string.Equals(uri.Host, BaseUri.Host, StringComparison.OrdinalIgnoreCase) &&
        uri.Port == BaseUri.Port;

    public async ValueTask DisposeAsync()
    {
        _cancellation.Cancel();
        _listener.Stop();

        try
        {
            await _acceptLoop.ConfigureAwait(false);
        }
        catch (Exception)
        {
            // The accept loop ends when the listener stops.
        }

        _cancellation.Dispose();
    }

    private async Task AcceptLoopAsync()
    {
        while (!_cancellation.IsCancellationRequested)
        {
            TcpClient client;
            try
            {
                client = await _listener.AcceptTcpClientAsync(_cancellation.Token).ConfigureAwait(false);
            }
            catch (OperationCanceledException)
            {
                return;
            }
            catch (ObjectDisposedException)
            {
                return;
            }
            catch (SocketException)
            {
                return;
            }

            _ = Task.Run(() => HandleRequestAsync(client, _cancellation.Token));
        }
    }

    private async Task HandleRequestAsync(TcpClient client, CancellationToken cancellationToken)
    {
        using (client)
        {
            try
            {
                client.NoDelay = true;
                await using var stream = client.GetStream();
                using var reader = new StreamReader(stream, Encoding.UTF8, false, 1024, leaveOpen: true);

                var requestLine = await reader.ReadLineAsync(cancellationToken).ConfigureAwait(false);
                if (string.IsNullOrWhiteSpace(requestLine))
                {
                    return;
                }

                for (var i = 0; i < 64; i++)
                {
                    var headerLine = await reader.ReadLineAsync(cancellationToken).ConfigureAwait(false);
                    if (string.IsNullOrEmpty(headerLine))
                    {
                        break;
                    }
                }

                var parts = requestLine.Split(' ', 3, StringSplitOptions.RemoveEmptyEntries);
                if (parts.Length < 2)
                {
                    await WriteStatusAsync(stream, "400 Bad Request", cancellationToken).ConfigureAwait(false);
                    return;
                }

                if (!string.Equals(parts[0], "GET", StringComparison.Ordinal))
                {
                    await WriteStatusAsync(stream, "405 Method Not Allowed", cancellationToken).ConfigureAwait(false);
                    return;
                }

                var target = parts[1];
                var queryIndex = target.IndexOf('?');
                if (queryIndex >= 0)
                {
                    target = target[..queryIndex];
                }

                var relative = Uri.UnescapeDataString(target).TrimStart('/');
                if (relative.Length == 0)
                {
                    relative = "chat.html";
                }

                if (relative.Contains('\0'))
                {
                    await WriteStatusAsync(stream, "400 Bad Request", cancellationToken).ConfigureAwait(false);
                    return;
                }

                var fullPath = Path.GetFullPath(Path.Combine(_rootDirectory, relative));
                var withinRoot = Path.GetRelativePath(_rootDirectory, fullPath);
                if (withinRoot.StartsWith("..", StringComparison.Ordinal) ||
                    Path.IsPathRooted(withinRoot) ||
                    !File.Exists(fullPath))
                {
                    await WriteStatusAsync(stream, "404 Not Found", cancellationToken).ConfigureAwait(false);
                    return;
                }

                var body = await File.ReadAllBytesAsync(fullPath, cancellationToken).ConfigureAwait(false);
                var contentType = ContentTypes.GetValueOrDefault(
                    Path.GetExtension(fullPath),
                    "application/octet-stream");

                var header =
                    "HTTP/1.1 200 OK\r\n" +
                    $"Content-Type: {contentType}\r\n" +
                    $"Content-Length: {body.Length}\r\n" +
                    "Cache-Control: no-store\r\n" +
                    "X-Content-Type-Options: nosniff\r\n" +
                    "Connection: close\r\n\r\n";

                await stream.WriteAsync(Encoding.ASCII.GetBytes(header), cancellationToken).ConfigureAwait(false);
                await stream.WriteAsync(body, cancellationToken).ConfigureAwait(false);
                await stream.FlushAsync(cancellationToken).ConfigureAwait(false);
            }
            catch (OperationCanceledException)
            {
                // The application is shutting down.
            }
            catch (IOException)
            {
                // The web view closed the connection.
            }
            catch (Exception)
            {
                // A single failed request must not stop the listener.
            }
        }
    }

    private static Task WriteStatusAsync(
        Stream stream,
        string status,
        CancellationToken cancellationToken)
    {
        var body = Encoding.ASCII.GetBytes(status + "\n");
        var header =
            $"HTTP/1.1 {status}\r\n" +
            "Content-Type: text/plain; charset=ascii\r\n" +
            $"Content-Length: {body.Length}\r\n" +
            "Cache-Control: no-store\r\n" +
            "Connection: close\r\n\r\n";

        return WriteAsync();

        async Task WriteAsync()
        {
            await stream.WriteAsync(Encoding.ASCII.GetBytes(header), cancellationToken).ConfigureAwait(false);
            await stream.WriteAsync(body, cancellationToken).ConfigureAwait(false);
            await stream.FlushAsync(cancellationToken).ConfigureAwait(false);
        }
    }
}
