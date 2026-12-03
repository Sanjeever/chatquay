#pragma once
#include "protocol.h"
#include <QNetworkAccessManager>
#include <atomic>
namespace cq {
class Stopped {};
class Transport {
public:
    explicit Transport(const std::atomic_bool &stop) : stop(stop) {}
    QByteArray exchange(QNetworkRequest request, const QByteArray &body = {},
                        const std::function<void(QByteArrayView)> &sink = {});
    Round stream(Api api, const QUrl &url, const QString &key, const QJsonObject &body, const Delta &delta);
    static QNetworkRequest request(Api api, const QUrl &url, const QString &key);

private:
    const std::atomic_bool &stop;
    QNetworkAccessManager network;
};
} // namespace cq
