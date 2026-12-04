#pragma once
#include "store.h"
#include <QAbstractListModel>

class MessageModel : public QAbstractListModel {
    Q_OBJECT
public:
    enum Role {
        Author = Qt::UserRole + 1,
        Body,
        Thought,
        Tools,
        Images,
        Documents,
        Sequence,
        Streaming,
        Tokens,
        ModelId,
        AttachmentRefs
    };
    int rowCount(const QModelIndex &parent = {}) const override;
    QVariant data(const QModelIndex &idx, int role) const override;
    QHash<int, QByteArray> roleNames() const override;
    enum LoadMode { Replace, Prepend, Append, FinishReply };
    void load(cq::Rows rows, LoadMode mode);
    void startReply(const QString &modelId);
    void delta(const QString &text, const QString &thought);
    qint64 firstSequence() const;
    qint64 lastSequence() const { return entries.isEmpty() ? -1 : entries.last().sequence; }

private:
    struct Entry {
        int role{};
        qint64 sequence{};
        QString body, thought, tools, modelId;
        QStringList images, documents;
        QVariantList attachmentRefs;
        int tokens{};
        bool live{};
    };
    QList<Entry> entries;
};
