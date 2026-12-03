using System.Text.Json;
using ChatQuay.Core.Models;

namespace ChatQuay.Core.Tools;

/// <summary>
/// Returns the current local and UTC time. It has no side effects and is safe
/// to run without user approval.
/// </summary>
public sealed class GetCurrentTimeTool : IChatTool
{
    private const string Schema = """
        {"type":"object","properties":{},"additionalProperties":false}
        """;

    public ToolDefinition Definition { get; } = new(
        "get_current_time",
        "Get the current local date and time, including the UTC offset and time zone.",
        Schema);

    public Task<string> ExecuteAsync(string argumentsJson, CancellationToken cancellationToken = default)
    {
        var now = DateTimeOffset.Now;
        var result = JsonSerializer.Serialize(new
        {
            local = now.ToString("O"),
            utc = now.ToUniversalTime().ToString("O"),
            time_zone = TimeZoneInfo.Local.Id,
            utc_offset = now.Offset.ToString(),
        });

        return Task.FromResult(result);
    }
}
