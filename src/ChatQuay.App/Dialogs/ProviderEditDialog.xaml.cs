using ChatQuay.App.Services;
using ChatQuay.App.ViewModels;
using ChatQuay.Core.Models;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Controls;

namespace ChatQuay.App.Dialogs;

public sealed partial class ProviderEditDialog : ContentDialog
{
    private readonly ILocalizer _localizer;
    private readonly SettingsViewModel _viewModel;
    private readonly ProviderConfig? _existing;

    public ProviderEditDialog(ILocalizer localizer, SettingsViewModel viewModel, ProviderConfig? existing)
    {
        _localizer = localizer;
        _viewModel = viewModel;
        _existing = existing;

        try
        {
            InitializeComponent();
        }
        catch (Exception ex)
        {
            CrashDiagnostics.Write(ex, "ProviderEditDialog.InitializeComponent");
            throw;
        }

        Title = localizer.Get(existing is null ? "ProviderDialogAddTitle" : "ProviderDialogEditTitle");
        PrimaryButtonText = localizer.Get("SaveButton.Content");
        CloseButtonText = localizer.Get("CancelButton.Content");
        DefaultButton = ContentDialogButton.Primary;

        var providerTypes = new List<ProviderTypeChoice>
        {
            new(ProviderTypes.OpenAiCompatible, localizer.Get("ProviderTypeOpenAi")),
            new(ProviderTypes.Anthropic, localizer.Get("ProviderTypeAnthropic")),
        };
        ProviderTypeBox.ItemsSource = providerTypes;
        ProviderTypeBox.SelectedItem = providerTypes.FirstOrDefault(
            choice => choice.Value == existing?.ProviderType) ?? providerTypes[0];

        if (existing is not null)
        {
            NameBox.Text = existing.Name;
            BaseUrlBox.Text = existing.BaseUrl;
            DefaultModelBox.Text = existing.DefaultModel;
            ModelsBox.Text = string.Join(Environment.NewLine, existing.Models);
            ApiKeyHint.Visibility = Visibility.Visible;
        }
    }

    private async void OnPrimaryButtonClick(ContentDialog sender, ContentDialogButtonClickEventArgs args)
    {
        var deferral = args.GetDeferral();
        try
        {
            ErrorText.Visibility = Visibility.Collapsed;

            var apiKey = string.IsNullOrEmpty(ApiKeyBox.Password) ? null : ApiKeyBox.Password;
            var models = ModelsBox.Text
                .Split(['\r', '\n'], StringSplitOptions.RemoveEmptyEntries | StringSplitOptions.TrimEntries)
                .Where(model => model.Length > 0)
                .Distinct(StringComparer.OrdinalIgnoreCase)
                .ToList();

            var providerType = (ProviderTypeBox.SelectedItem as ProviderTypeChoice)?.Value
                ?? ProviderTypes.OpenAiCompatible;

            var input = new ProviderEditorInput(
                _existing?.Id,
                NameBox.Text,
                BaseUrlBox.Text,
                apiKey,
                DefaultModelBox.Text,
                models,
                providerType);

            var result = await _viewModel.SaveProviderAsync(input);
            if (!result.Success)
            {
                ErrorText.Text = _localizer.GetProviderValidationMessage(result.ValidationError);
                ErrorText.Visibility = Visibility.Visible;
                args.Cancel = true;
            }
        }
        finally
        {
            deferral.Complete();
        }
    }

    private sealed record ProviderTypeChoice(string Value, string Label);
}
