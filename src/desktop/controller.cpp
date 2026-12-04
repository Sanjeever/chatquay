#include "controller.h"
#include "secrets.h"
#include <QClipboard>
#include <QBuffer>
#include <QImage>
#include <QMimeData>
#include <QQmlEngine>
#include <QDesktopServices>
#include <QDir>
#include <QFile>
#include <QDateTime>
#include <QFileInfo>
#include <QGuiApplication>
#include <QJsonDocument>
#include <QTimer>
#include <limits>
using namespace cq;
static constexpr qint64 newest = std::numeric_limits<qint64>::max();
static constexpr int pageSize = 32;
// Callers supply local error categories or SQLite diagnostics, never request/response bodies.
static void recordFailure(const QString &databasePath, const QString &error) {
    QDir dir(QFileInfo(databasePath).absolutePath());
    const auto now = QDateTime::currentDateTimeUtc();
    QFile file(dir.filePath("logs/chatquay-" + now.date().toString("yyyyMMdd") + ".log"));
    if (!dir.mkpath("logs") || !file.open(QIODevice::WriteOnly | QIODevice::Append)) {
        qWarning("Could not open the ChatQuay diagnostic log");
        return;
    }
    QJsonObject entry{{"timestamp", now.toString(Qt::ISODateWithMs)}, {"level", "error"}, {"message", error}};
    file.write(QJsonDocument(entry).toJson(QJsonDocument::Compact) + '\n');
}
static QVariantList variants(const Rows &rows) {
    QVariantList list;
    for (const auto &row : rows)
        list.append(row);
    return list;
}
QVariantList Controller::chats() const { return variants(state.chats); }
QVariantList Controller::providers() const { return variants(state.providers); }
QVariantList Controller::assistants() const { return variants(state.assistants); }
Controller::Controller(QString path, SecretReader readSecret)
    : path(std::move(path)), readSecret(std::move(readSecret)) {
    worker.setMaxThreadCount(1);
    worker.setExpiryTimeout(-1);
    titleWorker.setMaxThreadCount(1);
}
Controller::~Controller() {
    cancelled = true;
    closing = true;
    replyWorker.waitForDone();
    titleWorker.clear();
    titleWorker.waitForDone();
    worker.start([this] { workspace.reset(); });
    worker.waitForDone();
}
void Controller::post(std::function<void()> fn) {
    QMetaObject::invokeMethod(this, std::move(fn), Qt::QueuedConnection);
}
void Controller::run(Task task, bool preparingReply) {
    if (working)
        return;
    working = true;
    issue.clear();
    emit errorChanged();
    emit activityChanged();
    worker.start([this, preparingReply, task = std::move(task)] {
        QString error;
        try {
            if (!workspace) {
                if (!QDir().mkpath(QFileInfo(path).absolutePath()))
                    throw std::runtime_error("Cannot open database");
                workspace = std::make_unique<Workspace>(path);
            }
            task(*workspace);
        } catch (const Stopped &) {
        } catch (const std::exception &e) {
            error = QString::fromUtf8(e.what());
            recordFailure(path, error);
        }
        post([this, preparingReply, error] {
            working = false;
            if (preparingReply && !error.isEmpty())
                activeReply.clear();
            issue = error;
            emit errorChanged();
            emit activityChanged();
            finishReply();
        });
    });
}
static void unpack(Rows &rows) {
    for (auto &row : rows)
        row.insert("parts", QVariant::fromValue(parseArray(row.take("content_json").toString())));
}
void Controller::page(Workspace &w, const QString &id, qint64 boundary, MessageModel::LoadMode mode) {
    auto rows = mode == MessageModel::Append ? w.db.after(id, boundary, pageSize + 1)
                                             : w.db.page(id, boundary, pageSize + 1);
    bool extra = rows.size() > pageSize;
    if (extra)
        rows.removeLast();
    if (mode == MessageModel::Append)
        std::reverse(rows.begin(), rows.end());
    unpack(rows);
    post([this, rows = std::move(rows), extra, mode] {
        model.load(rows, mode);
        if (mode != MessageModel::Append)
            more = extra;
        if (mode != MessageModel::Prepend)
            newerAvailable = mode == MessageModel::Append && extra;
        if (mode != MessageModel::Prepend && !newerAvailable)
            restoreReply();
        emit pageChanged();
        if (mode == MessageModel::Replace)
            emit jumpToLatest();
    });
}
void Controller::refresh(Workspace &w, QString id, bool reload) {
    auto snapshot = w.state();
    const bool overflow = snapshot.chats.size() > 64;
    if (overflow)
        snapshot.chats.removeLast();
    auto rows = w.db.query("select * from conversations where id=?", {id});
    if (rows.isEmpty())
        rows = w.db.query("select * from conversations where id=?", {snapshot.chats.first().value("id")});
    Row current = rows.first();
    post([this, snapshot = std::move(snapshot), current, overflow] {
        moreChats = overflow;
        state = snapshot;
        selected = current;
        emit stateChanged();
        emit activityChanged();
        emit errorChanged();
    });
    if (reload)
        page(w, current.value("id").toString(), newest, MessageModel::Replace);
}
void Controller::open() { selectChat({}); }
void Controller::selectChat(QString id) {
    run([this, id](Workspace &w) {
        if (id.isEmpty()) {
            refresh(w, {});
            return;
        }
        const auto rows = w.db.query("select * from conversations where id=?", {id});
        if (rows.isEmpty())
            throw std::runtime_error("Conversation no longer exists");
        post([this, row = rows.first()] {
            selected = row;
            emit stateChanged();
            emit activityChanged();
            emit errorChanged();
        });
        page(w, id, newest, MessageModel::Replace);
    });
}
void Controller::newChat(QStringList drafts) {
    run([this, drafts = std::move(drafts)](Workspace &w) {
        const auto empty = w.db.query(
            "select id from conversations c where coalesce(title,'')='' and pinned=0 and is_configured=0 "
            "and not exists(select 1 from messages where conversation_id=c.id) order by updated_at desc limit ?",
            {drafts.size() + 1});
        for (const auto &row : empty) {
            const auto id = row.value("id").toString();
            if (!drafts.contains(id)) {
                refresh(w, id);
                return;
            }
        }
        refresh(w, w.db.createChat());
    });
}
void Controller::older() {
    auto id = selected.value("id").toString();
    auto seq = model.firstSequence();
    run([=, this](Workspace &w) { page(w, id, seq, MessageModel::Prepend); });
}
void Controller::newer() {
    const auto id = selected.value("id").toString();
    const auto seq = model.lastSequence();
    run([=, this](Workspace &w) { page(w, id, seq, MessageModel::Append); });
}
void Controller::latest() {
    const auto id = selected.value("id").toString();
    run([=, this](Workspace &w) { page(w, id, newest, MessageModel::Replace); });
}
void Controller::locate(QString id, qint64 sequence) {
    if (sequence < 0) {
        selectChat(id);
        return;
    }
    run([=, this](Workspace &w) {
        auto left = w.db.page(id, sequence, pageSize / 2 + 1);
        auto right = w.db.after(id, sequence - 1, pageSize / 2 + 1);
        if (right.isEmpty() || right.first().value("sequence").toLongLong() != sequence)
            throw std::runtime_error("Message no longer exists");
        const bool before = left.size() > pageSize / 2, after = right.size() > pageSize / 2;
        if (before)
            left.removeLast();
        if (after)
            right.removeLast();
        const int index = left.size();
        std::reverse(right.begin(), right.end());
        right.append(std::move(left));
        unpack(right);
        refresh(w, id, false);
        post([this, right = std::move(right), before, after, index, sequence] {
            model.load(right, MessageModel::Replace);
            more = before;
            newerAvailable = after;
            if (!after)
                restoreReply();
            emit pageChanged();
            emit located(index, sequence);
        });
    });
}
void Controller::search(QString term, int offset) {
    const unsigned serial = ++searchSerial;
    worker.start([this, term, offset, serial] {
        if (serial != searchSerial)
            return;
        Rows rows;
        QString error;
        try {
            if (!workspace)
                throw std::runtime_error("Cannot open database");
            rows = workspace->db.search(term, pageSize + 1, offset);
        } catch (const std::exception &e) {
            error = QString::fromUtf8(e.what());
        }
        const bool extra = rows.size() > pageSize;
        if (extra)
            rows.removeLast();
        post([this, term, offset, rows = std::move(rows), extra, error, serial] {
            if (serial == searchSerial)
                emit searchFinished(term, offset, variants(rows), extra, error);
        });
    });
}
void Controller::loadMoreChats() {
    if (!moreChats || state.chats.isEmpty())
        return;
    const Row cursor = state.chats.last();
    run([this, cursor](Workspace &w) {
        auto rows = w.db.chatSummaries(65, cursor);
        post([this, rows = std::move(rows)]() mutable {
            moreChats = rows.size() > 64;
            if (moreChats)
                rows.removeLast();
            state.chats.append(std::move(rows));
            emit stateChanged();
        });
    });
}
void Controller::pinChat(QString id, bool pinned) {
    const auto current = selected.value("id").toString();
    run([=, this](Workspace &w) {
        w.db.query("update conversations set pinned=? where id=?", {pinned, id});
        refresh(w, current, false);
    });
}
void Controller::renameChat(QString title, QString id) {
    const auto current = selected.value("id").toString();
    if (id.isEmpty())
        id = current;
    run([=, this](Workspace &w) {
        w.renameChat(id, title);
        pendingTitles.remove(id);
        refresh(w, current, false);
    });
}
void Controller::suggestTitle(QString id, int requestId) {
    if (!titleSlots.tryAcquire()) {
        emit titleSuggested(requestId, {}, QStringLiteral("Title queue is full"));
        return;
    }
    titleWorker.start([this, id, requestId] {
        QSemaphoreReleaser slot(titleSlots);
        QString result, error;
        try {
            Workspace w(path);
            result = w.titleForChat(id, readSecret).generate(closing);
        } catch (const Stopped &) {
            return;
        } catch (const std::exception &e) {
            error = QString::fromUtf8(e.what());
            recordFailure(path, QStringLiteral("Conversation title: ") + error);
        }
        post([this, requestId, result, error] { emit titleSuggested(requestId, result, error); });
    });
}
void Controller::deleteChat(QString id) {
    const auto current = selected.value("id").toString();
    if (id.isEmpty())
        id = current;
    if (id == activeReply)
        return;
    run([=, this](Workspace &w) {
        w.deleteChat(id);
        refresh(w, current, current == id);
    });
}
void Controller::truncate(qint64 seq) {
    auto id = selected.value("id").toString();
    if (id == activeReply)
        return;
    run([=, this](Workspace &w) {
        w.truncate(id, seq);
        refresh(w, id);
    });
}
void Controller::forkChat(qint64 sequence, QString title, QString provider, QString modelId) {
    if (busy())
        return;
    const auto source = selected.value("id").toString();
    run([=, this](Workspace &w) { refresh(w, w.forkChat(source, sequence, title, provider, modelId)); });
}
void Controller::exportMarkdown(QUrl destination) {
    const auto id = selected.value("id").toString();
    run([id, destination](Workspace &w) {
        if (!destination.isLocalFile() || !destination.toLocalFile().endsWith(".md", Qt::CaseInsensitive))
            throw std::runtime_error("Choose a Markdown file");
        w.exportMarkdown(id, destination.toLocalFile());
    });
}
class ClipboardImage final : public QObject {
public:
    explicit ClipboardImage(QImage value) : image(std::move(value)) {}
    const QImage image;
};
QVariantList Controller::clipboardAttachments() const {
    const auto *mime = QGuiApplication::clipboard()->mimeData();
    QVariantList files;
    if (!mime)
        return files;
    for (const auto &url : mime->urls())
        if (url.isLocalFile())
            files.append(url);
    if (files.isEmpty() && mime->hasImage()) {
        const auto image = QGuiApplication::clipboard()->image();
        if (!image.isNull()) {
            auto *attachment = new ClipboardImage(image);
            QQmlEngine::setObjectOwnership(attachment, QQmlEngine::JavaScriptOwnership);
            files.append(QVariantMap{{"image", QVariant::fromValue<QObject *>(attachment)}});
        }
    }
    return files;
}
static QJsonArray composeDraft(const QString &text, const QVariantList &files) {
    auto parts = compose(text, {});
    for (const auto &file : files) {
        if (file.metaType().id() != QMetaType::QImage) {
            parts.append(compose({}, {file.toUrl()}).first());
            continue;
        }
        const auto image = file.value<QImage>();
        QBuffer png;
        png.open(QIODevice::WriteOnly);
        if (!image.save(&png, "PNG"))
            throw std::runtime_error("Unsupported attachment");
        if (png.size() > 16 * 1024 * 1024)
            throw std::runtime_error("Attachment exceeds 16 MiB");
        parts.append(
            QJsonObject{{"type", "image"},
                        {"MediaType", "image/png"},
                        {"DataUri", "data:image/png;base64," + QString::fromLatin1(png.data().toBase64())}});
    }
    return parts;
}
void Controller::send(QString text, QVariantList files, QString provider, QString modelId, QString assistant,
                      qint64 replaceFrom, bool regenerate) {
    if (busy())
        return;
    auto id = selected.value("id").toString();
    if (id.isEmpty())
        return;
    std::optional<QList<int>> retainedParts;
    if (replaceFrom >= 0 && !regenerate) {
        retainedParts.emplace();
        files.removeIf([&](const QVariant &file) {
            const auto index = file.toMap().value("partIndex");
            if (index.isValid())
                retainedParts->append(index.toInt());
            return index.isValid();
        });
    }
    for (auto &file : files) {
        if (auto *pasted = dynamic_cast<ClipboardImage *>(file.toMap().value("image").value<QObject *>()))
            file = pasted->image;
    }
    activeReply = id;
    replyErrors.remove(id);
    cancelled = false;
    run(
        [=, this](Workspace &w) {
            auto parts = composeDraft(text, files);
            if (parts.isEmpty() && !regenerate && (!retainedParts || retainedParts->isEmpty()))
                throw std::runtime_error("Message is empty");
            ConversationTitle title;
            auto chat = w.prepareTurn(id, provider, modelId, assistant, parts, replaceFrom, retainedParts, &title);
            if (!title.messageId.isEmpty()) pendingTitles.insert(id, title.messageId);
            refresh(w, id);
            post([this, chat, regenerate, title = std::move(title)]() mutable {
                replyStarted = true;
                restoreReply();
                emit acceptedTurn(!regenerate);
                emit jumpToLatest();
                stream(chat, std::move(title));
            });
        },
        true);
}
void Controller::restoreReply() {
    if (replyStarted && generating() && !replyFinished) {
        model.startReply(selected.value("model_id").toString());
        model.delta(liveText, liveThought);
    }
}
void Controller::stream(Row chat, ConversationTitle title) {
    const QString id = chat.value("id").toString();
    replyWorker.start([this, chat, id, title = std::move(title)]() mutable {
        QString error;
        bool completed = false;
        try {
            Workspace w(path);
            QTimer frame;
            frame.setSingleShot(true);
            frame.setTimerType(Qt::PreciseTimer);
            frame.setInterval(16);
            QString pendingText, pendingThought;
            auto flush = [&] {
                if (!pendingText.isEmpty() || !pendingThought.isEmpty())
                    post([this, id, t = std::exchange(pendingText, {}),
                          r = std::exchange(pendingThought, {})] {
                        if (activeReply != id)
                            return;
                        liveText += t;
                        liveThought += r;
                        if (generating() && !newerAvailable)
                            model.delta(t, r);
                    });
            };
            QObject::connect(&frame, &QTimer::timeout, &frame, flush);
            w.reply(chat, readSecret, cancelled, [&](auto &t, auto &r) {
                pendingText += t;
                pendingThought += r;
                if (!frame.isActive())
                    frame.start();
            }, title);
            flush();
            completed = true;
        } catch (const Stopped &) {
        } catch (const std::exception &e) {
            error = QString::fromUtf8(e.what());
            recordFailure(path, error);
        }
        post([this, id, error] {
            if (!error.isEmpty())
                replyErrors.insert(id, error);
            replyFinished = true;
            finishReply();
        });
        if (title.messageId.isEmpty()) return;
        if (!completed || cancelled || closing || !titleSlots.tryAcquire()) {
            finishTitle(id, std::move(title), {});
            return;
        }
        titleWorker.start([this, id, request = std::move(title)]() mutable {
            QSemaphoreReleaser slot(titleSlots);
            QString result;
            try {
                result = request.generate(closing);
            } catch (const Stopped &) {
            } catch (const std::exception &e) {
                recordFailure(path, QStringLiteral("Conversation title: ") + QString::fromUtf8(e.what()));
            }
            finishTitle(id, std::move(request), std::move(result));
        });
    });
}
void Controller::finishTitle(QString id, ConversationTitle request, QString title) {
    worker.start([this, id, request = std::move(request), title = std::move(title)] {
        if (pendingTitles.value(id) != request.messageId) return;
        pendingTitles.remove(id);
        try {
            if (!workspace->applyTitle(id, request, title)) return;
        } catch (const std::exception &e) {
            recordFailure(path, QString::fromUtf8(e.what()));
            return;
        }
        post([this, id, title] {
            if (selected.value("id") == id) selected["title"] = title;
            for (auto &row : state.chats)
                if (row.value("id") == id) row["title"] = title;
            emit stateChanged();
        });
    });
}
void Controller::finishReply() {
    if (!replyFinished || working)
        return;
    const QString current = selected.value("id").toString();
    const bool visibleReply = current == activeReply && !newerAvailable;
    replyStarted = replyFinished = false;
    activeReply.clear();
    liveText.clear();
    liveThought.clear();
    run([this, current, visibleReply](Workspace &w) {
        refresh(w, current, false);
        if (visibleReply) {
            auto tail = w.db.page(current, newest, 1);
            unpack(tail);
            post([this, tail = std::move(tail)] { model.load(tail, MessageModel::FinishReply); });
        }
    });
}
void Controller::edit(std::function<QString(Workspace &)> task) {
    if (busy())
        return;
    auto id = selected.value("id").toString();
    run([=, this](Workspace &w) {
        const auto profileId = task(w);
        refresh(w, id, false);
        post([this, profileId] { emit saved(profileId); });
    });
}
void Controller::saveProvider(Row d, QString key) {
    edit([=](Workspace &w) { return w.saveProvider(d, key); });
}
void Controller::saveAssistant(Row d) {
    edit([=](Workspace &w) { return w.saveAssistant(d); });
}
void Controller::preferences(Row d, QString key) {
    edit([=](Workspace &w) {
        w.savePreferences(d, key);
        return QString{};
    });
}
void Controller::removeProfile(bool provider, QString id) {
    edit([=](Workspace &w) {
        w.removeProfile(provider, id);
        return QString{};
    });
}
void Controller::discover(Row d, QString key) {
    if (busy())
        return;
    cancelled = false;
    run([=, this](Workspace &) mutable {
        auto api = apiFor(d.value("provider_type").toString());
        auto url = endpoint(d.value("base_url").toString(), api, true);
        if (key.isEmpty() && !d.value("id").toString().isEmpty())
            key = readSecret("provider:" + d.value("id").toString());
        Transport network(cancelled);
        auto data = QJsonDocument::fromJson(network.exchange(Transport::request(api, url, key)))
                        .object()
                        .value("data");
        if (!data.isArray())
            throw std::runtime_error("Invalid model list");
        QStringList names;
        for (auto v : data.toArray())
            if (auto name = v.toObject().value("id").toString(); !name.isEmpty())
                names.append(name);
        post([this, names] { emit modelsFound(names); });
    });
}
void Controller::copyText(QString text) { QGuiApplication::clipboard()->setText(text); }
void Controller::openLink(QUrl url) {
    if (url.isValid() && (url.scheme() == "https" || url.scheme() == "http") && !url.host().isEmpty())
        QDesktopServices::openUrl(url);
}
