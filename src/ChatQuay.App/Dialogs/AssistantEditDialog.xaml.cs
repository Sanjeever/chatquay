using System.Globalization;
using ChatQuay.App.Services;
using ChatQuay.App.ViewModels;
using ChatQuay.Core.Models;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;

namespace ChatQuay.App.Dialogs;

public sealed partial class AssistantEditDialog : ContentDialog
{
    private readonly ILocalizer _localizer;
    private readonly SettingsViewModel _viewModel;
    private readonly Assistant? _existing;

    public AssistantEditDialog(ILocalizer localizer, SettingsViewModel viewModel, Assistant? existing)
    {
        _localizer = localizer;
        _viewModel = viewModel;
        _existing = existing;

        InitializeComponent();

        Title = localizer.Get(existing is null ? "AssistantDialogAddTitle" : "AssistantDialogEditTitle");
        PrimaryButtonText = localizer.Get("SaveButton.Content");
        CloseButtonText = localizer.Get("CancelButton.Content");
        DefaultButton = ContentDialogButton.Primary;

        var choices = new List<ProviderChoice>
        {
            new(null, localizer.Get("AssistantUseCurrentProvider")),
        };
        choices.AddRange(viewModel.Providers.Select(provider => new ProviderChoice(provider.Id, provider.Name)));
        ProviderBox.ItemsSource = choices;

        if (existing is not null)
        {
            NameBox.Text = existing.Name;
            SystemPromptBox.Text = existing.SystemPrompt;
            ProviderBox.SelectedItem = choices.FirstOrDefault(choice => choice.Id == existing.ProviderId) ?? choices[0];
            ModelBox.Text = existing.Model ?? string.Empty;
            TemperatureBox.Text = FormatNumber(existing.Temperature);
            TopPBox.Text = FormatNumber(existing.TopP);
            MaxTokensBox.Text = existing.MaxOutputTokens?.ToString(CultureInfo.CurrentCulture) ?? string.Empty;
            ContextTokensBox.Text = existing.ContextTokenLimit?.ToString(CultureInfo.CurrentCulture) ?? string.Empty;
        }
        else
        {
            ProviderBox.SelectedIndex = 0;
        }
    }

    private async void OnPrimaryButtonClick(ContentDialog sender, ContentDialogButtonClickEventArgs args)
    {
        var deferral = args.GetDeferral();
        try
        {
            ErrorText.Visibility = Visibility.Collapsed;

            if (!TryParseOptionalDouble(TemperatureBox.Text, out var temperature) ||
                !TryParseOptionalDouble(TopPBox.Text, out var topP) ||
                !TryParseOptionalInt(MaxTokensBox.Text, out var maxTokens) ||
                !TryParseOptionalInt(ContextTokensBox.Text, out var contextTokens))
            {
                ErrorText.Text = _localizer.Get("AssistantValidationNumberFormat");
                ErrorText.Visibility = Visibility.Visible;
                args.Cancel = true;
                return;
            }

            var providerId = (ProviderBox.SelectedItem as ProviderChoice)?.Id;
            var draft = new AssistantDraft(
                _existing?.Id.ToString(),
                NameBox.Text,
                SystemPromptBox.Text,
                providerId,
                ModelBox.Text,
                temperature,
                topP,
                maxTokens)
            {
                ContextTokenLimit = contextTokens,
            };

            var result = await _viewModel.SaveAssistantAsync(draft);
            if (!result.Success)
            {
                ErrorText.Text = _localizer.GetAssistantValidationMessage(result.ValidationError);
                ErrorText.Visibility = Visibility.Visible;
                args.Cancel = true;
            }
        }
        finally
        {
            deferral.Complete();
        }
    }

    private static string FormatNumber(double? value) =>
        value?.ToString("0.###", CultureInfo.CurrentCulture) ?? string.Empty;

    private static bool TryParseOptionalDouble(string text, out double? value)
    {
        value = null;
        if (string.IsNullOrWhiteSpace(text))
        {
            return true;
        }

        if (double.TryParse(text.Trim(), NumberStyles.Float, CultureInfo.CurrentCulture, out var parsed) ||
            double.TryParse(text.Trim(), NumberStyles.Float, CultureInfo.InvariantCulture, out parsed))
        {
            value = parsed;
            return true;
        }

        return false;
    }

    private static bool TryParseOptionalInt(string text, out int? value)
    {
        value = null;
        if (string.IsNullOrWhiteSpace(text))
        {
            return true;
        }

        if (int.TryParse(text.Trim(), NumberStyles.Integer, CultureInfo.CurrentCulture, out var parsed))
        {
            value = parsed;
            return true;
        }

        return false;
    }

    private sealed record ProviderChoice(string? Id, string Name);
}
