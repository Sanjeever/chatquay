#include "store.h"
#include <QTemporaryDir>
#include <QJsonObject>
#include <QtTest>
using namespace cq;

class StoreTest : public QObject {
    Q_OBJECT
private slots:
    void roundTrip() {
        QTemporaryDir dir;
        auto file = dir.filePath("chatquay.db");
        QString id;
        {
            Store s(file);
            id = s.createChat();
            s.transaction([&] {
                s.append(id, 1, {QJsonObject{{"type", "text"}, {"Text", "你好"}}});
                s.append(id, 2, {QJsonObject{{"type", "reasoning"}, {"Text", "inspect"}}}, "m",
                         {{"total_tokens", 7}});
            });
            s.setSetting("language", "zh-CN");
        }
        Store s(file);
        QCOMPARE(s.settings().value("language"), "zh-CN");
        const auto latest = s.page(id, 100, 1).first();
        QCOMPARE(latest.value("total_tokens").toInt(), 7);
        auto older = s.page(id, latest.value("sequence").toInt(), 1).first();
        QCOMPARE(
            parseArray(older.value("content_json").toString()).first().toObject().value("Text").toString(),
            "你好");
        s.query("delete from conversations where id=?", {id});
        QVERIFY(s.page(id, 100, 10).isEmpty());
    }
    void upgradeLegacy() {
        QTemporaryDir dir;
        auto file = dir.filePath("old.db");
        {
            Store s(file);
            s.query("insert into settings values('keep','old')");
            const auto chat = s.createChat();
            s.append(chat, 1, {QJsonObject{{"type", "text"}, {"Text", "检查 history_id"}}});
            s.query("drop trigger index_message_insert");
            s.query("drop trigger index_message_update");
            s.query("drop table message_bodies");
            s.query("drop index ix_conversation_history");
            s.query("alter table conversations drop column pinned");
            s.query("delete from __EFMigrationsHistory where MigrationId >= '20261203085330'");
            s.query("alter table conversations drop column context_token_limit");
            s.query("alter table assistants drop column context_token_limit");
        }
        Store s(file);
        QCOMPARE(s.settings().value("keep"), "old");
        QCOMPARE(s.query("select * from __EFMigrationsHistory").size(), 4);
        QCOMPARE(s.search("检查", 10).size(), 1);
        QCOMPARE(s.search("HISTORY_ID", 10).size(), 1);
        QCOMPARE(s.search("history%d", 10).size(), 0);
        s.query("select context_token_limit from assistants");
    }
};
QTEST_GUILESS_MAIN(StoreTest)
#include "store_test.moc"
