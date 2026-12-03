#include "controller.h"
#include "secrets.h"
#include <QClipboard>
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
}
Controller::~Controller() {
    cancelled = true;
    worker.start([this] { workspace.reset(); });
    worker.waitForDone();
}
void Controller::post(std::function<void()> fn) {
    QMetaObject::invokeMethod(this, std::move(fn), Qt::QueuedConnection);
}
void Controller::run(Task task, bool generation) {
    if (working)
        return;
    working = true;
    running = generation;
    cancelled = false;
    issue.clear();
    emit errorChanged();
    emit activityChanged();
    worker.start([this, task = std::move(task)] {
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
        post([this, error] {
            working = running = false;
            issue = error;
            emit errorChanged();
            emit activityChanged();
        });
    });
}
void Controller::page(Workspace &w, const QString &id, qint64 before, bool previous) {
    auto rows = w.db.page(id, before, pageSize + 1);
    bool extra = rows.size() > pageSize;
    if (extra)
        rows.removeLast();
    for (auto &row : rows)
        row.insert("parts", QVariant::fromValue(parseArray(row.take("content_json").toString())));
    post([this, rows = std::move(rows), extra, previous] {
        model.load(rows, previous);
        more = extra;
        emit pageChanged();
        if (!previous)
            emit jumpToLatest();
    });
}
void Controller::refresh(Workspace &w, QString id, bool reload) {
    auto snapshot = w.state();
    Row current = snapshot.chats.first();
    for (const auto &c : snapshot.chats)
        if (c.value("id") == id) {
            current = c;
            break;
        }
    post([this, snapshot = std::move(snapshot), current] {
        state = snapshot;
        selected = current;
        emit stateChanged();
    });
    if (reload)
        page(w, current.value("id").toString(), newest, false);
}
void Controller::open() { selectChat({}); }
void Controller::selectChat(QString id) {
    run([this, id](Workspace &w) { refresh(w, id); });
}
void Controller::newChat() {
    run([this](Workspace &w) { refresh(w, w.db.createChat()); });
}
void Controller::older() {
    auto id = selected.value("id").toString();
    auto seq = model.firstSequence();
    run([=, this](Workspace &w) { page(w, id, seq, true); });
}
void Controller::renameChat(QString title) {
    auto id = selected.value("id").toString();
    run([=, this](Workspace &w) {
        w.renameChat(id, title);
        refresh(w, id, false);
    });
}
void Controller::deleteChat() {
    auto id = selected.value("id").toString();
    run([=, this](Workspace &w) {
        w.deleteChat(id);
        refresh(w, {});
    });
}
void Controller::truncate(qint64 seq) {
    auto id = selected.value("id").toString();
    run([=, this](Workspace &w) {
        w.truncate(id, seq);
        refresh(w, id);
    });
}
void Controller::send(QString text, QList<QUrl> files, QString provider, QString modelId, QString assistant,
                      qint64 replaceFrom, bool regenerate) {
    auto id = selected.value("id").toString();
    run(
        [=, this](Workspace &w) {
            auto parts = compose(text, files);
            if (parts.isEmpty() && !regenerate)
                throw std::runtime_error("Message is empty");
            auto chat = w.prepareTurn(id, provider, modelId, assistant, parts, replaceFrom);
            refresh(w, id);
            post([this] {
                model.startReply();
                emit acceptedTurn();
                emit jumpToLatest();
            });
            try {
                QTimer frame;
                frame.setSingleShot(true);
                frame.setInterval(40);
                QString pendingText, pendingThought;
                auto flush = [&] {
                    if (!pendingText.isEmpty() || !pendingThought.isEmpty())
                        post([this, t = std::exchange(pendingText, {}),
                              r = std::exchange(pendingThought, {})] { model.delta(t, r); });
                };
                QObject::connect(&frame, &QTimer::timeout, &frame, flush);
                w.reply(chat, readSecret, cancelled, [&](auto &t, auto &r) {
                    pendingText += t;
                    pendingThought += r;
                    if (!frame.isActive())
                        frame.start();
                });
            } catch (...) {
                refresh(w, id);
                throw;
            }
            refresh(w, id);
        },
        true);
}
void Controller::edit(Task task) {
    auto id = selected.value("id").toString();
    run([=, this](Workspace &w) {
        task(w);
        refresh(w, id, false);
        post([this] { emit saved(); });
    });
}
void Controller::saveProvider(Row d, QString key) {
    edit([=](Workspace &w) { w.saveProvider(d, key); });
}
void Controller::saveAssistant(Row d) {
    edit([=](Workspace &w) { w.saveAssistant(d); });
}
void Controller::preferences(Row d, QString key) {
    edit([=](Workspace &w) { w.savePreferences(d, key); });
}
void Controller::removeProfile(bool provider, QString id) {
    edit([=](Workspace &w) { w.removeProfile(provider, id); });
}
void Controller::discover(Row d, QString key) {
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
