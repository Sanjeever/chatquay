#include "secrets.h"
#import <Foundation/Foundation.h>
#import <Security/Security.h>
#include <stdexcept>
namespace cq::secrets {
static NSMutableDictionary *item(const QString &key) {
    return [@{
        (__bridge id)kSecClass : (__bridge id)kSecClassGenericPassword,
        (__bridge id)kSecAttrService : [@"ChatQuay/" stringByAppendingString:key.toNSString()],
        (__bridge id)kSecAttrAccount : @"ChatQuay"
    } mutableCopy];
}
static void check(OSStatus status) {
    if (status != errSecSuccess)
        throw std::runtime_error("Keychain operation failed");
}
QString read(const QString &key) {
    auto query = item(key);
    query[(__bridge id)kSecReturnData] = @YES;
    CFTypeRef output = nullptr;
    auto status = SecItemCopyMatching((__bridge CFDictionaryRef)query, &output);
    if (status == errSecItemNotFound)
        return {};
    check(status);
    NSData *data = CFBridgingRelease(output);
    return QString::fromUtf8(static_cast<const char *>(data.bytes), data.length);
}
void write(const QString &key, const QString &value) {
    auto query = item(key);
    auto bytes = value.toUtf8();
    NSData *data = [NSData dataWithBytes:bytes.constData() length:bytes.size()];
    NSDictionary *attrs = @{(__bridge id)kSecValueData : data};
    auto status = SecItemUpdate((__bridge CFDictionaryRef)query, (__bridge CFDictionaryRef)attrs);
    if (status == errSecItemNotFound) {
        [query addEntriesFromDictionary:attrs];
        query[(__bridge id)kSecAttrAccessible] = (__bridge id)kSecAttrAccessibleAfterFirstUnlock;
        status = SecItemAdd((__bridge CFDictionaryRef)query, nullptr);
    }
    check(status);
}
void remove(const QString &key) {
    auto status = SecItemDelete((__bridge CFDictionaryRef)item(key));
    if (status != errSecItemNotFound)
        check(status);
}
} // namespace cq::secrets
