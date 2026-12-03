using System.Text.Json;
using System.Text.RegularExpressions;
using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Models;
using Microsoft.Extensions.Logging;
using ModelContextProtocol.Client;
using ModelContextProtocol.Protocol;

namespace ChatQuay.Infrastructure.Tools;

/// <summary>
/// Connects to one locally configured MCP stdio server and exposes its tools
/// to the generation loop. The connection is refreshed when the settings
/// signature changes.
/// </summary>
public sealed partial class McpToolService : IAsyncDisposable
{
    private readonly ISettingsRepository _settingsRepository;
    private readonly ILoggerFactory _loggerFactory;
    private readonly ILogger<McpToolService> _logger;
    private readonly SemaphoreSlim _gate = new(1, 1);

    private McpClient? _client;
    private IReadOnlyList<IChatTool> _tools = [];
    private string? _signature;

    public McpToolService(
        ISettingsRepository settingsRepository,
        ILoggerFactory loggerFactory,
        ILogger<McpToolService> logger)
    {
        _settingsRepository = settingsRepository;
        _loggerFactory = loggerFactory;
        _logger = logger;
    }

    public IReadOnlyList<IChatTool> Tools => _tools;

    public async Task RefreshAsync(CancellationToken cancellationToken = default)
    {
        await _gate.WaitAsync(cancellationToken).ConfigureAwait(false);
        try
        {
            var settings = await _settingsRepository.LoadAsync(cancellationToken).ConfigureAwait(false);
            var command = settings.McpCommand?.Trim();
            var arguments = settings.McpArguments.ToList();
            var signature = settings.McpEnabled
                ? string.Join('\n', [command ?? string.Empty, .. arguments])
                : string.Empty;

            if (string.Equals(signature, _signature, StringComparison.Ordinal))
            {
                return;
            }

            _signature = signature;
            await DisposeClientAsync().ConfigureAwait(false);

            if (!settings.McpEnabled || string.IsNullOrWhiteSpace(command))
            {
                _tools = [];
                return;
            }

            McpClient? client = null;

            try
            {
                var transport = new StdioClientTransport(
                    new StdioClientTransportOptions
                    {
                        Name = "ChatQuay MCP",
                        Command = command,
                        Arguments = arguments,
                        ShutdownTimeout = TimeSpan.FromSeconds(2),
                    },
                    _loggerFactory);

                client = await McpClient
                    .CreateAsync(transport, new McpClientOptions(), _loggerFactory, cancellationToken)
                    .ConfigureAwait(false);

                var tools = await client
                    .ListToolsAsync(cancellationToken: cancellationToken)
                    .ConfigureAwait(false);

                _client = client;
                _tools = tools
                    .Select(tool => (IChatTool)new McpChatTool(tool, ExposedName(tool.Name), _logger))
                    .ToList();

                _logger.LogInformation(
                    "Connected MCP server {Command} with {ToolCount} tools.",
                    command,
                    _tools.Count);
            }
            catch (Exception ex)
            {
                _logger.LogError(ex, "Failed to connect MCP server {Command}.", command);
                _tools = [];

                if (client is not null)
                {
                    await client.DisposeAsync().ConfigureAwait(false);
                }
            }
        }
        finally
        {
            _gate.Release();
        }
    }

    public async ValueTask DisposeAsync()
    {
        await _gate.WaitAsync().ConfigureAwait(false);
        try
        {
            await DisposeClientAsync().ConfigureAwait(false);
        }
        finally
        {
            _gate.Release();
            _gate.Dispose();
        }
    }

    private async Task DisposeClientAsync()
    {
        if (_client is null)
        {
            return;
        }

        try
        {
            await _client.DisposeAsync().ConfigureAwait(false);
        }
        catch (Exception ex)
        {
            _logger.LogWarning(ex, "Failed to dispose the MCP client.");
        }
        finally
        {
            _client = null;
        }
    }

    private static string ExposedName(string name) =>
        "mcp__" + InvalidToolNameCharacters().Replace(name, "_");

    [GeneratedRegex("[^A-Za-z0-9_-]")]
    private static partial Regex InvalidToolNameCharacters();

    private sealed class McpChatTool(
        McpClientTool tool,
        string exposedName,
        ILogger logger) : IChatTool
    {
        public ToolDefinition Definition { get; } = new(
            exposedName,
            tool.Description ?? string.Empty,
            tool.JsonSchema.GetRawText());

        public async Task<string> ExecuteAsync(
            string argumentsJson,
            CancellationToken cancellationToken = default)
        {
            Dictionary<string, object?> arguments;
            try
            {
                arguments = JsonSerializer.Deserialize<Dictionary<string, object?>>(
                    string.IsNullOrWhiteSpace(argumentsJson) ? "{}" : argumentsJson) ?? [];
            }
            catch (JsonException)
            {
                return Error("Invalid tool arguments.");
            }

            try
            {
                var result = await tool
                    .CallAsync(arguments, cancellationToken: cancellationToken)
                    .ConfigureAwait(false);

                return Format(result);
            }
            catch (OperationCanceledException) when (cancellationToken.IsCancellationRequested)
            {
                throw;
            }
            catch (Exception ex)
            {
                logger.LogWarning(ex, "MCP tool {ToolName} failed.", tool.Name);
                return Error(ex.Message);
            }
        }

        private static string Format(CallToolResult result)
        {
            var parts = new List<string>();
            foreach (var block in result.Content)
            {
                parts.Add(block is TextContentBlock text ? text.Text : $"[{block.Type}]");
            }

            if (result.StructuredContent is { } structured)
            {
                parts.Add(structured.GetRawText());
            }

            var content = string.Join("\n", parts);
            if (result.IsError == true)
            {
                content = string.Concat("Error: ", content);
            }

            const int maxLength = 32_000;
            return content.Length <= maxLength ? content : content[..maxLength];
        }

        private static string Error(string message) => JsonSerializer.Serialize(new { error = message });
    }
}
