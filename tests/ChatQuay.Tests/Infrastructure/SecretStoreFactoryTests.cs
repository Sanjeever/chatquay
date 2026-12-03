using ChatQuay.Infrastructure.Security;

namespace ChatQuay.Tests.Infrastructure;

public sealed class SecretStoreFactoryTests
{
    [Fact]
    public void CreatesStoreForCurrentPlatform()
    {
        if (!OperatingSystem.IsWindows() && !OperatingSystem.IsMacOS())
        {
            Assert.Throws<PlatformNotSupportedException>(() => SecretStoreFactory.Create());
            return;
        }

        var store = SecretStoreFactory.Create();

        if (OperatingSystem.IsWindows())
        {
            Assert.IsType<WindowsCredentialStore>(store);
        }
        else
        {
            Assert.IsType<MacKeychainStore>(store);
        }
    }
}
