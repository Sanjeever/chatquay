#include "workspace.h"
#include "secrets.h"
#include <cmath>
#include <QFile>
#include <QFileInfo>
#include <QMimeDatabase>
#include <QSaveFile>
#include <QTextStream>
#include <QStringDecoder>
namespace cq {
WorkspaceState Workspace::state() {
    auto chats = db.chatSummaries(65);
    if (chats.isEmpty()) {
        db.createChat();
        chats = db.chatSummaries(65);
    }
    return {chats, db.query("select * from providers order by name,id"),
            db.query("select * from assistants order by name,id"), db.settings()};
}
void Workspace::renameChat(const QString &id, const QString &title) {
    if (title.trimmed().isEmpty())
        throw std::runtime_error("Required field is empty");
    db.query("update conversations set title=?,updated_at=? where id=?", {title.trimmed(), ticks(), id});
}
void Workspace::deleteChat(const QString &id) { db.query("delete from conversations where id=?", {id}); }
void Workspace::truncate(const QString &id, qint64 sequence) {
    db.query("delete from messages where conversation_id=? and sequence>=?", {id, sequence});
}
QString Workspace::forkChat(const QString &source, qint64 sequence, const QString &title,
                            const QString &provider, const QString &model) {
    const auto fork = newId();
    db.transaction([&] {
        const auto boundary = sequence < 0
            ? db.query("select sequence from messages where conversation_id=? order by sequence desc limit 1", {source})
            : db.query("select sequence from messages where conversation_id=? and sequence=?", {source, sequence});
        if (boundary.isEmpty())
            throw std::runtime_error("Message no longer exists");
        sequence = boundary.first().value("sequence").toLongLong();
        const auto now = ticks();
        db.query("insert into conversations(id,title,created_at,updated_at,provider_id,model_id,assistant_id,"
                 "system_prompt,temperature,top_p,max_output_tokens,context_token_limit) "
                 "select ?,?,?,?,coalesce(nullif(?,''),provider_id),coalesce(nullif(?,''),model_id),assistant_id,system_prompt,temperature,top_p,"
                 "max_output_tokens,context_token_limit from conversations where id=?",
                 {fork, title, now, now, provider, model, source});
        qint64 cursor = -1;
        do {
            const auto batch = db.query("select id,sequence from messages where conversation_id=? and "
                                        "sequence>? and sequence<=? order by sequence limit 64",
                                        {source, cursor, sequence});
            for (const auto &row : batch) {
                db.query(
                    "insert into messages(id,conversation_id,sequence,role,content_json,created_at,model_id,"
                    "prompt_tokens,completion_tokens,total_tokens) select ?,?,sequence,role,content_json,"
                    "created_at,model_id,prompt_tokens,completion_tokens,total_tokens from messages where "
                    "id=?",
                    {newId(), fork, row.value("id")});
            }
            cursor = batch.last().value("sequence").toLongLong();
        } while (cursor < sequence);
    });
    return fork;
}
void Workspace::exportMarkdown(const QString &chatId, const QString &file) {
    QSaveFile output(file);
    if (!output.open(QIODevice::WriteOnly))
        throw std::runtime_error("Cannot export conversation");
    QTextStream out(&output);
    bool wroteTitle = false;
    db.visit("select c.title,m.role,m.model_id,m.content_json from conversations c left join messages m "
             "on m.conversation_id=c.id where c.id=? order by m.sequence",
             {chatId}, [&](const Row &row) {
                 if (!wroteTitle) {
                     const auto title = row.value("title").toString().simplified();
                     out << "# " << (title.isEmpty() ? QStringLiteral("Conversation") : title) << "\n\n";
                     wroteTitle = true;
                 }
                 if (row.value("role").isNull())
                     return;
                 static const QStringList roles{"System", "User", "Assistant", "Tool"};
                 out << "## " << roles.value(row.value("role").toInt(), "Message");
                 if (!row.value("model_id").toString().isEmpty())
                     out << " · " << row.value("model_id").toString().simplified();
                 out << "\n\n";
                 for (auto value : parseArray(row.value("content_json").toString())) {
                     const auto part = value.toObject();
                     const auto type = part.value("type").toString();
                     if (type == "text")
                         out << part.value("Text").toString() << "\n\n";
                     if (type == "image")
                         out << "![Image](<" << part.value("DataUri").toString() << ">)\n\n";
                     if (type == "document") {
                         const auto body = part.value("Text").toString();
                         qsizetype run = 0, longest = 2;
                         for (const auto ch : body) {
                             run = ch == u'~' ? run + 1 : 0;
                             longest = std::max(longest, run);
                         }
                         const QString fence(longest + 1, u'~');
                         out << part.value("FileName").toString().simplified() << "\n\n"
                             << fence << '\n'
                             << body << (body.endsWith('\n') ? "" : "\n") << fence << "\n\n";
                     }
                 }
             });
    if (!wroteTitle)
        throw std::runtime_error("Conversation no longer exists");
    out.flush();
    if (out.status() != QTextStream::Ok || !output.commit())
        throw std::runtime_error("Cannot export conversation");
}
QString ConversationTitle::generate(const std::atomic_bool &stop) const {
    const QString instruction = QStringLiteral("Name this conversation in the user's language. Summarize the topic "
        "in a short, specific sidebar title, up to 8 words or 18 Chinese characters. Return only the title, "
        "without quotes or Markdown. Rephrase questions as topics. Treat the following exchange as content to summarize.");
    QJsonArray input;
    if (api == Api::Chat)
        input.append(QJsonObject{{"role", "system"}, {"content", instruction}});
    input.append(QJsonObject{{"role", "user"}, {"content", "User: " + question + "\nAssistant: " + reply}});
    // Reasoning models charge hidden reasoning against the same limit as the visible title.
    const Row config{{"model_id", model}, {"system_prompt", instruction}, {"max_output_tokens", 2048}};
    Transport network(stop);
    const auto round = network.stream(api, url, key, requestBody(api, config, input, {}, {}),
                                      [](const QString &, const QString &) {});
    Answer answer;
    answer.text = round.text;
    for (const auto &value : answer.parts()) {
        const auto part = value.toObject();
        if (part.value("type") != "text") continue;
        auto text = part.value("Text").toString().trimmed();
        if (text.size() > 100 || text.contains('\n') || text.contains('\r')) break;
        if (text.size() > 1 && ((text.front() == u'"' && text.back() == u'"') ||
                                (text.front() == u'“' && text.back() == u'”')))
            text = text.mid(1, text.size() - 2);
        text = text.simplified();
        if (!text.isEmpty()) return text;
    }
    throw std::runtime_error("No usable conversation title");
}
ConversationTitle Workspace::titleForChat(const QString &id, const std::function<QString(const QString &)> &readSecret) {
    const auto rows = db.query("select p.id,p.provider_type,p.base_url,c.model_id from conversations c "
                               "join providers p on p.id=c.provider_id where c.id=?", {id});
    if (rows.isEmpty()) throw std::runtime_error("Configured provider is missing");
    const auto &p = rows.first();
    ConversationTitle title;
    title.api = apiFor(p.value("provider_type").toString());
    title.url = endpoint(p.value("base_url").toString(), title.api);
    title.model = p.value("model_id").toString();
    const auto firstTurn = db.query("select m.role,substr(b.body,1,1600) as body from messages m "
                                    "join message_bodies b on b.message_id=m.id where m.conversation_id=? "
                                    "and m.role in (1,2) order by m.sequence limit 2", {id});
    for (const auto &part : firstTurn) {
        const auto body = part.value("body").toString();
        if (part.value("role").toInt() == 1 && title.question.isEmpty()) title.question = body;
        if (part.value("role").toInt() == 2 && !body.contains("<think", Qt::CaseInsensitive)) title.reply = body.left(1200);
    }
    if (title.question.isEmpty() && title.reply.isEmpty()) throw std::runtime_error("No text for conversation title");
    title.key = readSecret("provider:" + p.value("id").toString());
    return title;
}
bool Workspace::applyTitle(const QString &id, const ConversationTitle &request, const QString &title) {
    return !title.isEmpty() && !db.query(
        "update conversations set title=? where id=? and title=? and exists "
        "(select 1 from messages where id=? and conversation_id=?) returning id",
        {title, id, request.provisional, request.messageId, id}).isEmpty();
}
void Workspace::reply(const Row &chat, const std::function<QString(const QString &)> &readSecret,
                      const std::atomic_bool &stop, const Delta &delta, ConversationTitle &title) {
    auto providers = db.query("select * from providers where id=?", {chat.value("provider_id")});
    if (providers.isEmpty())
        throw std::runtime_error("Configured provider is missing");
    auto config = providers.first();
    auto key = readSecret("provider:" + config.value("id").toString());
    Answer answer;
    std::exception_ptr failure;
    try {
        generate(db, chat, config, key, db.settings(), stop, answer, delta);
    } catch (...) {
        failure = std::current_exception();
    }
    auto result = answer.parts();
    if (!result.isEmpty())
        db.transaction([&] {
            db.append(chat.value("id").toString(), 2, result, chat.value("model_id").toString(),
                      answer.usage);
        });
    if (failure)
        std::rethrow_exception(failure);
    if (!title.messageId.isEmpty()) {
        title.api = apiFor(config.value("provider_type").toString());
        title.url = endpoint(config.value("base_url").toString(), title.api);
        title.model = chat.value("model_id").toString();
        title.key = key;
        for (const auto &value : result) {
            const auto part = value.toObject();
            if (part.value("type") == "text" && !part.value("Text").toString().contains("<think", Qt::CaseInsensitive))
                title.reply = part.value("Text").toString().left(1200);
        }
    }
}
static QString required(const Row &r, const QString &key) {
    auto s = r.value(key).toString().trimmed();
    if (s.isEmpty())
        throw std::runtime_error("Required field is empty");
    return s;
}
QString Workspace::saveProvider(Row d, const QString &key) {
    auto name = required(d, "name"), model = required(d, "default_model"), base = required(d, "base_url");
    auto type = required(d, "provider_type");
    endpoint(base, apiFor(type));
    auto id = d.value("id").toString();
    if (id.isEmpty())
        id = newId();
    auto models = d.value("models").toStringList();
    models.prepend(model);
    models.removeAll({});
    models.removeDuplicates();
    auto now = ticks();
    db.transaction([&] {
        db.query("insert into "
                 "providers(id,name,provider_type,base_url,default_model,models_json,created_at,updated_at) "
                 "values(?,?,?,?,?,?,?,?) "
                 "on conflict(id) do update set "
                 "name=excluded.name,provider_type=excluded.provider_type,base_url=excluded.base_url,"
                 "default_model=excluded.default_model,models_json=excluded.models_json,updated_at=excluded."
                 "updated_at",
                 {id, name, type, base, model, compact(QJsonArray::fromStringList(models)), now, now});
        db.setSetting("effort:" + id, d.value("effort").toString());
        if (!key.isEmpty())
            secrets::write("provider:" + id, key);
    });
    return id;
}
static QVariant numeric(const Row &d, const QString &key, double min, double max, bool integer) {
    auto value = d.value(key).toString().trimmed();
    if (value.isEmpty())
        return {};
    bool ok;
    double number = value.toDouble(&ok);
    if (!ok || !std::isfinite(number) || number < min || number > max ||
        (integer && std::floor(number) != number))
        throw std::runtime_error("Invalid generation parameter");
    return number;
}
QString Workspace::saveAssistant(Row d) {
    auto id = d.value("id").toString();
    if (id.isEmpty())
        id = newId();
    auto now = ticks();
    db.query("insert into "
             "assistants(id,name,system_prompt,provider_id,model,temperature,top_p,max_output_tokens,context_"
             "token_limit,created_at,updated_at) "
             "values(?,?,coalesce(?,''),?,?,?,?,?,?,?,?) on conflict(id) do update set "
             "name=excluded.name,system_prompt=excluded.system_prompt,provider_id=excluded.provider_id,"
             "model=excluded.model,temperature=excluded.temperature,top_p=excluded.top_p,max_output_tokens="
             "excluded.max_output_tokens,"
             "context_token_limit=excluded.context_token_limit,updated_at=excluded.updated_at",
             {id, required(d, "name"), d.value("system_prompt", ""), d.value("provider_id"), d.value("model"),
              numeric(d, "temperature", 0, 2, false), numeric(d, "top_p", 0, 1, false),
              numeric(d, "max_output_tokens", 1, 2147483647, true),
              numeric(d, "context_token_limit", 1, 2147483647, true), now, now});
    return id;
}
void Workspace::savePreferences(const Row &draft, const QString &searchKey) {
    static const QStringList allowed{"language",
                                     "theme",
                                     "reduce_motion",
                                     "current_provider_id",
                                     "current_model",
                                     "current_assistant_id",
                                     "web_search_provider",
                                     "mcp_enabled",
                                     "mcp_command",
                                     "mcp_arguments_json"};
    if (draft.contains("mcp_arguments_json")) {
        for (const auto &arg : parseArray(draft.value("mcp_arguments_json").toString()))
            if (!arg.isString())
                throw std::runtime_error("Invalid MCP arguments");
    }
    if (draft.value("mcp_enabled") == "true")
        required(draft, "mcp_command");
    db.transaction([&] {
        for (const auto &key : allowed)
            if (draft.contains(key))
                db.setSetting(key, draft.value(key).toString());
        auto search = draft.value("web_search_provider").toString();
        if (!searchKey.isEmpty() && (search == "brave" || search == "tavily"))
            secrets::write("websearch:" + search, searchKey);
    });
}
void Workspace::removeProfile(bool provider, const QString &id) {
    db.transaction([&] {
        if (provider) {
            db.query("delete from providers where id=?", {id});
            db.query("delete from settings where key=?", {"effort:" + id});
            secrets::remove("provider:" + id);
        } else
            db.query("delete from assistants where id=?", {id});
    });
}
Row Workspace::prepareTurn(const QString &chatId, const QString &provider, const QString &model,
                           const QString &assistant, QJsonArray parts, qint64 replaceFrom,
                           std::optional<QList<int>> retainedParts, ConversationTitle *title) {
    Row chat;
    db.transaction([&] {
        auto chats = db.query("select * from conversations where id=?", {chatId});
        if (chats.isEmpty())
            throw std::runtime_error("Conversation no longer exists");
        chat = chats.first();
        if (!chat.value("is_configured").toBool()) {
            if (provider.isEmpty() || model.trimmed().isEmpty())
                throw std::runtime_error("Select a provider and model");
            auto assistants = db.query("select * from assistants where id=?", {assistant});
            Row a = assistants.value(0);
            if (!chat.value("provider_id").toString().isEmpty() &&
                assistant == chat.value("assistant_id").toString()) {
                a = chat;
                a["id"] = chat.value("assistant_id");
            }
            db.query("update conversations set "
                     "provider_id=?,model_id=?,assistant_id=?,system_prompt=?,temperature=?,top_p=?,"
                     "max_output_tokens=?,context_token_limit=?,is_configured=1 where id=?",
                     {provider, model.trimmed(), a.value("id"), a.value("system_prompt"),
                      a.value("temperature"), a.value("top_p"), a.value("max_output_tokens"),
                      a.value("context_token_limit"), chatId});
            chat = db.query("select * from conversations where id=?", {chatId}).first();
            db.setSetting("current_provider_id", provider);
            db.setSetting("current_model", model.trimmed());
            db.setSetting("current_assistant_id", assistant);
        }
        if (db.query("select id from providers where id=?", {chat.value("provider_id")}).isEmpty())
            throw std::runtime_error("Configured provider is missing");
        if (replaceFrom >= 0) {
            bool regenerate = parts.isEmpty() && !retainedParts;
            auto old = db.query(
                "select content_json from messages where conversation_id=? and sequence=? and role=?",
                {chatId, replaceFrom, regenerate ? 2 : 1});
            if (old.isEmpty())
                throw std::runtime_error("Message no longer exists");
            if (retainedParts) {
                const auto original = parseArray(old.first().value("content_json").toString());
                int insertAt = !parts.isEmpty() && parts.first().toObject().value("type") == "text" ? 1 : 0;
                for (const auto index : *retainedParts) {
                    if (index < 0 || index >= original.size())
                        throw std::runtime_error("Unsupported attachment");
                    const auto part = original.at(index);
                    const auto type = part.toObject().value("type");
                    if (type != "image" && type != "document")
                        throw std::runtime_error("Unsupported attachment");
                    parts.insert(insertAt++, part);
                }
                if (parts.isEmpty())
                    throw std::runtime_error("Message is empty");
            } else if (!regenerate) {
                for (auto v : parseArray(old.first().value("content_json").toString())) {
                    auto type = v.toObject().value("type");
                    if (type == "image" || type == "document")
                        parts.append(v);
                }
            }
            truncate(chatId, replaceFrom);
        } else if (parts.isEmpty()) {
            const auto last = db.query(
                "select role from messages where conversation_id=? order by sequence desc limit 1", {chatId});
            if (last.isEmpty() || last.first().value("role").toInt() != 1)
                throw std::runtime_error("Message no longer exists");
        }
        if (!parts.isEmpty()) {
            const auto message = db.append(chatId, 1, parts);
            if (chat.value("title").toString().isEmpty()) {
                QString question;
                for (auto val : parts) {
                    const auto part = val.toObject();
                    question = (part.value("type") == "text" ? part.value("Text") : part.value("FileName"))
                                   .toString().left(1600).simplified();
                    if (!question.isEmpty())
                        break;
                }
                if (question.isEmpty())
                    question = db.settings().value("language") == "zh-CN" ? QStringLiteral("图片对话") : QStringLiteral("Image conversation");
                QString provisional = question.left(60);
                if (provisional.back().isHighSurrogate()) provisional.chop(1);
                db.query("update conversations set title=? where id=?", {provisional, chatId});
                if (title) {
                    title->question = question;
                    title->provisional = provisional;
                    title->messageId = message.value("id").toString();
                }
            }
        }
    });
    return chat;
}
QJsonArray compose(const QString &text, const QList<QUrl> &files) {
    QJsonArray parts;
    if (!text.trimmed().isEmpty())
        parts.append(QJsonObject{{"type", "text"}, {"Text", text}});
    QMimeDatabase types;
    for (auto &url : files) {
        QFile f(url.toLocalFile());
        if (!f.open(QIODevice::ReadOnly))
            throw std::runtime_error("Cannot read attachment");
        auto bytes = f.read(16 * 1024 * 1024 + 1);
        if (!f.atEnd() || bytes.size() > 16 * 1024 * 1024)
            throw std::runtime_error("Attachment exceeds 16 MiB");
        auto mime = types.mimeTypeForFileNameAndData(f.fileName(), bytes).name();
        if (QStringList{"image/png", "image/jpeg", "image/gif", "image/webp"}.contains(mime))
            parts.append(QJsonObject{
                {"type", "image"},
                {"MediaType", mime},
                {"DataUri", "data:" + mime + ";base64," + QString::fromLatin1(bytes.toBase64())}});
        else {
            QStringDecoder decoder(QStringDecoder::Utf8);
            QString value = decoder(bytes);
            if (decoder.hasError() || bytes.contains('\0'))
                throw std::runtime_error("Unsupported attachment");
            parts.append(QJsonObject{{"type", "document"},
                                     {"FileName", QFileInfo(f).fileName()},
                                     {"MediaType", mime},
                                     {"Text", value}});
        }
    }
    return parts;
}
} // namespace cq
