#include "workspace.h"
#include <QtTest>
using namespace cq;
class WorkspaceTest : public QObject {
    Q_OBJECT
private slots:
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
    }
};
QTEST_GUILESS_MAIN(WorkspaceTest)
#include "workspace_test.moc"
