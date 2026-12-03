using System.Globalization;
using System.Text;
using System.Text.Json;
using System.Threading.Channels;
using Microsoft.Extensions.Logging;

namespace ChatQuay.Infrastructure.Logging;

/// <summary>
/// Writes structured JSON-lines logs to a daily file without blocking callers.
/// Logging is best effort: an I/O failure must never bring the application down.
/// </summary>
public sealed class FileLoggerProvider : ILoggerProvider
{
    private readonly Channel<LogEntry> _channel;
    private readonly Task _writerTask;
    private readonly string _directory;
    private readonly LogLevel _minimumLevel;
    private int _disposed;

    public FileLoggerProvider(string directory, LogLevel minimumLevel = LogLevel.Information)
    {
        ArgumentException.ThrowIfNullOrWhiteSpace(directory);

        _directory = directory;
        _minimumLevel = minimumLevel;
        Directory.CreateDirectory(directory);

        _channel = Channel.CreateBounded<LogEntry>(new BoundedChannelOptions(4096)
        {
            FullMode = BoundedChannelFullMode.DropOldest,
            SingleReader = true,
            SingleWriter = false,
        });

        _writerTask = Task.Run(WriteLoopAsync);
    }

    public ILogger CreateLogger(string categoryName) => new FileLogger(this, categoryName);

    internal bool IsEnabled(LogLevel level) =>
        level != LogLevel.None &&
        level >= _minimumLevel &&
        Volatile.Read(ref _disposed) == 0;

    internal void Enqueue(LogEntry entry) => _channel.Writer.TryWrite(entry);

    public void Dispose()
    {
        if (Interlocked.Exchange(ref _disposed, 1) != 0)
        {
            return;
        }

        _channel.Writer.TryComplete();

        try
        {
            _writerTask.Wait(TimeSpan.FromSeconds(3));
        }
        catch (AggregateException)
        {
            // A failure while writing logs must not block shutdown.
        }
    }

    private async Task WriteLoopAsync()
    {
        StreamWriter? writer = null;
        string? currentFileName = null;
        var jsonOptions = new JsonSerializerOptions { WriteIndented = false };

        try
        {
            await foreach (var entry in _channel.Reader.ReadAllAsync().ConfigureAwait(false))
            {
                var fileName = $"chatquay-{entry.Timestamp:yyyyMMdd}.log";
                if (!string.Equals(currentFileName, fileName, StringComparison.OrdinalIgnoreCase))
                {
                    if (writer is not null)
                    {
                        await writer.DisposeAsync().ConfigureAwait(false);
                    }

                    var path = Path.Combine(_directory, fileName);
                    var stream = new FileStream(path, FileMode.Append, FileAccess.Write, FileShare.ReadWrite);
                    writer = new StreamWriter(stream, new UTF8Encoding(encoderShouldEmitUTF8Identifier: false));
                    currentFileName = fileName;
                }

                if (writer is null)
                {
                    continue;
                }

                var payload = new
                {
                    timestamp = entry.Timestamp.ToString("O", CultureInfo.InvariantCulture),
                    level = entry.Level.ToString(),
                    category = entry.Category,
                    message = entry.Message,
                    exception = entry.Exception?.ToString(),
                };

                await writer.WriteLineAsync(JsonSerializer.Serialize(payload, jsonOptions)).ConfigureAwait(false);
                await writer.FlushAsync().ConfigureAwait(false);
            }
        }
        catch (Exception ex) when (ex is IOException or UnauthorizedAccessException)
        {
            // No logging sink is available to report this failure.
        }
        finally
        {
            if (writer is not null)
            {
                try
                {
                    await writer.FlushAsync().ConfigureAwait(false);
                }
                catch (IOException)
                {
                }

                await writer.DisposeAsync().ConfigureAwait(false);
            }
        }
    }
}

internal sealed record LogEntry(
    DateTimeOffset Timestamp,
    LogLevel Level,
    string Category,
    string Message,
    Exception? Exception);

internal sealed class FileLogger(FileLoggerProvider provider, string category) : ILogger
{
    public IDisposable? BeginScope<TState>(TState state) where TState : notnull => null;

    public bool IsEnabled(LogLevel logLevel) => provider.IsEnabled(logLevel);

    public void Log<TState>(
        LogLevel logLevel,
        EventId eventId,
        TState state,
        Exception? exception,
        Func<TState, Exception?, string> formatter)
    {
        if (!IsEnabled(logLevel))
        {
            return;
        }

        provider.Enqueue(new LogEntry(
            DateTimeOffset.Now,
            logLevel,
            category,
            formatter(state, exception),
            exception));
    }
}
