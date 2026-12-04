#pragma once
#include "generation.h"
#include <QUrl>
#include <optional>
namespace cq {
struct WorkspaceState {
    Rows chats, providers, assistants;
    Row settings;
};
struct ConversationTitle {
    QString provisional, question, reply, messageId;
    Api api = Api::Chat;
    QUrl url;
    QString model, key;
    QString generate(const std::atomic_bool &stop) const;
};
class Workspace {
public:
    explicit Workspace(const QString &path) : db(path) {}
    WorkspaceState state();
    void renameChat(const QString &id, const QString &title);
    void deleteChat(const QString &id);
    void truncate(const QString &id, qint64 sequence);
    QString forkChat(const QString &source, qint64 sequence, const QString &title,
                     const QString &provider = {}, const QString &model = {});
    void exportMarkdown(const QString &chatId, const QString &file);
    void reply(const Row &chat, const std::function<QString(const QString &)> &readSecret,
               const std::atomic_bool &stop, const Delta &delta, ConversationTitle &title);
    bool applyTitle(const QString &id, const ConversationTitle &request, const QString &title);
    ConversationTitle titleForChat(const QString &id, const std::function<QString(const QString &)> &readSecret);
    QString saveProvider(Row draft, const QString &key);
    QString saveAssistant(Row draft);
    void savePreferences(const Row &draft, const QString &searchKey);
    void removeProfile(bool provider, const QString &id);
    Row prepareTurn(const QString &chatId, const QString &provider, const QString &model,
                    const QString &assistant, QJsonArray parts, qint64 replaceFrom,
                    std::optional<QList<int>> retainedParts = std::nullopt, ConversationTitle *title = nullptr);
    Store db;
};
QJsonArray compose(const QString &text, const QList<QUrl> &files);
} // namespace cq
