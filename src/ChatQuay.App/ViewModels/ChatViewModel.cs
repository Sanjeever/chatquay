using System.Collections.ObjectModel;
using System.Diagnostics;
using System.Globalization;
using System.Text;
using System.Text.Encodings.Web;
using ChatQuay.App.Services;
using ChatQuay.Core.Abstractions;
using ChatQuay.Core.Conversations;
using ChatQuay.Core.Generation;
using ChatQuay.Core.Models;
using ChatQuay.Core.Providers;
using ChatQuay.Infrastructure.Tools;
using CommunityToolkit.Mvvm.ComponentModel;
using CommunityToolkit.Mvvm.Input;
using Microsoft.Extensions.Logging;

namespace ChatQuay.App.ViewModels;

/// <summary>
/// Drives the conversation list, the chat view and streaming generation.
/// It talks to services only; persistence and HTTP live below this layer.
/// </summary>
public sealed partial class ChatViewModel : ObservableObject
{
    private const string StreamingMessageId = "__streaming";
    private const int UiUpdateIntervalMilliseconds = 80;

    private readonly ConversationService _conversationService;
    private readonly AssistantService _assistantService;
    private readonly ProviderService _providerService;
    private readonly ChatGenerationService _generationService;
    private readonly AppSettingsService _settings;
    private readonly IMarkdownRenderer _renderer;
    private readonly IReadOnlyList<IChatTool> _tools;
    private readonly McpToolService _mcpTools;
    private readonly ILocalizer _localizer;
    private readonly ILogger<ChatViewModel> _logger;

    private Conversation? _currentConversation;
    private CancellationTokenSource? _generationCts;
    private bool _initialized;
    private bool _suppressSelectionSync;
    private int _loadRequestId;

    public ChatViewModel(
        ConversationService conversationService,
        AssistantService assistantService,
        ProviderService providerService,
        ChatGenerationService generationService,
        AppSettingsService settings,
        IMarkdownRenderer renderer,
        IEnumerable<IChatTool> tools,
        McpToolService mcpTools,
        ILocalizer localizer,
        ILogger<ChatViewModel> logger)
    {
        _conversationService = conversationService;
        _assistantService = assistantService;
        _providerService = providerService;
        _generationService = generationService;
        _settings = settings;
        _renderer = renderer;
        _tools = tools.ToList();
        _mcpTools = mcpTools;
        _localizer = localizer;
        _logger = logger;

        ConversationTitle = string.Empty;
        InputText = string.Empty;
    }

    public ObservableCollection<ConversationListItem> Conversations { get; } = [];

    public ObservableCollection<Assistant> Assistants { get; } = [];

    public ObservableCollection<ProviderConfig> Providers { get; } = [];

    public ObservableCollection<string> Models { get; } = [];

    public ObservableCollection<PendingAttachment> Attachments { get; } = [];

    public bool HasAttachments => Attachments.Count > 0;

    [ObservableProperty]
    [NotifyPropertyChangedFor(nameof(CanSend))]
    [NotifyPropertyChangedFor(nameof(HasSelectedConversation))]
    [NotifyPropertyChangedFor(nameof(CanEditConversationSetup))]
    public partial ConversationListItem? SelectedConversation { get; set; }

    [ObservableProperty]
    public partial string ConversationTitle { get; set; }

    [ObservableProperty]
    [NotifyPropertyChangedFor(nameof(CanSend))]
    public partial string InputText { get; set; }

    [ObservableProperty]
    [NotifyPropertyChangedFor(nameof(IsNotGenerating))]
    [NotifyPropertyChangedFor(nameof(CanSend))]
    [NotifyPropertyChangedFor(nameof(CanEditConversationSetup))]
    public partial bool IsGenerating { get; set; }

    [ObservableProperty]
    [NotifyPropertyChangedFor(nameof(CanEditConversationSetup))]
    public partial Assistant? SelectedAssistant { get; set; }

    [ObservableProperty]
    [NotifyPropertyChangedFor(nameof(CanSend))]
    [NotifyPropertyChangedFor(nameof(HasProvider))]
    public partial ProviderConfig? SelectedProvider { get; set; }

    [ObservableProperty]
    [NotifyPropertyChangedFor(nameof(CanSend))]
    public partial string? SelectedModel { get; set; }

    [ObservableProperty]
    public partial bool HasConversations { get; set; }

    public bool HasProvider => Providers.Count > 0;

    public bool HasNoProvider => !HasProvider;

    public bool HasSelectedConversation => SelectedConversation is not null;

    public bool IsNotGenerating => !IsGenerating;

    public bool CanEditConversationSetup =>
        !IsGenerating && (_currentConversation is null || !_currentConversation.IsConfigured);

    public bool CanSend =>
        !IsGenerating &&
        HasSelectedConversation &&
        SelectedProvider is not null &&
        !string.IsNullOrWhiteSpace(SelectedModel) &&
        (!string.IsNullOrWhiteSpace(InputText) || Attachments.Count > 0);

    public event EventHandler<DisplayDocument>? ConversationLoaded;

    public event EventHandler<DisplayMessage>? StreamingStarted;

    public event EventHandler<StreamingUpdate>? StreamingUpdated;

    public event EventHandler<DisplayMessage>? StreamingCompleted;

    public event EventHandler? StreamingRemoved;

    public event EventHandler<string>? ErrorOccurred;

    public async Task InitializeAsync(CancellationToken cancellationToken = default)
    {
        if (_initialized)
        {
            return;
        }

        await RefreshAssistantsAsync(cancellationToken).ConfigureAwait(true);
        await RefreshProvidersAsync(cancellationToken).ConfigureAwait(true);
        await _mcpTools.RefreshAsync(cancellationToken).ConfigureAwait(true);
        await LoadConversationsAsync(cancellationToken).ConfigureAwait(true);
        _initialized = true;
    }

    /// <summary>
    /// Reloads assistants after settings changed.
    /// </summary>
    public async Task RefreshAssistantsAsync(CancellationToken cancellationToken = default)
    {
        try
        {
            var defaultAssistant = await _assistantService
                .EnsureDefaultAsync(_localizer.Get("DefaultAssistantName"), cancellationToken)
                .ConfigureAwait(true);
            var assistants = await _assistantService.ListAsync(cancellationToken).ConfigureAwait(true);

            Assistants.Clear();
            foreach (var assistant in assistants)
            {
                Assistants.Add(assistant);
            }

            var desiredId = _currentConversation?.AssistantId ?? SelectedAssistant?.Id ?? defaultAssistant.Id;
            _suppressSelectionSync = true;
            try
            {
                SelectedAssistant = Assistants.FirstOrDefault(assistant => assistant.Id == desiredId)
                    ?? Assistants.FirstOrDefault();
            }
            finally
            {
                _suppressSelectionSync = false;
            }
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to load assistants.");
            ShowError(_localizer.Get("ErrorLoadFailed"));
        }
    }

    /// <summary>
    /// Reloads providers after settings changed. Called whenever the chat page
    /// becomes active again.
    /// </summary>
    public async Task RefreshProvidersAsync(CancellationToken cancellationToken = default)
    {
        try
        {
            await _mcpTools.RefreshAsync(cancellationToken).ConfigureAwait(true);
            var providers = await _providerService.ListAsync(cancellationToken).ConfigureAwait(true);

            Providers.Clear();
            foreach (var provider in providers)
            {
                Providers.Add(provider);
            }

            OnPropertyChanged(nameof(HasProvider));
            OnPropertyChanged(nameof(HasNoProvider));
            OnPropertyChanged(nameof(CanSend));

            if (_currentConversation is { IsConfigured: true } configured)
            {
                ApplyConversationSelection(configured);
                return;
            }

            var currentId = _settings.Current.CurrentProviderId;
            var selected = Providers.FirstOrDefault(provider => provider.Id == currentId) ?? Providers.FirstOrDefault();

            _suppressSelectionSync = true;
            try
            {
                SelectedProvider = selected;
                UpdateModels(selected);

                var desiredModel = _settings.Current.CurrentModel;
                SelectedModel = selected is null
                    ? null
                    : desiredModel is not null && selected.EffectiveModels.Contains(desiredModel, StringComparer.OrdinalIgnoreCase)
                        ? desiredModel
                        : selected.DefaultModel;
            }
            finally
            {
                _suppressSelectionSync = false;
            }

            if (selected is not null &&
                (selected.Id != _settings.Current.CurrentProviderId ||
                 !string.Equals(SelectedModel, _settings.Current.CurrentModel, StringComparison.Ordinal)))
            {
                await _settings.SetCurrentProviderAsync(selected.Id, SelectedModel, cancellationToken).ConfigureAwait(true);
            }
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to load providers.");
            ShowError(_localizer.Get("ErrorLoadFailed"));
        }
    }

    public DisplayDocument? GetCurrentDocument() =>
        _currentConversation is null ? null : BuildDocument(_currentConversation.Messages);

    [RelayCommand]
    private async Task NewConversationAsync()
    {
        if (IsGenerating)
        {
            return;
        }

        try
        {
            var conversation = await _conversationService.CreateAsync().ConfigureAwait(true);
            var item = CreateListItem(conversation);
            Conversations.Insert(0, item);
            HasConversations = true;
            SelectedConversation = item;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to create a conversation.");
            ShowError(_localizer.Get("ErrorSaveFailed"));
        }
    }

    public void AddAttachment(PendingAttachment attachment)
    {
        ArgumentNullException.ThrowIfNull(attachment);
        Attachments.Add(attachment);
        OnPropertyChanged(nameof(HasAttachments));
        OnPropertyChanged(nameof(CanSend));
    }

    [RelayCommand]
    private void RemoveAttachment(PendingAttachment attachment)
    {
        if (Attachments.Remove(attachment))
        {
            OnPropertyChanged(nameof(HasAttachments));
            OnPropertyChanged(nameof(CanSend));
        }
    }

    public async Task RenameConversationAsync(
        ConversationListItem item,
        string title,
        CancellationToken cancellationToken = default)
    {
        if (IsGenerating)
        {
            return;
        }

        var trimmed = title.Trim();
        try
        {
            await _conversationService.RenameAsync(item.Id, trimmed, cancellationToken).ConfigureAwait(true);

            item.Title = string.IsNullOrWhiteSpace(trimmed)
                ? _localizer.Get("NewConversationDefaultTitle")
                : trimmed;

            if (_currentConversation?.Id == item.Id)
            {
                _currentConversation = _currentConversation with { Title = trimmed };
                ConversationTitle = item.Title;
            }
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to rename the conversation.");
            ShowError(_localizer.Get("ErrorSaveFailed"));
        }
    }

    public async Task DeleteConversationAsync(ConversationListItem item, CancellationToken cancellationToken = default)
    {
        if (IsGenerating)
        {
            return;
        }

        try
        {
            await _conversationService.DeleteAsync(item.Id, cancellationToken).ConfigureAwait(true);
            Conversations.Remove(item);
            HasConversations = Conversations.Count > 0;

            if (ReferenceEquals(SelectedConversation, item))
            {
                SelectedConversation = Conversations.FirstOrDefault();
                if (SelectedConversation is null)
                {
                    _currentConversation = null;
                    ConversationTitle = string.Empty;
                    RaiseConversationLoaded(new DisplayDocument([]));
                }
            }
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to delete the conversation.");
            ShowError(_localizer.Get("ErrorSaveFailed"));
        }
    }

    [RelayCommand]
    private async Task SendAsync()
    {
        if (!CanSend)
        {
            return;
        }

        var conversation = _currentConversation;
        var provider = SelectedProvider;
        var model = SelectedModel;
        if (conversation is null || provider is null || string.IsNullOrWhiteSpace(model))
        {
            ShowError(_localizer.Get("ErrorNoProviderSelected"));
            return;
        }

        var text = InputText.Trim();
        var attachments = Attachments.Select(attachment => attachment.Part).ToList();
        if (text.Length == 0 && attachments.Count == 0)
        {
            return;
        }

        InputText = string.Empty;
        Attachments.Clear();
        OnPropertyChanged(nameof(HasAttachments));
        OnPropertyChanged(nameof(CanSend));
        IsGenerating = true;
        _generationCts = new CancellationTokenSource();

        try
        {
            await StreamReplyAsync(conversation, provider, model, text, attachments, _generationCts.Token)
                .ConfigureAwait(true);
        }
        finally
        {
            _generationCts.Dispose();
            _generationCts = null;
        }
    }

    [RelayCommand]
    private void Stop() => _generationCts?.Cancel();

    private async Task StreamReplyAsync(
        Conversation conversation,
        ProviderConfig provider,
        string model,
        string? userText,
        IReadOnlyList<ContentPart>? attachments,
        CancellationToken cancellationToken)
    {
        var buffer = new StringBuilder();
        var reasoningBuffer = new StringBuilder();
        var toolNotes = new StringBuilder();
        var toolParts = new List<ContentPart>();
        var hasStructuredReasoning = false;

        string BuildReasoningHtml() =>
            _renderer.ToHtml(ResolveReasoning(buffer.ToString(), reasoningBuffer, hasStructuredReasoning));

        string BuildToolsHtml() => toolNotes.ToString();
        TokenUsage? usage = null;
        string? errorMessage = null;
        var streamingStarted = false;

        try
        {
            conversation = await EnsureConversationConfigAsync(conversation, provider, model, cancellationToken)
                .ConfigureAwait(true);
            OnPropertyChanged(nameof(CanEditConversationSetup));

            if (userText is not null)
            {
                Message userMessage;
                try
                {
                    userMessage = await _conversationService
                        .AppendUserMessageAsync(conversation, userText, attachments ?? [], model)
                        .ConfigureAwait(true);
                }
                catch (Exception ex)
                {
                    _logger.LogError(ex, "Failed to persist the user message.");
                    ShowError(_localizer.Get("ErrorSaveFailed"));
                    return;
                }

                _currentConversation = conversation with
                {
                    Messages = [.. conversation.Messages, userMessage],
                    Title = string.IsNullOrWhiteSpace(conversation.Title)
                        ? ConversationTitles.FromUserText(userText)
                        : conversation.Title,
                };
            }
            else
            {
                _currentConversation = conversation;
            }

            ConversationTitle = DisplayTitle(_currentConversation);
            if (SelectedConversation is { } item)
            {
                item.Title = ConversationTitle;
                item.UpdatedLabel = FormatDate(DateTimeOffset.UtcNow);
            }

            RaiseConversationLoaded(BuildDocument(_currentConversation.Messages));

            RaiseStreamingStarted(new DisplayMessage(
                StreamingMessageId,
                "assistant",
                _localizer.Get("MessageRoleAssistant"),
                string.Empty,
                BuildStreamingMeta(model),
                string.Empty,
                _localizer.Get("ReasoningSummary"),
                string.Empty,
                _localizer.Get("ToolCallsSummary")));
            streamingStarted = true;

            var options = new ChatOptions
            {
                SystemPrompt = conversation.SystemPrompt,
                Temperature = conversation.Temperature,
                TopP = conversation.TopP,
                MaxOutputTokens = conversation.MaxOutputTokens,
                ContextTokenLimit = conversation.ContextTokenLimit,
                Tools = [.. _tools, .. _mcpTools.Tools],
            };

            var stopwatch = Stopwatch.StartNew();
            long lastUiUpdate = -UiUpdateIntervalMilliseconds;

            await foreach (var streamEvent in _generationService
                .StreamAsync(provider, model, _currentConversation.Messages, options, cancellationToken)
                .ConfigureAwait(true))
            {
                switch (streamEvent)
                {
                    case ChatStreamEvent.ReasoningDelta reasoningDelta:
                        hasStructuredReasoning = true;
                        reasoningBuffer.Append(reasoningDelta.Text);
                        var reasoningElapsed = stopwatch.ElapsedMilliseconds;
                        if (reasoningElapsed - lastUiUpdate >= UiUpdateIntervalMilliseconds)
                        {
                            lastUiUpdate = reasoningElapsed;
                            RaiseStreamingUpdated(
                                _renderer.ToHtml(ResolveText(buffer.ToString(), reasoningBuffer, hasStructuredReasoning)),
                                BuildReasoningHtml(),
                                BuildToolsHtml());
                        }

                        break;

                    case ChatStreamEvent.ToolCallStarted toolCall:
                        toolParts.Add(new ToolCallContentPart(
                            toolCall.Call.Id,
                            toolCall.Call.Name,
                            toolCall.Call.ArgumentsJson));
                        toolNotes.Append("<div class=\"tool-note\">")
                            .Append(HtmlEncoder.Default.Encode(
                                _localizer.Format("ToolCallFormat", toolCall.Call.Name)))
                            .Append("</div>");
                        RaiseStreamingUpdated(
                            _renderer.ToHtml(ResolveText(buffer.ToString(), reasoningBuffer, hasStructuredReasoning)),
                            BuildReasoningHtml(),
                            BuildToolsHtml());
                        break;

                    case ChatStreamEvent.ToolResultReady toolResult:
                        toolParts.Add(new ToolResultContentPart(
                            toolResult.Call.Id,
                            toolResult.Call.Name,
                            toolResult.Result));
                        toolNotes.Append("<div class=\"tool-note\">")
                            .Append(HtmlEncoder.Default.Encode(
                                _localizer.Format("ToolResultFormat", TruncateToolResult(toolResult.Result))))
                            .Append("</div>");
                        RaiseStreamingUpdated(
                            _renderer.ToHtml(ResolveText(buffer.ToString(), reasoningBuffer, hasStructuredReasoning)),
                            BuildReasoningHtml(),
                            BuildToolsHtml());
                        break;

                    case ChatStreamEvent.TextDelta delta:
                        buffer.Append(delta.Text);
                        var elapsed = stopwatch.ElapsedMilliseconds;
                        if (elapsed - lastUiUpdate >= UiUpdateIntervalMilliseconds)
                        {
                            lastUiUpdate = elapsed;
                            RaiseStreamingUpdated(
                                _renderer.ToHtml(ResolveText(buffer.ToString(), reasoningBuffer, hasStructuredReasoning)),
                                BuildReasoningHtml(),
                                BuildToolsHtml());
                        }

                        break;

                    case ChatStreamEvent.UsageUpdated usageUpdated:
                        usage = usageUpdated.Usage;
                        break;

                    case ChatStreamEvent.Failed failed:
                        _logger.LogWarning(
                            "Generation failed ({Kind}, HTTP {StatusCode}): {Detail}",
                            failed.Error.Kind,
                            failed.Error.StatusCode,
                            failed.Error.Detail);
                        errorMessage = LocalizeChatError(failed.Error);
                        break;

                    case ChatStreamEvent.Completed:
                        break;
                }

                if (errorMessage is not null)
                {
                    break;
                }
            }
        }
        catch (OperationCanceledException) when (cancellationToken.IsCancellationRequested)
        {
            // The user stopped generation. Partial text, if any, is persisted below.
        }
        catch (ProviderValidationException ex)
        {
            _logger.LogError(ex, "Provider configuration is invalid.");
            errorMessage = _localizer.Get("ErrorProviderMissing");
        }
        catch (NotSupportedException ex)
        {
            _logger.LogError(ex, "Provider type is not supported.");
            errorMessage = _localizer.Get("ErrorProviderMissing");
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Unexpected generation failure.");
            errorMessage = _localizer.Format("ErrorGenerationFormat", _localizer.Get("ErrorUnexpected"));
        }
        finally
        {
            var rawText = buffer.ToString();
            var text = ResolveText(rawText, reasoningBuffer, hasStructuredReasoning);
            var reasoning = ResolveReasoning(rawText, reasoningBuffer, hasStructuredReasoning);
            var reasoningHtml = _renderer.ToHtml(reasoning);
            var toolsHtml = toolNotes.ToString();
            Message? assistantMessage = null;
            var cancelled = cancellationToken.IsCancellationRequested;

            if (text.Length > 0 || reasoning.Length > 0 || toolParts.Count > 0)
            {
                try
                {
                    assistantMessage = await _conversationService
                        .AppendAssistantMessageAsync(
                            conversation.Id,
                            text,
                            reasoning.Length > 0 ? reasoning : null,
                            toolParts,
                            model,
                            usage,
                            CancellationToken.None)
                        .ConfigureAwait(true);

                    _currentConversation = _currentConversation is null
                        ? _currentConversation
                        : _currentConversation with { Messages = [.. _currentConversation.Messages, assistantMessage] };

                    if (SelectedConversation is { } item)
                    {
                        item.UpdatedLabel = FormatDate(assistantMessage.CreatedAt);
                        var index = Conversations.IndexOf(item);
                        if (index > 0)
                        {
                            Conversations.Move(index, 0);
                        }
                    }

                    RaiseStreamingCompleted(new DisplayMessage(
                        StreamingMessageId,
                        "assistant",
                        _localizer.Get("MessageRoleAssistant"),
                        _renderer.ToHtml(text),
                        BuildMeta(assistantMessage),
                        reasoningHtml,
                        _localizer.Get("ReasoningSummary"),
                        toolsHtml,
                        _localizer.Get("ToolCallsSummary")));
                }
                catch (Exception ex)
                {
                    _logger.LogError(ex, "Failed to persist the assistant message.");
                    RaiseStreamingCompleted(new DisplayMessage(
                        StreamingMessageId,
                        "assistant",
                        _localizer.Get("MessageRoleAssistant"),
                        _renderer.ToHtml(text),
                        BuildStreamingMeta(model),
                        reasoningHtml,
                        _localizer.Get("ReasoningSummary"),
                        toolsHtml,
                        _localizer.Get("ToolCallsSummary")));
                    errorMessage ??= _localizer.Get("ErrorSaveFailed");
                }
            }
            else if (streamingStarted)
            {
                RaiseStreamingRemoved();
            }

            if (errorMessage is not null)
            {
                ShowError(errorMessage);
            }
            else if (text.Length == 0 && reasoning.Length == 0 && !cancelled)
            {
                ShowError(_localizer.Get("ErrorEmptyResponse"));
            }

            IsGenerating = false;
        }
    }

    private async Task<Conversation> EnsureConversationConfigAsync(
        Conversation conversation,
        ProviderConfig provider,
        string model,
        CancellationToken cancellationToken)
    {
        if (conversation.IsConfigured)
        {
            return conversation;
        }

        var assistant = SelectedAssistant;
        var config = new ConversationConfig(
            assistant?.Id,
            provider.Id,
            model,
            assistant?.SystemPrompt ?? string.Empty,
            assistant?.Temperature,
            assistant?.TopP,
            assistant?.MaxOutputTokens)
        {
            ContextTokenLimit = assistant?.ContextTokenLimit,
        };

        await _conversationService.UpdateConfigAsync(conversation.Id, config, cancellationToken).ConfigureAwait(true);

        return conversation with
        {
            AssistantId = config.AssistantId,
            ProviderId = config.ProviderId,
            ModelId = config.ModelId,
            SystemPrompt = config.SystemPrompt,
            Temperature = config.Temperature,
            TopP = config.TopP,
            MaxOutputTokens = config.MaxOutputTokens,
            ContextTokenLimit = config.ContextTokenLimit,
            IsConfigured = true,
        };
    }

    private static string ResolveText(string text, StringBuilder structuredReasoning, bool hasStructuredReasoning) =>
        hasStructuredReasoning ? text : ThinkTagParser.Split(text).Content;

    private static string ResolveReasoning(string text, StringBuilder structuredReasoning, bool hasStructuredReasoning) =>
        hasStructuredReasoning ? structuredReasoning.ToString() : ThinkTagParser.Split(text).Reasoning;

    private void ApplyConversationSelection(Conversation conversation)
    {
        _suppressSelectionSync = true;
        try
        {
            if (conversation.AssistantId is { } assistantId)
            {
                SelectedAssistant = Assistants.FirstOrDefault(assistant => assistant.Id == assistantId)
                    ?? SelectedAssistant;
            }

            if (conversation.IsConfigured)
            {
                var provider = Providers.FirstOrDefault(candidate => candidate.Id == conversation.ProviderId);
                if (provider is not null)
                {
                    SelectedProvider = provider;
                    UpdateModels(provider);
                }

                if (!string.IsNullOrWhiteSpace(conversation.ModelId))
                {
                    SelectedModel = conversation.ModelId;
                }
            }
        }
        finally
        {
            _suppressSelectionSync = false;
        }

        if (!conversation.IsConfigured)
        {
            ApplyAssistantDefaults(SelectedAssistant);
        }

        OnPropertyChanged(nameof(CanEditConversationSetup));
    }

    private void ApplyAssistantDefaults(Assistant? assistant)
    {
        if (assistant is null)
        {
            return;
        }

        if (assistant.ProviderId is { } providerId &&
            Providers.FirstOrDefault(provider => provider.Id == providerId) is { } provider)
        {
            _suppressSelectionSync = true;
            try
            {
                SelectedProvider = provider;
                UpdateModels(provider);
                SelectedModel = !string.IsNullOrWhiteSpace(assistant.Model) &&
                                provider.EffectiveModels.Contains(assistant.Model, StringComparer.OrdinalIgnoreCase)
                    ? assistant.Model
                    : provider.DefaultModel;
            }
            finally
            {
                _suppressSelectionSync = false;
            }

            return;
        }

        if (!string.IsNullOrWhiteSpace(assistant.Model) &&
            SelectedProvider is { } current &&
            current.EffectiveModels.Contains(assistant.Model, StringComparer.OrdinalIgnoreCase))
        {
            _suppressSelectionSync = true;
            try
            {
                SelectedModel = assistant.Model;
            }
            finally
            {
                _suppressSelectionSync = false;
            }
        }
    }

    public Message? FindMessage(string messageId) =>
        Guid.TryParseExact(messageId, "N", out var id)
            ? _currentConversation?.Messages.FirstOrDefault(message => message.Id == id)
            : null;

    public async Task RegenerateAsync(string messageId)
    {
        if (IsGenerating || _currentConversation is not { } conversation)
        {
            return;
        }

        var message = FindMessage(messageId);
        if (message is null)
        {
            ShowError(_localizer.Get("ErrorMessageNotFound"));
            return;
        }

        try
        {
            if (message.Role == MessageRole.User)
            {
                await _conversationService.DeleteAfterMessageAsync(conversation.Id, message.Id).ConfigureAwait(true);
            }
            else
            {
                await _conversationService.DeleteFromMessageAsync(conversation.Id, message.Id).ConfigureAwait(true);
            }

            await GenerateFromConversationAsync(conversation.Id).ConfigureAwait(true);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to regenerate a message.");
            ShowError(_localizer.Get("ErrorSaveFailed"));
        }
    }

    public async Task EditAndRegenerateAsync(string messageId, string text)
    {
        if (IsGenerating || _currentConversation is not { } conversation)
        {
            return;
        }

        var message = FindMessage(messageId);
        if (message is null || message.Role != MessageRole.User)
        {
            ShowError(_localizer.Get("ErrorMessageNotFound"));
            return;
        }

        var trimmed = text.Trim();
        if (trimmed.Length == 0)
        {
            return;
        }

        try
        {
            var preservedAttachments = message.Content
                .Where(part => part is not TextContentPart)
                .ToList();

            await _conversationService
                .UpdateUserMessageAsync(conversation.Id, message.Id, trimmed, preservedAttachments)
                .ConfigureAwait(true);
            await GenerateFromConversationAsync(conversation.Id).ConfigureAwait(true);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to edit a message.");
            ShowError(_localizer.Get("ErrorSaveFailed"));
        }
    }

    public async Task DeleteFromMessageAsync(string messageId)
    {
        if (IsGenerating || _currentConversation is not { } conversation)
        {
            return;
        }

        var message = FindMessage(messageId);
        if (message is null)
        {
            ShowError(_localizer.Get("ErrorMessageNotFound"));
            return;
        }

        try
        {
            await _conversationService
                .DeleteFromMessageAsync(conversation.Id, message.Id)
                .ConfigureAwait(true);

            var reloaded = await _conversationService.GetAsync(conversation.Id).ConfigureAwait(true);
            if (reloaded is null)
            {
                return;
            }

            _currentConversation = reloaded;
            ConversationTitle = DisplayTitle(reloaded);
            RaiseConversationLoaded(BuildDocument(reloaded.Messages));
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to delete a message.");
            ShowError(_localizer.Get("ErrorSaveFailed"));
        }
    }

    private async Task GenerateFromConversationAsync(Guid conversationId)
    {
        var conversation = await _conversationService.GetAsync(conversationId).ConfigureAwait(true);
        if (conversation is null || conversation.Messages.Count == 0)
        {
            return;
        }

        _currentConversation = conversation;
        ConversationTitle = DisplayTitle(conversation);
        ApplyConversationSelection(conversation);
        RaiseConversationLoaded(BuildDocument(conversation.Messages));

        var provider = conversation.ProviderId is { } providerId
            ? Providers.FirstOrDefault(candidate => candidate.Id == providerId)
            : SelectedProvider;
        var model = conversation.ModelId ?? SelectedModel;

        if (provider is null || string.IsNullOrWhiteSpace(model))
        {
            ShowError(_localizer.Get("ErrorNoProviderSelected"));
            return;
        }

        IsGenerating = true;
        _generationCts = new CancellationTokenSource();
        try
        {
            await StreamReplyAsync(conversation, provider, model, userText: null, attachments: null, _generationCts.Token)
                .ConfigureAwait(true);
        }
        finally
        {
            _generationCts.Dispose();
            _generationCts = null;
        }
    }

    partial void OnSelectedAssistantChanged(Assistant? value)
    {
        if (_suppressSelectionSync)
        {
            return;
        }

        if (_currentConversation is null || !_currentConversation.IsConfigured)
        {
            ApplyAssistantDefaults(value);
        }
    }

    partial void OnSelectedConversationChanged(ConversationListItem? value)
    {
        _ = LoadConversationAsync(value);
    }

    partial void OnSelectedProviderChanged(ProviderConfig? value)
    {
        if (_suppressSelectionSync)
        {
            return;
        }

        UpdateModels(value);

        var desiredModel = _currentConversation is { IsConfigured: true } configured
            ? configured.ModelId
            : _settings.Current.CurrentModel;

        var model = value is null
            ? null
            : desiredModel is { } currentModel &&
              value.EffectiveModels.Contains(currentModel, StringComparer.OrdinalIgnoreCase)
                ? currentModel
                : value.DefaultModel;

        _suppressSelectionSync = true;
        try
        {
            SelectedModel = model;
        }
        finally
        {
            _suppressSelectionSync = false;
        }

        if (value is not null)
        {
            _ = PersistProviderSelectionAsync(value.Id, model);
        }
    }

    partial void OnSelectedModelChanged(string? value)
    {
        if (_suppressSelectionSync || value is null)
        {
            return;
        }

        _ = PersistModelAsync(value);
    }

    private async Task PersistProviderSelectionAsync(string providerId, string? model)
    {
        try
        {
            if (_currentConversation is { IsConfigured: true } conversation)
            {
                var config = new ConversationConfig(
                    conversation.AssistantId,
                    providerId,
                    model,
                    conversation.SystemPrompt,
                    conversation.Temperature,
                    conversation.TopP,
                    conversation.MaxOutputTokens)
                {
                    ContextTokenLimit = conversation.ContextTokenLimit,
                };

                await _conversationService.UpdateConfigAsync(conversation.Id, config).ConfigureAwait(true);
                _currentConversation = conversation with { ProviderId = providerId, ModelId = model };
                return;
            }

            await _settings.SetCurrentProviderAsync(providerId, model).ConfigureAwait(true);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to persist provider selection.");
            ShowError(_localizer.Get("ErrorSaveFailed"));
        }
    }

    private async Task PersistModelAsync(string model)
    {
        try
        {
            if (_currentConversation is { IsConfigured: true } conversation)
            {
                var config = new ConversationConfig(
                    conversation.AssistantId,
                    conversation.ProviderId,
                    model,
                    conversation.SystemPrompt,
                    conversation.Temperature,
                    conversation.TopP,
                    conversation.MaxOutputTokens)
                {
                    ContextTokenLimit = conversation.ContextTokenLimit,
                };

                await _conversationService.UpdateConfigAsync(conversation.Id, config).ConfigureAwait(true);
                _currentConversation = conversation with { ModelId = model };
                return;
            }

            await _settings.SetCurrentModelAsync(model).ConfigureAwait(true);
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to persist model selection.");
            ShowError(_localizer.Get("ErrorSaveFailed"));
        }
    }

    private async Task LoadConversationsAsync(CancellationToken cancellationToken)
    {
        try
        {
            var summaries = await _conversationService.ListAsync(cancellationToken).ConfigureAwait(true);

            Conversations.Clear();
            foreach (var summary in summaries)
            {
                Conversations.Add(CreateListItem(summary));
            }

            HasConversations = Conversations.Count > 0;

            if (Conversations.Count == 0)
            {
                var conversation = await _conversationService.CreateAsync(cancellationToken).ConfigureAwait(true);
                Conversations.Add(CreateListItem(conversation));
                HasConversations = true;
            }

            var previousId = _currentConversation?.Id;
            var target = previousId is { } id
                ? Conversations.FirstOrDefault(item => item.Id == id)
                : null;
            target ??= Conversations[0];
            SelectedConversation = target;
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to load conversations.");
            ShowError(_localizer.Get("ErrorLoadFailed"));
        }
    }

    private async Task LoadConversationAsync(ConversationListItem? item)
    {
        var requestId = ++_loadRequestId;

        if (item is null)
        {
            _currentConversation = null;
            ConversationTitle = string.Empty;
            RaiseConversationLoaded(new DisplayDocument([]));
            return;
        }

        try
        {
            var conversation = await _conversationService.GetAsync(item.Id).ConfigureAwait(true);
            if (requestId != _loadRequestId)
            {
                return;
            }

            if (conversation is null)
            {
                ShowError(_localizer.Get("ErrorConversationNotFound"));
                return;
            }

            _currentConversation = conversation;
            ConversationTitle = DisplayTitle(conversation);
            ApplyConversationSelection(conversation);
            RaiseConversationLoaded(BuildDocument(conversation.Messages));
        }
        catch (Exception ex)
        {
            _logger.LogError(ex, "Failed to load conversation {ConversationId}.", item.Id);
            ShowError(_localizer.Get("ErrorLoadFailed"));
        }
    }

    private void UpdateModels(ProviderConfig? provider)
    {
        Models.Clear();
        if (provider is null)
        {
            return;
        }

        foreach (var model in provider.EffectiveModels)
        {
            Models.Add(model);
        }
    }

    private ConversationListItem CreateListItem(Conversation conversation) =>
        new(conversation.Id, DisplayTitle(conversation), FormatDate(conversation.UpdatedAt));

    private string DisplayTitle(Conversation conversation) =>
        string.IsNullOrWhiteSpace(conversation.Title)
            ? _localizer.Get("NewConversationDefaultTitle")
            : conversation.Title;

    private DisplayDocument BuildDocument(IReadOnlyList<Message> messages) =>
        new(messages
            .Select(message => new DisplayMessage(
                message.Id.ToString("N"),
                message.Role == MessageRole.User ? "user" : "assistant",
                _localizer.Get(message.Role == MessageRole.User ? "MessageRoleUser" : "MessageRoleAssistant"),
                string.Concat(BuildAttachmentsHtml(message), _renderer.ToHtml(message.Text)),
                BuildMeta(message),
                _renderer.ToHtml(message.Reasoning),
                _localizer.Get("ReasoningSummary"),
                BuildToolPartsHtml(message),
                _localizer.Get("ToolCallsSummary")))
            .ToList());

    private static string BuildAttachmentsHtml(Message message)
    {
        if (message.Content.Count == 0)
        {
            return string.Empty;
        }

        var builder = new StringBuilder();
        foreach (var part in message.Content)
        {
            switch (part)
            {
                case ImageContentPart image:
                    builder.Append("<img class=\"attachment-image\" src=\"")
                        .Append(HtmlEncoder.Default.Encode(image.DataUri))
                        .Append("\" alt=\"\" />");
                    break;
                case DocumentContentPart document:
                    builder.Append("<div class=\"attachment-document\">")
                        .Append(HtmlEncoder.Default.Encode(document.FileName))
                        .Append("</div>");
                    break;
            }
        }

        return builder.ToString();
    }

    private string BuildToolPartsHtml(Message message)
    {
        var builder = new StringBuilder();
        foreach (var part in message.Content)
        {
            switch (part)
            {
                case ToolCallContentPart toolCall:
                    builder.Append("<div class=\"tool-note\">")
                        .Append(HtmlEncoder.Default.Encode(
                            _localizer.Format("ToolCallFormat", toolCall.Name)))
                        .Append("</div>");
                    break;
                case ToolResultContentPart toolResult:
                    builder.Append("<div class=\"tool-note\">")
                        .Append(HtmlEncoder.Default.Encode(
                            _localizer.Format("ToolResultFormat", TruncateToolResult(toolResult.Content))))
                        .Append("</div>");
                    break;
            }
        }

        return builder.ToString();
    }

    private static string TruncateToolResult(string content)
    {
        var singleLine = content.Replace('\r', ' ').Replace('\n', ' ').Trim();
        return singleLine.Length <= 300 ? singleLine : singleLine[..300] + "…";
    }

    private string BuildMeta(Message message)
    {
        var parts = new List<string>
        {
            message.CreatedAt.ToLocalTime().ToString("g", CultureInfo.CurrentCulture),
        };

        if (!string.IsNullOrWhiteSpace(message.ModelId))
        {
            parts.Add(message.ModelId);
        }

        if (message.Usage is { PromptTokens: not null, CompletionTokens: not null, TotalTokens: not null } usage)
        {
            parts.Add(_localizer.Format(
                "TokenUsageFormat",
                usage.PromptTokens.Value.ToString("N0", CultureInfo.CurrentCulture),
                usage.CompletionTokens.Value.ToString("N0", CultureInfo.CurrentCulture),
                usage.TotalTokens.Value.ToString("N0", CultureInfo.CurrentCulture)));
        }

        return string.Join(" · ", parts);
    }

    private string BuildStreamingMeta(string model) =>
        string.Join(
            " · ",
            DateTimeOffset.Now.ToString("g", CultureInfo.CurrentCulture),
            model);

    private string LocalizeChatError(ChatError error) => error.Kind switch
    {
        ChatErrorKind.Authentication => _localizer.Get("ErrorAuthentication"),
        ChatErrorKind.RateLimit => _localizer.Get("ErrorRateLimit"),
        ChatErrorKind.Network => _localizer.Get("ErrorNetwork"),
        ChatErrorKind.InvalidRequest => _localizer.Get("ErrorInvalidRequest"),
        ChatErrorKind.Server => _localizer.Get("ErrorServer"),
        ChatErrorKind.InvalidResponse => _localizer.Get("ErrorInvalidResponse"),
        _ => _localizer.Get("ErrorUnexpected"),
    };

    private string FormatDate(DateTimeOffset value) =>
        value.ToLocalTime().ToString("g", CultureInfo.CurrentCulture);

    private void RaiseConversationLoaded(DisplayDocument document) =>
        ConversationLoaded?.Invoke(this, document);

    private void RaiseStreamingStarted(DisplayMessage message) =>
        StreamingStarted?.Invoke(this, message);

    private void RaiseStreamingUpdated(string html, string reasoningHtml, string toolsHtml) =>
        StreamingUpdated?.Invoke(this, new StreamingUpdate(html, reasoningHtml, toolsHtml));

    private void RaiseStreamingCompleted(DisplayMessage message) =>
        StreamingCompleted?.Invoke(this, message);

    private void RaiseStreamingRemoved() =>
        StreamingRemoved?.Invoke(this, EventArgs.Empty);

    private void ShowError(string message) => ErrorOccurred?.Invoke(this, message);
}
