using System.Runtime.CompilerServices;
using System.Text;

namespace ChatQuay.Infrastructure.Providers.Sse;

/// <summary>
/// A single dispatched Server-Sent Events message.
/// </summary>
public sealed record SseServerEvent(string? EventType, string Data);

/// <summary>
/// Minimal, spec-following SSE reader. It supports multi-line data fields,
/// comments, event types and dispatch on blank lines.
/// </summary>
public static class SseParser
{
    public static async IAsyncEnumerable<SseServerEvent> ParseAsync(
        TextReader reader,
        [EnumeratorCancellation] CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(reader);

        var data = new StringBuilder();
        string? eventType = null;
        var hasData = false;

        while (true)
        {
            var line = await reader.ReadLineAsync(cancellationToken).ConfigureAwait(false);

            if (line is null)
            {
                if (hasData)
                {
                    yield return new SseServerEvent(eventType, data.ToString());
                }

                yield break;
            }

            if (line.Length == 0)
            {
                if (hasData)
                {
                    yield return new SseServerEvent(eventType, data.ToString());
                }

                data.Clear();
                eventType = null;
                hasData = false;
                continue;
            }

            if (line[0] == ':')
            {
                continue;
            }

            var colon = line.IndexOf(':');
            string field;
            string value;

            if (colon < 0)
            {
                field = line;
                value = string.Empty;
            }
            else
            {
                field = line[..colon];
                value = line[(colon + 1)..];
                if (value.StartsWith(' '))
                {
                    value = value[1..];
                }
            }

            switch (field)
            {
                case "data":
                    if (hasData)
                    {
                        data.Append('\n');
                    }

                    data.Append(value);
                    hasData = true;
                    break;

                case "event":
                    eventType = value;
                    break;

                default:
                    // "id", "retry" and unknown fields are not needed for chat streaming.
                    break;
            }
        }
    }
}
