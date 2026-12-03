using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Data;

namespace ChatQuay.App.Converters;

/// <summary>
/// Converts a boolean to <see cref="Visibility"/>. Set <see cref="Invert"/>
/// to show an element when the value is false.
/// </summary>
public sealed class BoolToVisibilityConverter : IValueConverter
{
    public bool Invert { get; set; }

    public object Convert(object value, Type targetType, object parameter, string language)
    {
        var flag = value is bool boolean && boolean;
        if (Invert)
        {
            flag = !flag;
        }

        return flag ? Visibility.Visible : Visibility.Collapsed;
    }

    public object ConvertBack(object value, Type targetType, object parameter, string language) =>
        throw new NotSupportedException();
}
