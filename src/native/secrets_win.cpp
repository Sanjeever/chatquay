#include "secrets.h"
#include <windows.h>
#include <wincred.h>
#include <stdexcept>

namespace cq::secrets {
QString read(const QString &key) {
    const auto name = ("ChatQuay/" + key).toStdWString();
    PCREDENTIALW cred = nullptr;
    if (!CredReadW(name.c_str(), CRED_TYPE_GENERIC, 0, &cred)) {
        if (GetLastError() == ERROR_NOT_FOUND)
            return {};
        throw std::runtime_error("Credential read failed");
    }
    auto value = QString::fromUtf16(reinterpret_cast<const char16_t *>(cred->CredentialBlob),
                                    cred->CredentialBlobSize / 2);
    CredFree(cred);
    return value;
}
void write(const QString &key, const QString &value) {
    auto name = ("ChatQuay/" + key).toStdWString();
    auto data = value.toStdWString();
    CREDENTIALW cred{};
    cred.Type = CRED_TYPE_GENERIC;
    cred.TargetName = name.data();
    cred.Persist = CRED_PERSIST_LOCAL_MACHINE;
    cred.CredentialBlob = reinterpret_cast<LPBYTE>(data.data());
    cred.CredentialBlobSize = static_cast<DWORD>(data.size() * sizeof(wchar_t));
    if (!CredWriteW(&cred, 0))
        throw std::runtime_error("Credential write failed");
}
void remove(const QString &key) {
    const auto name = ("ChatQuay/" + key).toStdWString();
    if (!CredDeleteW(name.c_str(), CRED_TYPE_GENERIC, 0) && GetLastError() != ERROR_NOT_FOUND)
        throw std::runtime_error("Credential delete failed");
}
} // namespace cq::secrets
