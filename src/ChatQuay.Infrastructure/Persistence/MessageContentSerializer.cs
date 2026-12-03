using System.Text.Json;
using ChatQuay.Core.Models;

namespace ChatQuay.Infrastructure.Persistence;

internal static class MessageContentSerializer
{
    private static readonly JsonSerializerOptions Options = new();

    public static string Serialize(IReadOnlyList<ContentPart> content) =>
        JsonSerializer.Serialize(content, Options);

    public static IReadOnlyList<ContentPart> Deserialize(string json)
    {
        if (string.IsNullOrWhiteSpace(json))
        {
            return [];
        }

        return JsonSerializer.Deserialize<List<ContentPart>>(json, Options) ?? [];
    }
}
