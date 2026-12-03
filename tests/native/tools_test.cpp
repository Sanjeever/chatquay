#include "generation.h"
#include <QtTest>
#include <QJsonDocument>
#include <iostream>
using namespace cq;
class ToolsTest : public QObject {
    Q_OBJECT
private slots:
    void stdio() {
        std::atomic_bool stop = false;
        McpSession client(stop);
        auto list = client.start(QCoreApplication::applicationFilePath(), {"--fixture"});
        QCOMPARE(list.size(), 1);
        QCOMPARE(list.first().name, "mcp__my_tool");
        QVERIFY(client.call(list.first().name, {{"word", "hello"}}).contains("hello"));
    }
    void think() {
        Answer answer;
        answer.text = "a<think>想</think>b<think>c";
        auto p = answer.parts();
        QCOMPARE(p.first().toObject().value("Text").toString(), "想\nc");
        QCOMPARE(p.last().toObject().value("Text").toString(), "ab");
    }
};
static int fixture() {
    std::string line;
    while (std::getline(std::cin, line)) {
        auto msg = QJsonDocument::fromJson(QByteArray::fromStdString(line)).object();
        if (!msg.contains("id"))
            continue;
        QJsonObject result;
        auto method = msg.value("method");
        if (method == "initialize")
            result = {{"protocolVersion", "2025-11-25"},
                      {"capabilities", QJsonObject{{"tools", QJsonObject{}}}}};
        if (method == "tools/list")
            result["tools"] = QJsonArray{
                QJsonObject{{"name", "my.tool"}, {"inputSchema", QJsonObject{{"type", "object"}}}}};
        if (method == "tools/call")
            result["structuredContent"] = msg.value("params").toObject().value("arguments");
        std::cout << QJsonDocument(
                         QJsonObject{{"jsonrpc", "2.0"}, {"id", msg.value("id")}, {"result", result}})
                         .toJson(QJsonDocument::Compact)
                         .constData()
                  << std::endl;
    }
    return 0;
}
int main(int argc, char **argv) {
    QCoreApplication app(argc, argv);
    if (app.arguments().contains("--fixture"))
        return fixture();
    ToolsTest test;
    return QTest::qExec(&test, argc, argv);
}
#include "tools_test.moc"
