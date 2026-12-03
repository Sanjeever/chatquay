#pragma once
#include "generation.h"
#include <QUrl>
namespace cq {
struct WorkspaceState {
    Rows chats, providers, assistants;
    Row settings;
};
class Workspace {
public:
    explicit Workspace(const QString &path) : db(path) {}
    WorkspaceState state();
    void saveProvider(Row draft, const QString &key);
    void saveAssistant(Row draft);
    void savePreferences(const Row &draft, const QString &searchKey);
    void removeProfile(bool provider, const QString &id);
    Row prepareTurn(const QString &chatId, const QString &provider, const QString &model,
                    const QString &assistant, const QJsonArray &parts, qint64 replaceFrom);
    Store db;
};
QJsonArray compose(const QString &text, const QList<QUrl> &files);
}
