#include "store.h"
#include <QTemporaryDir>
#include <QJsonObject>
#include <QtTest>
using namespace cq;

class StoreTest : public QObject {
    Q_OBJECT
private slots:
    void historyOrderAndEdits() {
        Store db(":memory:");
        for (int i = 0; i < 70; ++i) db.createChat();
        const auto pin = db.createChat();
        db.query("update conversations set updated_at=100");
        db.query("update conversations set pinned=1,updated_at=1 where id=?", {pin});
        const auto first = db.chatSummaries(64);
        QCOMPARE(first.size(), 64);
        QCOMPARE(first.first().value("id"), pin);
        const auto rest = db.chatSummaries(64, first.last());
        QCOMPARE(rest.size(), 7);
        QVERIFY(rest.first().value("id").toString() > first.last().value("id").toString());
        const auto msg = db.append(pin, 1, {QJsonObject{{"type", "text"}, {"Text", "old"}}});
        db.query("update messages set content_json=? where id=?",
                 {compact({QJsonObject{{"type", "text"}, {"Text", "new"}}}), msg.value("id")});
        QVERIFY(db.search("old", 10).isEmpty());
        QCOMPARE(db.search("new", 10).size(), 1);
        db.query("delete from conversations where id=?", {pin});
        QVERIFY(db.search("new", 10).isEmpty());
    }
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
