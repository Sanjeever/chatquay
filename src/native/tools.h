#pragma once
#include "transport.h"
#include <QProcess>
namespace cq {
class McpSession {
public:
    explicit McpSession(const std::atomic_bool &stop) : stop(stop) {}
    ~McpSession();
    QList<Tool> start(const QString &program, const QStringList &args);
    QString call(const QString &name, const QJsonObject &args);

private:
    const std::atomic_bool &stop;
    QProcess process;
    QMap<QString, QString> names;
    int serial = 0;
    void send(const QJsonObject &message);
    QJsonObject request(const QString &method, const QJsonObject &params);
};
class ToolBox {
public:
    ToolBox(const Row &settings, Transport &network, const std::atomic_bool &stop);
    QList<Tool> available;
    QString execute(const Call &call);

private:
    QString search(const QString &query);
    QString searchProvider;
    Transport &network;
    McpSession mcp;
};
} // namespace cq
