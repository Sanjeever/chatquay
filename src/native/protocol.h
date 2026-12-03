#pragma once
#include "store.h"
#include <QJsonObject>
#include <QMap>
#include <QUrl>

namespace cq {
enum class Api { Chat, Responses, Messages };
Api apiFor(const QString &type);
QUrl endpoint(const QString &base, Api api, bool models = false);
struct Tool {
    QString name, description;
    QJsonObject schema;
};
struct Call {
    QString id, name, arguments;
};
using Delta = std::function<void(const QString &text, const QString &reasoning)>;
QJsonArray history(Store &db, const Row &chat, Api api);
QJsonObject requestBody(Api api, const Row &chat, const QJsonArray &input, const QList<Tool> &tools,
                        const QString &effort);
struct Round {
    QString text, reasoning;
    QMap<int, Call> calls;
    QJsonArray outputItems;
    QMap<int, QJsonObject> blocks;
    Row usage;
    bool completed = false;
    void consume(Api api, const QByteArray &data, const Delta &notify);
    void replay(Api api, QJsonArray &input, const QStringList &results) const;
};

class Sse {
public:
    explicit Sse(std::function<void(const QByteArray &)> receive) : receive(std::move(receive)) {}
    void feed(QByteArrayView bytes);
    void finish();

private:
    void endLine();
    std::function<void(const QByteArray &)> receive;
    QByteArray line, data;
    bool skipLf = false;
    bool firstLine = true;
};
} // namespace cq
