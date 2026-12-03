using Avalonia.Controls;
using Avalonia.Interactivity;

namespace ChatQuay.App.Dialogs;

public sealed partial class ConfirmDialog : Window
{
    public ConfirmDialog() => InitializeComponent();

    public static Task<bool> ShowAsync(
        Window owner,
        string title,
        string message,
        string primaryText,
        string cancelText)
    {
        var dialog = new ConfirmDialog
        {
            Title = title,
        };

        dialog.TitleText.Text = title;
        dialog.MessageText.Text = message;
        dialog.PrimaryButton.Content = primaryText;
        dialog.CancelButton.Content = cancelText;

        return dialog.ShowDialog<bool>(owner);
    }

    private void Primary_Click(object? sender, RoutedEventArgs e) => Close(true);

    private void Cancel_Click(object? sender, RoutedEventArgs e) => Close(false);
}
