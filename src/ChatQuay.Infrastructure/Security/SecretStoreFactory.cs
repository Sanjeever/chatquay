using ChatQuay.Core.Abstractions;

namespace ChatQuay.Infrastructure.Security;

/// <summary>
/// Creates the platform secret store: Windows Credential Manager on Windows
/// and the Keychain on macOS.
/// </summary>
public static class SecretStoreFactory
{
    public static ISecretStore Create()
    {
        if (OperatingSystem.IsWindows())
        {
            return new WindowsCredentialStore();
        }

        if (OperatingSystem.IsMacOS())
        {
            return new MacKeychainStore();
        }

        throw new PlatformNotSupportedException("ChatQuay supports Windows and macOS.");
    }
}
