using System.Runtime.InteropServices;
using System.Runtime.Versioning;
using System.Text;
using ChatQuay.Core.Abstractions;

namespace ChatQuay.Infrastructure.Security;

/// <summary>
/// Stores secrets in the macOS Keychain as generic password items. No secret is
/// ever written to SQLite or logs by this class.
/// </summary>
[SupportedOSPlatform("macos")]
public sealed class MacKeychainStore : ISecretStore
{
    private const string CoreFoundationPath =
        "/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation";
    private const string SecurityPath =
        "/System/Library/Frameworks/Security.framework/Security";
    private const uint Utf8Encoding = 0x08000100;
    private const int ErrSecSuccess = 0;
    private const int ErrSecItemNotFound = -25300;
    private const string ServicePrefix = "ChatQuay/";
    private const string AccountName = "ChatQuay";
    private const string AfterFirstUnlock = "ck";

    private static readonly IntPtr CoreFoundation = DlOpen(CoreFoundationPath);
    private static readonly IntPtr KeyCallbacks = Dlsym(CoreFoundation, "kCFTypeDictionaryKeyCallBacks");
    private static readonly IntPtr ValueCallbacks = Dlsym(CoreFoundation, "kCFTypeDictionaryValueCallBacks");
    private static readonly IntPtr BooleanTrue = Marshal.ReadIntPtr(Dlsym(CoreFoundation, "kCFBooleanTrue"));

    public Task<string?> GetAsync(string key, CancellationToken cancellationToken = default) =>
        Task.Run(() => Get(key, cancellationToken), cancellationToken);

    public Task SetAsync(string key, string secret, CancellationToken cancellationToken = default) =>
        Task.Run(() => Set(key, secret, cancellationToken), cancellationToken);

    public Task DeleteAsync(string key, CancellationToken cancellationToken = default) =>
        Task.Run(() => Delete(key, cancellationToken), cancellationToken);

    private static string? Get(string key, CancellationToken cancellationToken)
    {
        cancellationToken.ThrowIfCancellationRequested();

        using var classKey = Str("class");
        using var classValue = Str("genp");
        using var serviceKey = Str("svce");
        using var serviceValue = Str(ServicePrefix + key);
        using var accountKey = Str("acct");
        using var accountValue = Str(AccountName);
        using var returnDataKey = Str("r_Data");
        using var matchLimitKey = Str("m_Limit");
        using var matchLimitValue = Str("m_LimitOne");

        using var query = Dictionary(
            [classKey.Handle, serviceKey.Handle, accountKey.Handle, returnDataKey.Handle, matchLimitKey.Handle],
            [classValue.Handle, serviceValue.Handle, accountValue.Handle, BooleanTrue, matchLimitValue.Handle]);

        var status = SecItemCopyMatching(query.Handle, out var result);
        if (status == ErrSecItemNotFound)
        {
            return null;
        }

        if (result == IntPtr.Zero)
        {
            return null;
        }

        if (status != ErrSecSuccess)
        {
            throw new InvalidOperationException(
                $"Failed to read a secret from the macOS Keychain (status {status}).");
        }

        try
        {
            var length = CFDataGetLength(result);
            if (length == 0)
            {
                return null;
            }

            var bytes = new byte[(int)length];
            Marshal.Copy(CFDataGetBytePtr(result), bytes, 0, bytes.Length);
            return Encoding.UTF8.GetString(bytes);
        }
        finally
        {
            if (result != IntPtr.Zero)
            {
                CFRelease(result);
            }
        }
    }

    private static void Set(string key, string secret, CancellationToken cancellationToken)
    {
        cancellationToken.ThrowIfCancellationRequested();
        Delete(key, cancellationToken);

        using var classKey = Str("class");
        using var classValue = Str("genp");
        using var serviceKey = Str("svce");
        using var serviceValue = Str(ServicePrefix + key);
        using var accountKey = Str("acct");
        using var accountValue = Str(AccountName);
        using var valueDataKey = Str("vdat");
        using var valueData = Data(Encoding.UTF8.GetBytes(secret));
        using var accessibleKey = Str("pdmn");
        using var accessibleValue = Str(AfterFirstUnlock);

        using var attributes = Dictionary(
            [classKey.Handle, serviceKey.Handle, accountKey.Handle, valueDataKey.Handle, accessibleKey.Handle],
            [classValue.Handle, serviceValue.Handle, accountValue.Handle, valueData.Handle, accessibleValue.Handle]);

        var status = SecItemAdd(attributes.Handle, IntPtr.Zero);
        if (status != ErrSecSuccess)
        {
            throw new InvalidOperationException(
                $"Failed to write a secret to the macOS Keychain (status {status}).");
        }
    }

    private static void Delete(string key, CancellationToken cancellationToken)
    {
        cancellationToken.ThrowIfCancellationRequested();

        using var classKey = Str("class");
        using var classValue = Str("genp");
        using var serviceKey = Str("svce");
        using var serviceValue = Str(ServicePrefix + key);
        using var accountKey = Str("acct");
        using var accountValue = Str(AccountName);

        using var query = Dictionary(
            [classKey.Handle, serviceKey.Handle, accountKey.Handle],
            [classValue.Handle, serviceValue.Handle, accountValue.Handle]);

        var status = SecItemDelete(query.Handle);
        if (status == ErrSecSuccess || status == ErrSecItemNotFound)
        {
            return;
        }

        throw new InvalidOperationException(
            $"Failed to delete a secret from the macOS Keychain (status {status}).");
    }

    private static CfString Str(string value) =>
        new(CFStringCreateWithCString(IntPtr.Zero, value, Utf8Encoding));

    private static CfData Data(byte[] bytes) =>
        new(CFDataCreate(IntPtr.Zero, bytes, bytes.Length));

    private static CfDictionary Dictionary(IntPtr[] keys, IntPtr[] values) =>
        new(CFDictionaryCreate(
            IntPtr.Zero,
            keys,
            values,
            keys.Length,
            KeyCallbacks,
            ValueCallbacks));

    private static IntPtr DlOpen(string path)
    {
        var handle = dlopen(path, 2);
        if (handle == IntPtr.Zero)
        {
            throw new PlatformNotSupportedException($"Unable to load {path}.");
        }

        return handle;
    }

    private static IntPtr Dlsym(IntPtr handle, string symbol)
    {
        var pointer = dlsym(handle, symbol);
        if (pointer == IntPtr.Zero)
        {
            throw new PlatformNotSupportedException($"Unable to resolve {symbol}.");
        }

        return pointer;
    }

    private sealed class CfString(IntPtr handle) : IDisposable
    {
        public IntPtr Handle { get; } = handle;

        public void Dispose()
        {
            if (Handle != IntPtr.Zero)
            {
                CFRelease(Handle);
            }
        }
    }

    private sealed class CfData(IntPtr handle) : IDisposable
    {
        public IntPtr Handle { get; } = handle;

        public void Dispose()
        {
            if (Handle != IntPtr.Zero)
            {
                CFRelease(Handle);
            }
        }
    }

    private sealed class CfDictionary(IntPtr handle) : IDisposable
    {
        public IntPtr Handle { get; } = handle;

        public void Dispose()
        {
            if (Handle != IntPtr.Zero)
            {
                CFRelease(Handle);
            }
        }
    }

    [DllImport("/usr/lib/libSystem.dylib")]
    private static extern IntPtr dlopen(string path, int mode);

    [DllImport("/usr/lib/libSystem.dylib")]
    private static extern IntPtr dlsym(IntPtr handle, string symbol);

    [DllImport(CoreFoundationPath, CharSet = CharSet.Ansi)]
    private static extern IntPtr CFStringCreateWithCString(
        IntPtr allocator,
        [MarshalAs(UnmanagedType.LPUTF8Str)] string value,
        uint encoding);

    [DllImport(CoreFoundationPath)]
    private static extern IntPtr CFDataCreate(IntPtr allocator, byte[] bytes, nint length);

    [DllImport(CoreFoundationPath)]
    private static extern IntPtr CFDataGetBytePtr(IntPtr data);

    [DllImport(CoreFoundationPath)]
    private static extern nint CFDataGetLength(IntPtr data);

    [DllImport(CoreFoundationPath)]
    private static extern IntPtr CFDictionaryCreate(
        IntPtr allocator,
        IntPtr[] keys,
        IntPtr[] values,
        nint count,
        IntPtr keyCallbacks,
        IntPtr valueCallbacks);

    [DllImport(CoreFoundationPath)]
    private static extern void CFRelease(IntPtr value);

    [DllImport(SecurityPath)]
    private static extern int SecItemCopyMatching(IntPtr query, out IntPtr result);

    [DllImport(SecurityPath)]
    private static extern int SecItemAdd(IntPtr attributes, IntPtr result);

    [DllImport(SecurityPath)]
    private static extern int SecItemDelete(IntPtr query);
}
