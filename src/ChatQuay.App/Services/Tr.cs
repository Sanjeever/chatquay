using Avalonia.Markup.Xaml;

namespace ChatQuay.App.Services;

/// <summary>
/// XAML markup extension that resolves a localized resource key, for example
/// <c>{loc:Tr SaveButton.Content}</c>.
/// </summary>
public sealed class Tr : MarkupExtension
{
    public Tr()
    {
    }

    public Tr(string key) => Key = key;

    public string Key { get; set; } = string.Empty;

    public override object ProvideValue(IServiceProvider serviceProvider) =>
        LocalizationProvider.Get(Key);
}
