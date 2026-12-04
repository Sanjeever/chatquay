#include "workspace.h"
#include <QtTest>
#include <QTemporaryDir>
using namespace cq;
class WorkspaceTest : public QObject {
    Q_OBJECT
private slots:
    void titleOwnership() {
        Workspace w(":memory:");
        const auto provider = w.saveProvider({{"name", "Local"}, {"base_url", "http://localhost/v1"},
            {"provider_type", "openai-compatible"}, {"default_model", "m"}}, {});
        const auto id = w.db.createChat();
        ConversationTitle original;
        w.prepareTurn(id, provider, "m", {}, compose("First topic", {}), -1, {}, &original);
        QVERIFY(!original.messageId.isEmpty());
        w.renameChat(id, "My title");
        QVERIFY(!w.applyTitle(id, original, "Suggested"));
        ConversationTitle next;
        w.prepareTurn(id, provider, "m", {}, compose("Second topic", {}), -1, {}, &next);
        QVERIFY(next.messageId.isEmpty());
        const auto other = w.db.createChat();
        ConversationTitle edited;
        w.prepareTurn(other, provider, "m", {}, compose("Old topic", {}), -1, {}, &edited);
        w.prepareTurn(other, provider, "m", {}, compose("Revised topic", {}), 0);
        QVERIFY(!w.applyTitle(other, edited, "Stale title"));
        QCOMPARE(w.db.query("select title from conversations where id=?", {id}).first().value("title"), "My title");
    }
    void exportConversation() {
        QTemporaryDir dir;
        Workspace w(dir.filePath("test.db"));
        const auto id = w.db.createChat();
        w.renameChat(id, "Notes");
        w.db.append(id, 1,
                    {QJsonObject{{"type", "document"}, {"Text", "~~~\n中文"}, {"FileName", "input.md"}}});
        w.db.append(id, 2, compose("Answer", {}), "model");
        const auto file = dir.filePath("result.md");
        w.exportMarkdown(id, file);
        QVERIFY_THROWS_EXCEPTION(std::runtime_error, w.exportMarkdown("missing", file));
        QFile saved(file);
        QVERIFY(saved.open(QIODevice::ReadOnly));
        QCOMPARE(
            QString::fromUtf8(saved.readAll()),
            "# Notes\n\n## User\n\ninput.md\n\n~~~~\n~~~\n中文\n~~~~\n\n## Assistant · model\n\nAnswer\n\n");
    }
    void snapshotAndEdit() {
        Workspace w(":memory:");
        Row p{{"name", "Local"},
              {"base_url", "http://localhost:8080/v1"},
              {"provider_type", "openai-compatible"},
              {"default_model", "m"}};
        w.saveProvider(p, {});
        auto provider = w.state().providers.first().value("id").toString();
        w.saveAssistant(
            {{"name", "Review"}, {"system_prompt", "be precise"}, {"context_token_limit", 16000}});
        auto a = w.state().assistants.first().value("id").toString();
        auto id = w.db.createChat();
        auto chat = w.prepareTurn(id, provider, "m", a, compose("first", {}), -1);
        QCOMPARE(chat.value("system_prompt"), "be precise");
        w.db.append(id, 2, compose("reply", {}));
        chat = w.prepareTurn(id, "other", "another", {}, compose("edited", {}), 0);
        QCOMPARE(chat.value("model_id"), "m");
        QCOMPARE(w.db.page(id, 10, 20).size(), 1);
        QCOMPARE(history(w.db, chat, Api::Chat).size(), 2);
        QVERIFY_THROWS_EXCEPTION(std::runtime_error, w.saveAssistant({{"name", "bad"}, {"temperature", 99}}));
        auto imageChat = w.db.createChat();
        QJsonArray image{QJsonObject{
            {"type", "image"}, {"MediaType", "image/png"}, {"DataUri", "data:image/png;base64,AQ=="}}};
        w.prepareTurn(imageChat, provider, "m", {}, image, -1);
        QCOMPARE(w.db.page(imageChat, 10, 1).size(), 1);
        w.prepareTurn(imageChat, provider, "m", {}, {}, 0, QList<int>{0});
        QCOMPARE(w.db.page(imageChat, 10, 1).first().value("content_json").toString(), compact(image));
        w.prepareTurn(imageChat, provider, "m", {}, compose("Without image", {}), 0, QList<int>{});
        QCOMPARE(w.db.page(imageChat, 10, 1).first().value("content_json").toString(), compact(compose("Without image", {})));
        auto source = w.db.createChat();
        w.prepareTurn(source, provider, "first", a, image, -1);
        w.db.append(source, 2, compose("original", {}), "first");
        const auto fork = w.forkChat(source, 0, "Alternative");
        w.saveAssistant({{"id", a}, {"name", "Changed"}, {"system_prompt", "new prompt"}});
        const auto snapshot = w.prepareTurn(fork, provider, "second", a, {}, -1);
        QCOMPARE(snapshot.value("system_prompt"), "be precise");
        QCOMPARE(snapshot.value("model_id"), "second");
        QCOMPARE(w.db.page(fork, 10, 10).size(), 1);
        QCOMPARE(w.db.page(fork, 10, 1).first().value("content_json").toString(), compact(image));
        QVERIFY(w.db.page(source, 10, 1).first().value("content_json").toString().contains("original"));
        QVERIFY_THROWS_EXCEPTION(std::runtime_error, w.forkChat(source, 999, "Missing"));
    }
};
QTEST_GUILESS_MAIN(WorkspaceTest)
#include "workspace_test.moc"
