using Avalonia.Controls;
using Avalonia.Interactivity;

namespace ChatQuay.App.Dialogs;

public sealed partial class TextPromptDialog : Window
{
    public TextPromptDialog() => InitializeComponent();

    public static Task<string?> ShowAsync(
        Window owner,
        string title,
        string label,
        string initialValue,
        string primaryText,
        string cancelText,
        bool multiline = false)
    {
        var dialog = new TextPromptDialog
        {
            Title = title,
        };

        dialog.TitleText.Text = title;
        dialog.LabelText.Text = label;
        dialog.LabelText.IsVisible = label.Length > 0;
        dialog.ValueBox.Text = initialValue;
        dialog.ValueBox.AcceptsReturn = multiline;
        dialog.ValueBox.MinHeight = multiline ? 140 : 0;
        dialog.PrimaryButton.Content = primaryText;
        dialog.CancelButton.Content = cancelText;

        dialog.Opened += (_, _) =>
        {
            dialog.ValueBox.Focus();
            dialog.ValueBox.CaretIndex = dialog.ValueBox.Text?.Length ?? 0;
        };

        return dialog.ShowDialog<string?>(owner);
    }

    private void Primary_Click(object? sender, RoutedEventArgs e) => Close(ValueBox.Text ?? string.Empty);

    private void Cancel_Click(object? sender, RoutedEventArgs e) => Close(null);
}
