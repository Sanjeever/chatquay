using System.Runtime.CompilerServices;
using System.Text;
using System.Text.Json;
using ChatQuay.Core.Models;
using ChatQuay.Core.Providers;

namespace ChatQuay.Core.Generation;

/// <summary>
/// Builds a provider request from conversation messages and streams the result.
/// When tools are supplied it executes requested tools and continues the
/// conversation until the model produces a final answer.
/// </summary>
public sealed class ChatGenerationService(ProviderRegistry registry)
{
    private const int MaxToolSteps = 8;

    public async IAsyncEnumerable<ChatStreamEvent> StreamAsync(
        ProviderConfig provider,
        string model,
        IReadOnlyList<Message> messages,
        ChatOptions? options = null,
        [EnumeratorCancellation] CancellationToken cancellationToken = default)
    {
        ArgumentNullException.ThrowIfNull(provider);
        ArgumentNullException.ThrowIfNull(messages);

        if (string.IsNullOrWhiteSpace(model))
        {
            throw new ArgumentException("A model id is required.", nameof(model));
        }

        var llm = await registry.CreateAsync(provider, cancellationToken).ConfigureAwait(false);

        var workingMessages = BuildInitialMessages(messages, options);
        var tools = options?.Tools ?? [];
        var toolDefinitions = tools.Select(tool => tool.Definition).ToList();

        for (var step = 0; step < MaxToolSteps; step++)
        {
            var trimmedMessages = ContextWindow.Trim(workingMessages, options?.ContextTokenLimit);
            var request = new ChatRequest(model.Trim(), trimmedMessages)
            {
                Temperature = options?.Temperature,
                TopP = options?.TopP,
                MaxOutputTokens = options?.MaxOutputTokens,
                Tools = toolDefinitions.Count > 0 ? toolDefinitions : null,
            };

            var stepText = new StringBuilder();
            var toolCalls = new List<ToolCall>();
            string? finishReason = null;

            await foreach (var streamEvent in llm.StreamChatAsync(request, cancellationToken).ConfigureAwait(false))
            {
                switch (streamEvent)
                {
                    case ChatStreamEvent.TextDelta text:
                        stepText.Append(text.Text);
                        yield return text;
                        break;

                    case ChatStreamEvent.ReasoningDelta reasoning:
                        yield return reasoning;
                        break;

                    case ChatStreamEvent.UsageUpdated usage:
                        yield return usage;
                        break;

                    case ChatStreamEvent.ToolCallStarted toolCall:
                        toolCalls.Add(toolCall.Call);
                        break;

                    case ChatStreamEvent.Failed failed:
                        yield return failed;
                        yield break;

                    case ChatStreamEvent.Completed completed:
                        finishReason = completed.FinishReason;
                        break;
                }
            }

            if (toolCalls.Count == 0 || tools.Count == 0)
            {
                yield return new ChatStreamEvent.Completed(finishReason);
                yield break;
            }

            List<ContentPart> assistantParts = [];
            if (stepText.Length > 0)
            {
                assistantParts.Add(new TextContentPart(stepText.ToString()));
            }

            foreach (var call in toolCalls)
            {
                assistantParts.Add(new ToolCallContentPart(call.Id, call.Name, call.ArgumentsJson));
            }

            workingMessages.Add(new ChatMessage(MessageRole.Assistant, assistantParts));

            foreach (var call in toolCalls)
            {
                yield return new ChatStreamEvent.ToolCallStarted(call);

                var result = await ExecuteToolAsync(tools, call, cancellationToken).ConfigureAwait(false);
                yield return new ChatStreamEvent.ToolResultReady(call, result);
                workingMessages.Add(new ChatMessage(
                    MessageRole.Tool,
                    [new ToolResultContentPart(call.Id, call.Name, result)]));
            }

            if (stepText.Length > 0)
            {
                yield return new ChatStreamEvent.TextDelta("\n\n");
            }
        }

        yield return new ChatStreamEvent.Completed("length");
    }

    private static List<ChatMessage> BuildInitialMessages(
        IReadOnlyList<Message> messages,
        ChatOptions? options)
    {
        var requestMessages = new List<ChatMessage>(messages.Count + 1);
        if (!string.IsNullOrWhiteSpace(options?.SystemPrompt))
        {
            requestMessages.Add(ChatMessage.Text(MessageRole.System, options.SystemPrompt.Trim()));
        }

        // Persisted tool metadata is display-only; only live tool-loop messages
        // carry tool calls and results back to the provider.
        requestMessages.AddRange(messages.Select(message => message.ToChatMessage(includeToolParts: false)));
        return requestMessages;
    }

    private static async Task<string> ExecuteToolAsync(
        IReadOnlyList<IChatTool> tools,
        ToolCall call,
        CancellationToken cancellationToken)
    {
        var tool = tools.FirstOrDefault(candidate =>
            string.Equals(candidate.Definition.Name, call.Name, StringComparison.OrdinalIgnoreCase));

        if (tool is null)
        {
            return JsonSerializer.Serialize(new { error = $"Unknown tool: {call.Name}" });
        }

        try
        {
            return await tool.ExecuteAsync(call.ArgumentsJson, cancellationToken).ConfigureAwait(false);
        }
        catch (OperationCanceledException) when (cancellationToken.IsCancellationRequested)
        {
            throw;
        }
        catch (Exception ex)
        {
            return JsonSerializer.Serialize(new { error = ex.Message });
        }
    }
}
