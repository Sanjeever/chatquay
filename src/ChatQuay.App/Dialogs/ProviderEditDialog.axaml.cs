using Avalonia.Controls;
using Avalonia.Interactivity;
using ChatQuay.App.Services;
using ChatQuay.App.ViewModels;
using ChatQuay.Core.Models;

namespace ChatQuay.App.Dialogs;

public sealed partial class ProviderEditDialog : Window
{
    private readonly ILocalizer _localizer;
    private readonly SettingsViewModel _viewModel;
    private readonly ProviderConfig? _existing;

    public ProviderEditDialog(
        ILocalizer localizer,
        SettingsViewModel viewModel,
        ProviderConfig? existing)
    {
        _localizer = localizer;
        _viewModel = viewModel;
        _existing = existing;

        InitializeComponent();

        Title = TitleText.Text = localizer.Get(
            existing is null ? "ProviderDialogAddTitle" : "ProviderDialogEditTitle");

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
            ApiKeyHint.IsVisible = true;
        }
    }

    private async void Save_Click(object? sender, RoutedEventArgs e)
    {
        ErrorText.IsVisible = false;
        SaveButton.IsEnabled = false;

        try
        {
            var apiKey = string.IsNullOrEmpty(ApiKeyBox.Text) ? null : ApiKeyBox.Text;
            var models = (ModelsBox.Text ?? string.Empty)
                .Split(['\r', '\n'], StringSplitOptions.RemoveEmptyEntries | StringSplitOptions.TrimEntries)
                .Where(model => model.Length > 0)
                .Distinct(StringComparer.OrdinalIgnoreCase)
                .ToList();

            var providerType = (ProviderTypeBox.SelectedItem as ProviderTypeChoice)?.Value
                ?? ProviderTypes.OpenAiCompatible;

            var input = new ProviderEditorInput(
                _existing?.Id,
                NameBox.Text ?? string.Empty,
                BaseUrlBox.Text ?? string.Empty,
                apiKey,
                DefaultModelBox.Text ?? string.Empty,
                models,
                providerType);

            var result = await _viewModel.SaveProviderAsync(input);
            if (!result.Success)
            {
                ErrorText.Text = _localizer.GetProviderValidationMessage(result.ValidationError);
                ErrorText.IsVisible = true;
                return;
            }

            Close(true);
        }
        catch (Exception ex)
        {
            CrashDiagnostics.Write(ex, "Provider dialog");
            ErrorText.Text = _localizer.Get("ErrorUnexpected");
            ErrorText.IsVisible = true;
        }
        finally
        {
            SaveButton.IsEnabled = true;
        }
    }

    private void Cancel_Click(object? sender, RoutedEventArgs e) => Close(false);

    private sealed record ProviderTypeChoice(string Value, string Label);
}
