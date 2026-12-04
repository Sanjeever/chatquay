#pragma once
#include "messagemodel.h"
#include "workspace.h"
#include "secrets.h"
#include <QThreadPool>
#include <QSemaphore>
#include <memory>

class Controller : public QObject {
    Q_OBJECT
    Q_PROPERTY(QVariantList chats READ chats NOTIFY stateChanged)
    Q_PROPERTY(QVariantList providers READ providers NOTIFY stateChanged)
    Q_PROPERTY(QVariantList assistants READ assistants NOTIFY stateChanged)
    Q_PROPERTY(QVariantMap settings READ settings NOTIFY stateChanged)
    Q_PROPERTY(QVariantMap current READ current NOTIFY stateChanged)
    Q_PROPERTY(QAbstractItemModel *messages READ messages CONSTANT)
    Q_PROPERTY(bool busy READ busy NOTIFY activityChanged)
    Q_PROPERTY(bool navigating READ navigating NOTIFY activityChanged)
    Q_PROPERTY(QString generatingChat READ generatingChat NOTIFY activityChanged)
    Q_PROPERTY(bool generating READ generating NOTIFY activityChanged)
    Q_PROPERTY(bool hasOlder READ hasOlder NOTIFY pageChanged)
    Q_PROPERTY(bool hasNewer READ hasNewer NOTIFY pageChanged)
    Q_PROPERTY(bool hasMoreChats READ hasMoreChats NOTIFY stateChanged)
    Q_PROPERTY(QString error READ error NOTIFY errorChanged)
public:
    using SecretReader = std::function<QString(const QString &)>;
    explicit Controller(QString path, SecretReader readSecret = cq::secrets::read);
    ~Controller() override;
    QVariantList chats() const;
    QVariantList providers() const;
    QVariantList assistants() const;
    QVariantMap settings() const { return state.settings; }
    QVariantMap current() const { return selected; }
    QAbstractItemModel *messages() { return &model; }
    bool busy() const { return working || !activeReply.isEmpty(); }
    bool navigating() const { return working; }
    QString generatingChat() const { return activeReply; }
    bool generating() const { return !activeReply.isEmpty() && activeReply == selected.value("id"); }
    bool hasOlder() const { return more; }
    bool hasNewer() const { return newerAvailable; }
    bool hasMoreChats() const { return moreChats; }
    QString error() const {
        return issue.isEmpty() ? replyErrors.value(selected.value("id").toString()) : issue;
    }
    void open();
    Q_INVOKABLE void selectChat(QString id);
    Q_INVOKABLE void newChat(QStringList drafts = {});
    Q_INVOKABLE void older();
    Q_INVOKABLE void newer();
    Q_INVOKABLE void latest();
    Q_INVOKABLE void loadMoreChats();
    Q_INVOKABLE void search(QString term, int offset);
    Q_INVOKABLE void locate(QString id, qint64 sequence);
    Q_INVOKABLE void renameChat(QString title, QString id = {});
    Q_INVOKABLE void suggestTitle(QString id, int requestId);
    Q_INVOKABLE void deleteChat(QString id = {});
    Q_INVOKABLE void pinChat(QString id, bool pinned);
    Q_INVOKABLE void truncate(qint64 sequence);
    Q_INVOKABLE bool hasMessagesAfter(qint64 sequence) const { return newerAvailable || model.lastSequence() > sequence; }
    Q_INVOKABLE void forkChat(qint64 sequence, QString title, QString provider = {}, QString modelId = {});
    Q_INVOKABLE void exportMarkdown(QUrl destination);
    Q_INVOKABLE QVariantList clipboardAttachments() const;
    Q_INVOKABLE void send(QString text, QVariantList files, QString provider, QString modelId,
                          QString assistant, qint64 replaceFrom, bool regenerate);
    Q_INVOKABLE void stop() { cancelled = true; }
    Q_INVOKABLE void saveProvider(QVariantMap draft, QString key);
    Q_INVOKABLE void saveAssistant(QVariantMap draft);
    Q_INVOKABLE void preferences(QVariantMap draft, QString key);
    Q_INVOKABLE void removeProfile(bool provider, QString id);
    Q_INVOKABLE void discover(QVariantMap draft, QString key);
    Q_INVOKABLE void copyText(QString text);
    Q_INVOKABLE void openLink(QUrl url);
signals:
    void stateChanged();
    void activityChanged();
    void pageChanged();
    void errorChanged();
    void jumpToLatest();
    void located(int index, qint64 sequence);
    void searchFinished(QString term, int offset, QVariantList rows, bool hasMore, QString error);
    void acceptedTurn(bool consumedDraft);
    void saved(QString profileId);
    void modelsFound(QStringList models);
    void titleSuggested(int requestId, QString title, QString error);

private:
    using Task = std::function<void(cq::Workspace &)>;
    void run(Task task, bool preparingReply = false);
    void stream(cq::Row chat, cq::ConversationTitle title);
    void finishTitle(QString id, cq::ConversationTitle request, QString title);
    void restoreReply();
    void finishReply();
    void refresh(cq::Workspace &w, QString id, bool reload = true);
    void page(cq::Workspace &w, const QString &id, qint64 boundary, MessageModel::LoadMode mode);
    void post(std::function<void()> fn);
    void edit(std::function<QString(cq::Workspace &)> task);
    QString path;
    SecretReader readSecret;
    QThreadPool worker;
    QThreadPool replyWorker;
    QThreadPool titleWorker;
    QSemaphore titleSlots{8};
    std::atomic_bool closing = false;
    // Accessed only by the workspace worker. A manual rename revokes the pending title.
    QHash<QString, QString> pendingTitles;
    std::unique_ptr<cq::Workspace> workspace;
    std::atomic_bool cancelled = false;
    cq::WorkspaceState state;
    cq::Row selected;
    MessageModel model;
    QString issue;
    QString activeReply, liveText, liveThought;
    QHash<QString, QString> replyErrors;
    bool replyStarted = false, replyFinished = false;
    bool working = false, more = false;
    bool newerAvailable = false, moreChats = false;
    std::atomic_uint searchSerial = 0;
};
