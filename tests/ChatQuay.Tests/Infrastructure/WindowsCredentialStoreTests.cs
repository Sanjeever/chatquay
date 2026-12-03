using ChatQuay.Infrastructure.Security;

namespace ChatQuay.Tests.Infrastructure;

public sealed class WindowsCredentialStoreTests
{
    [Fact]
    public async Task RoundTripsAndDeletesSecret()
    {
        if (!OperatingSystem.IsWindows())
        {
            return;
        }

        var store = new WindowsCredentialStore();
        var key = "integration-test:" + Guid.NewGuid().ToString("N");

        try
        {
            Assert.Null(await store.GetAsync(key));

            await store.SetAsync(key, "dummy-secret-value");
            Assert.Equal("dummy-secret-value", await store.GetAsync(key));
        }
        finally
        {
            await store.DeleteAsync(key);
        }

        Assert.Null(await store.GetAsync(key));
    }
}
