#include "store.h"
#include <QDateTime>
#include <QJsonDocument>
#include <QSqlError>
#include <QSqlQuery>
#include <QSqlRecord>
#include <QUuid>

namespace cq {
QString newId() { return QUuid::createUuid().toString(QUuid::WithoutBraces).toUpper(); }
qint64 ticks() { return 621355968000000000LL + QDateTime::currentMSecsSinceEpoch() * 10000; }
QString compact(const QJsonArray &array) {
    return QString::fromUtf8(QJsonDocument(array).toJson(QJsonDocument::Compact));
}
QJsonArray parseArray(const QString &text) {
    const auto doc = QJsonDocument::fromJson(text.toUtf8());
    if (!doc.isArray())
        throw std::runtime_error("Invalid stored JSON array");
    return doc.array();
}
Store::Store(const QString &file) : db(QSqlDatabase::addDatabase("QSQLITE", newId())) {
    db.setDatabaseName(file);
    db.setConnectOptions("QSQLITE_BUSY_TIMEOUT=5000");
    try {
        if (!db.open())
            throw std::runtime_error("Cannot open database");
        query("pragma foreign_keys = on");
        migrate();
    } catch (...) {
        const auto connection = db.connectionName();
        db = {};
        QSqlDatabase::removeDatabase(connection);
        throw;
    }
}
Store::~Store() {
    const auto connection = db.connectionName();
    db = {};
    QSqlDatabase::removeDatabase(connection);
}
Rows Store::query(const QString &sql, const QVariantList &args) {
    Rows rows;
    visit(sql, args, [&](const Row &row) { rows.append(row); });
    return rows;
}
void Store::visit(const QString &sql, const QVariantList &args,
                  const std::function<void(const Row &)> &read) {
    QSqlQuery q(db);
    q.setForwardOnly(true);
    if (!q.prepare(sql))
        throw std::runtime_error(q.lastError().databaseText().toStdString());
    for (const auto &value : args)
        q.addBindValue(value);
    if (!q.exec())
        throw std::runtime_error(q.lastError().databaseText().toStdString());
    const auto fields = q.record();
    while (q.next()) {
        Row row;
        for (int i = 0; i < fields.count(); ++i)
            row.insert(fields.fieldName(i), q.value(i));
        read(row);
    }
    if (q.lastError().isValid())
        throw std::runtime_error(q.lastError().databaseText().toStdString());
}
void Store::transaction(const std::function<void()> &work) {
    query("begin immediate");
    try {
        work();
        query("commit");
    } catch (...) {
        query("rollback");
        throw;
    }
}
void Store::migrate() {
    static const QStringList ids = {
        "20261203033016_InitialCreate", "20261203082532_AddAssistantAndConversationConfig",
        "20261203085330_AddContextTokenLimit", "20261204000000_AddConversationHistory"};
    const QString body = "(select coalesce(group_concat(json_extract(value,'$.Text'),''),'') "
                         "from json_each(%1.content_json) where json_extract(value,'$.type')='text')";
    static const QList<QStringList> steps = {
        {"create table conversations(id text primary key not null,title text not null,created_at integer not "
         "null,updated_at integer not null)",
         "create table providers(id text primary key not null,name text not null,provider_type text not "
         "null,base_url text not null,default_model text not null,models_json text not null,created_at "
         "integer not null,updated_at integer not null)",
         "create table settings(key text primary key not null,value text not null)",
         "create table messages(id text primary key not null,conversation_id text not null references "
         "conversations(id) on delete cascade,sequence integer not null,role integer not null,content_json "
         "text not null,created_at integer not null,model_id text,prompt_tokens integer,completion_tokens "
         "integer,total_tokens integer)",
         "create index IX_conversations_updated_at on conversations(updated_at)",
         "create unique index IX_messages_conversation_id_sequence on messages(conversation_id,sequence)",
         "create index IX_providers_updated_at on providers(updated_at)"},
        {"alter table conversations add column assistant_id text",
         "alter table conversations add column is_configured integer not null default 0",
         "alter table conversations add column max_output_tokens integer",
         "alter table conversations add column model_id text",
         "alter table conversations add column provider_id text",
         "alter table conversations add column system_prompt text",
         "alter table conversations add column temperature real",
         "alter table conversations add column top_p real",
         "create table assistants(id text primary key not null,name text not null,system_prompt text not "
         "null,provider_id text,model text,temperature real,top_p real,max_output_tokens integer,created_at "
         "integer not null,updated_at integer not null)",
         "create index IX_assistants_updated_at on assistants(updated_at)"},
        {"alter table conversations add column context_token_limit integer",
         "alter table assistants add column context_token_limit integer"},
        {"alter table conversations add column pinned integer not null default 0",
         "create index ix_conversation_history on conversations(pinned desc,updated_at desc,id)",
         "create table message_bodies(message_id text primary key references messages(id) on delete "
         "cascade, body text not null)",
         "insert into message_bodies select id," + body.arg("messages") + " from messages",
         "create trigger index_message_insert after insert on messages begin insert into message_bodies "
         "values(new.id," +
             body.arg("new") + "); end",
         "create trigger index_message_update after update of content_json on messages begin update "
         "message_bodies set body=" +
             body.arg("new") + " where message_id=new.id; end"}};
    transaction([&] {
        query("create table if not exists __EFMigrationsHistory(MigrationId text not null primary "
              "key,ProductVersion text not null)");
        const auto applied =
            query("select MigrationId as migration_id from __EFMigrationsHistory order by MigrationId");
        for (int i = 0; i < applied.size(); ++i)
            if (i >= ids.size() || applied[i].value("migration_id") != ids[i])
                throw std::runtime_error("Unsupported database migration history");
        for (int i = applied.size(); i < steps.size(); ++i) {
            for (const auto &sql : steps[i])
                query(sql);
            query("insert into __EFMigrationsHistory values(?,?)", {ids[i], "10.0.0"});
        }
    });
}
Rows Store::page(const QString &chat, qint64 before, int limit) {
    return query(
        "select * from messages where conversation_id=? and sequence<? order by sequence desc limit ?",
        {chat, before, limit});
}
Rows Store::after(const QString &chat, qint64 sequence, int limit) {
    return query("select * from messages where conversation_id=? and sequence>? order by sequence limit ?",
                 {chat, sequence, limit});
}
Rows Store::chatSummaries(int limit, const Row &cursor) {
    QString sql = "select id,title,pinned,updated_at,provider_id from conversations ";
    QVariantList args;
    if (!cursor.isEmpty()) {
        sql += "where pinned<? or (pinned=? and (updated_at<? or (updated_at=? and id>?))) ";
        args = {cursor.value("pinned"), cursor.value("pinned"), cursor.value("updated_at"),
                cursor.value("updated_at"), cursor.value("id")};
    }
    args.append(limit);
    return query(sql + "order by pinned desc,updated_at desc,id limit ?", args);
}
Rows Store::search(const QString &term, int limit, int offset) {
    const auto key = term.trimmed();
    if (key.isEmpty())
        return {};
    // Literal substring matching also works for short CJK phrases and punctuation in identifiers.
    auto rows =
        query("select id,title,-1 as sequence,'' as snippet,updated_at as moment from conversations "
              "where instr(lower(title),lower(?))>0 union all "
              "select c.id,c.title,m.sequence,substr(b.body,max(1,instr(lower(b.body),lower(?))-32),120),"
              "m.created_at from message_bodies b join messages m on m.id=b.message_id "
              "join conversations c on c.id=m.conversation_id where instr(lower(b.body),lower(?))>0 "
              "order by moment desc,id,sequence limit ? offset ?",
              {key, key, key, limit, offset});
    for (auto &row : rows)
        row["date"] =
            QDateTime::fromMSecsSinceEpoch((row.take("moment").toLongLong() - 621355968000000000LL) / 10000)
                .date();
    return rows;
}
QString Store::createChat() {
    auto id = newId();
    const auto now = ticks();
    query("insert into conversations(id,title,created_at,updated_at) values(?,'',?,?)", {id, now, now});
    return id;
}
Row Store::append(const QString &chat, int role, const QJsonArray &parts, const QString &model,
                  const Row &usage) {
    const QString id = newId();
    const auto now = ticks();
    query("insert into "
          "messages(id,conversation_id,sequence,role,content_json,created_at,model_id,prompt_tokens,"
          "completion_tokens,total_tokens) "
          "select ?,?,coalesce(max(sequence),-1)+1,?,?,?,?,?,?,? from messages where conversation_id=?",
          {id, chat, role, compact(parts), now, model, usage.value("prompt_tokens"),
           usage.value("completion_tokens"), usage.value("total_tokens"), chat});
    query("update conversations set updated_at=? where id=?", {now, chat});
    return query("select * from messages where id=?", {id}).first();
}
void Store::setSetting(const QString &key, const QString &value) {
    query("insert into settings values(?,coalesce(?,'')) on conflict(key) do update set value=excluded.value",
          {key, value});
}
Row Store::settings() {
    Row result;
    for (const auto &r : query("select key,value from settings"))
        result.insert(r.value("key").toString(), r.value("value"));
    return result;
}
} // namespace cq
