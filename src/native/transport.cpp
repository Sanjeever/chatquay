#include "transport.h"
#include <QEventLoop>
#include <QNetworkReply>
#include <QTimer>
#include <QJsonDocument>
namespace cq {
QNetworkRequest Transport::request(Api api, const QUrl &url, const QString &key) {
    QNetworkRequest req(url);
    req.setHeader(QNetworkRequest::ContentTypeHeader, "application/json");
    req.setAttribute(QNetworkRequest::RedirectPolicyAttribute, QNetworkRequest::ManualRedirectPolicy);
    if (api == Api::Messages) {
        req.setRawHeader("anthropic-version", "2023-06-01");
        if (!key.isEmpty())
            req.setRawHeader("x-api-key", key.toUtf8());
    } else if (!key.isEmpty())
        req.setRawHeader("Authorization", "Bearer " + key.toUtf8());
    return req;
}
QByteArray Transport::exchange(QNetworkRequest req, const QByteArray &body,
                               const std::function<void(QByteArrayView)> &sink) {
    if (stop)
        throw Stopped{};
    req.setAttribute(QNetworkRequest::RedirectPolicyAttribute, QNetworkRequest::ManualRedirectPolicy);
    req.setTransferTimeout(120000);
    std::unique_ptr<QNetworkReply> reply(body.isEmpty() ? network.get(req) : network.post(req, body));
    reply->setReadBufferSize(256 * 1024);
    QEventLoop loop;
    QByteArray output;
    std::exception_ptr problem;
    auto read = [&] {
        auto bytes = reply->readAll();
        int status = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
        if (status < 200 || status >= 300 || bytes.isEmpty() || problem)
            return;
        try {
            if (sink)
                sink(bytes);
            else {
                output.append(bytes);
                if (output.size() > 16 * 1024 * 1024)
                    throw std::runtime_error("Response too large");
            }
        } catch (...) {
            problem = std::current_exception();
            reply->abort();
        }
    };
    QObject::connect(reply.get(), &QIODevice::readyRead, &loop, read);
    QObject::connect(reply.get(), &QNetworkReply::finished, &loop, &QEventLoop::quit);
    QTimer poll;
    QObject::connect(&poll, &QTimer::timeout, &loop, [&] {
        if (stop)
            reply->abort();
    });
    poll.start(50);
    if (!reply->isFinished())
        loop.exec();
    if (stop)
        throw Stopped{};
    if (reply->isOpen())
        read();
    if (problem)
        std::rethrow_exception(problem);
    auto status = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
    if (status == 401 || status == 403)
        throw std::runtime_error("Authentication failed");
    if (status == 429)
        throw std::runtime_error("Rate limit reached");
    if (status && (status < 200 || status >= 300))
        throw std::runtime_error("Provider rejected the request");
    if (reply->error() != QNetworkReply::NoError)
        throw std::runtime_error("Network request failed");
    return output;
}
Round Transport::stream(Api api, const QUrl &url, const QString &key, const QJsonObject &body,
                        const Delta &delta) {
    Round round;
    Sse parser([&](const QByteArray &data) { round.consume(api, data, delta); });
    auto req = request(api, url, key);
    req.setRawHeader("Accept", "text/event-stream");
    exchange(req, QJsonDocument(body).toJson(QJsonDocument::Compact),
             [&](QByteArrayView b) { parser.feed(b); });
    parser.finish();
    if (!round.completed)
        throw std::runtime_error("Incomplete provider stream");
    return round;
}
} // namespace cq
