#include "tools.h"
#include "secrets.h"
#include <QDeadlineTimer>
#include <QJsonDocument>
#include <QRegularExpression>
#include <QTimeZone>
#include <QUrlQuery>
namespace cq {
using Obj = QJsonObject;
using Arr = QJsonArray;
static QByteArray json(const Obj &obj) { return QJsonDocument(obj).toJson(QJsonDocument::Compact); }
McpSession::~McpSession() {
    if (process.state() != QProcess::NotRunning) {
        process.closeWriteChannel();
        if (!process.waitForFinished(300)) {
            process.kill();
            process.waitForFinished(1000);
        }
    }
}
void McpSession::send(const Obj &message) {
    if (process.write(json(message) + '\n') < 0)
        throw std::runtime_error("MCP write failed");
}
Obj McpSession::request(const QString &method, const Obj &params) {
    const int id = ++serial;
    send({{"jsonrpc", "2.0"}, {"id", id}, {"method", method}, {"params", params}});
    QDeadlineTimer deadline(30000);
    while (!deadline.hasExpired()) {
        if (stop)
            throw Stopped{};
        if (process.bytesAvailable() > 8 * 1024 * 1024)
            throw std::runtime_error("MCP response too large");
        if (!process.canReadLine()) {
            if (process.state() == QProcess::NotRunning)
                throw std::runtime_error("MCP server exited");
            process.waitForReadyRead(50);
            continue;
        }
        const auto response = QJsonDocument::fromJson(process.readLine()).object();
        if (response.value("jsonrpc") != "2.0")
            throw std::runtime_error("Invalid MCP response");
        if (response.contains("method")) {
            if (response.contains("id")) {
                Obj answer{{"jsonrpc", "2.0"}, {"id", response.value("id")}};
                if (response.value("method") == "ping")
                    answer["result"] = Obj{};
                else
                    answer["error"] = Obj{{"code", -32601}, {"message", "Method not found"}};
                send(answer);
            }
            continue;
        }
        if (response.value("id").toInt(-1) != id)
            continue;
        if (!response.value("result").isObject())
            throw std::runtime_error("MCP request failed");
        return response.value("result").toObject();
    }
    throw std::runtime_error("MCP request timed out");
}
QList<Tool> McpSession::start(const QString &program, const QStringList &args) {
    process.setStandardErrorFile(QProcess::nullDevice());
    process.start(program, args);
    if (!process.waitForStarted(3000))
        throw std::runtime_error("Cannot start MCP server");
    auto hello = request("initialize", {{"protocolVersion", "2025-11-25"},
                                        {"capabilities", Obj{}},
                                        {"clientInfo", Obj{{"name", "ChatQuay"}, {"version", "0.3"}}}});
    static const QStringList versions{"2024-11-05", "2025-03-26", "2025-06-18", "2025-11-25"};
    if (!versions.contains(hello.value("protocolVersion").toString()))
        throw std::runtime_error("Unsupported MCP version");
    send({{"jsonrpc", "2.0"}, {"method", "notifications/initialized"}});
    QList<Tool> tools;
    if (!hello.value("capabilities").toObject().contains("tools"))
        return tools;
    QString cursor;
    QSet<QString> seen;
    do {
        auto page = request("tools/list", cursor.isEmpty() ? Obj{} : Obj{{"cursor", cursor}});
        for (auto value : page.value("tools").toArray()) {
            auto item = value.toObject();
            auto original = item.value("name").toString();
            auto exposed = "mcp__" + QString(original).replace(QRegularExpression("[^a-zA-Z0-9_-]"), "_");
            if (names.contains(exposed) || original.isEmpty())
                throw std::runtime_error("Invalid MCP tool name");
            names.insert(exposed, original);
            tools.append(
                {exposed, item.value("description").toString(), item.value("inputSchema").toObject()});
        }
        cursor = page.value("nextCursor").toString();
        if (seen.contains(cursor))
            throw std::runtime_error("Invalid MCP pagination");
        seen.insert(cursor);
    } while (!cursor.isEmpty());
    return tools;
}
QString McpSession::call(const QString &name, const Obj &args) {
    if (!names.contains(name))
        return json({{"error", "Unknown tool"}});
    return QString::fromUtf8(json(request("tools/call", {{"name", names.value(name)}, {"arguments", args}})))
        .left(32000);
}
ToolBox::ToolBox(const Row &settings, Transport &network, const std::atomic_bool &stop)
    : searchProvider(settings.value("web_search_provider").toString()), network(network), mcp(stop) {
    available.append({"get_current_time",
                      "Get the current local and UTC date and time.",
                      {{"type", "object"}, {"properties", Obj{}}}});
    if (searchProvider == "brave" || searchProvider == "tavily")
        available.append({"web_search",
                          "Search the web for a query.",
                          {{"type", "object"},
                           {"properties", Obj{{"query", Obj{{"type", "string"}}}}},
                           {"required", Arr{"query"}}}});
    if (settings.value("mcp_enabled") == "true") {
        QStringList args;
        for (auto v : parseArray(settings.value("mcp_arguments_json", "[]").toString()))
            args.append(v.toString());
        available.append(mcp.start(settings.value("mcp_command").toString(), args));
    }
}
QString ToolBox::execute(const Call &call) {
    auto parsed = QJsonDocument::fromJson(call.arguments.toUtf8());
    if (!parsed.isObject())
        return json({{"error", "Invalid tool arguments"}});
    if (call.name == "get_current_time") {
        auto now = QDateTime::currentDateTime();
        return json({{"local", now.toString(Qt::ISODate)},
                     {"utc", now.toUTC().toString(Qt::ISODate)},
                     {"time_zone", QString::fromUtf8(QTimeZone::systemTimeZoneId())}});
    }
    if (call.name == "web_search" && (searchProvider == "brave" || searchProvider == "tavily"))
        return search(parsed.object().value("query").toString().trimmed());
    return mcp.call(call.name, parsed.object());
}
QString ToolBox::search(const QString &query) {
    if (query.isEmpty())
        return json({{"error", "Missing query"}});
    auto key = secrets::read("websearch:" + searchProvider);
    if (key.isEmpty())
        return json({{"error", "Missing web search key"}});
    QByteArray data;
    if (searchProvider == "brave") {
        QUrl url("https://api.search.brave.com/res/v1/web/search");
        QUrlQuery params;
        params.addQueryItem("q", query);
        params.addQueryItem("count", "5");
        url.setQuery(params);
        QNetworkRequest req(url);
        req.setRawHeader("X-Subscription-Token", key.toUtf8());
        data = network.exchange(req);
    } else {
        auto req = Transport::request(Api::Chat, QUrl("https://api.tavily.com/search"), key);
        data = network.exchange(req, json({{"query", query}, {"max_results", 5}}));
    }
    auto doc = QJsonDocument::fromJson(data);
    if (!doc.isObject())
        throw std::runtime_error("Invalid search response");
    auto results = searchProvider == "brave" ? doc.object().value("web").toObject().value("results")
                                             : doc.object().value("results");
    Arr list;
    for (auto item : results.toArray()) {
        auto r = item.toObject();
        list.append(
            Obj{{"title", r.value("title")},
                {"url", r.value("url")},
                {"snippet",
                 r.value(searchProvider == "brave" ? "description" : "content").toString().left(2000)}});
        if (list.size() == 5)
            break;
    }
    return json({{"query", query}, {"results", list}});
}
} // namespace cq
