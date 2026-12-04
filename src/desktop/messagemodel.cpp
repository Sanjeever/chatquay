#include "messagemodel.h"
#include <QJsonObject>
#include <limits>
int MessageModel::rowCount(const QModelIndex &parent) const { return parent.isValid() ? 0 : entries.size(); }
qint64 MessageModel::firstSequence() const {
    return entries.isEmpty() ? std::numeric_limits<qint64>::max() : entries.first().sequence;
}
QHash<int, QByteArray> MessageModel::roleNames() const {
    return {{Author, "author"},     {Body, "body"},           {Thought, "thought"},
            {Tools, "toolDetails"}, {Images, "images"},       {Documents, "documents"},
            {Sequence, "sequence"}, {Streaming, "streaming"}, {Tokens, "tokens"}, {ModelId, "replyModel"},
            {AttachmentRefs, "attachmentRefs"}};
}
QVariant MessageModel::data(const QModelIndex &idx, int role) const {
    if (!idx.isValid() || idx.row() < 0 || idx.row() >= entries.size())
        return {};
    const auto &e = entries.at(idx.row());
    switch (role) {
    case Author:
        return e.role;
    case Body:
        return e.body;
    case Thought:
        return e.thought;
    case Tools:
        return e.tools;
    case Images:
        return e.images;
    case Documents:
        return e.documents;
    case Sequence:
        return e.sequence;
    case Streaming:
        return e.live;
    case Tokens:
        return e.tokens;
    case ModelId:
        return e.modelId;
    case AttachmentRefs:
        return e.attachmentRefs;
    }
    return {};
}
void MessageModel::load(cq::Rows rows, LoadMode mode) {
    QList<Entry> page;
    for (auto it = rows.crbegin(); it != rows.crend(); ++it) {
        Entry e;
        e.role = it->value("role").toInt();
        e.sequence = it->value("sequence").toLongLong();
        e.tokens = it->value("total_tokens").toInt();
        e.modelId = it->value("model_id").toString();
        const auto parts = it->value("parts").value<QJsonArray>();
        for (qsizetype i = 0; i < parts.size(); ++i) {
            auto p = parts.at(i).toObject();
            auto type = p.value("type").toString();
            if (e.role == 1 && (type == "document" || type == "image"))
                e.attachmentRefs.append(QVariantMap{{"partIndex", i}, {"name", p.value("FileName").toString()}});
            if (type == "text")
                e.body += p.value("Text").toString();
            if (type == "reasoning")
                e.thought += p.value("Text").toString();
            if (type == "document")
                e.documents.append(p.value("FileName").toString());
            if (type == "image") {
                const auto uri = p.value("DataUri").toString();
                if (uri.startsWith("data:image/png;base64,") || uri.startsWith("data:image/jpeg;base64,") ||
                    uri.startsWith("data:image/gif;base64,") || uri.startsWith("data:image/webp;base64,"))
                    e.images.append(uri);
            }
            if (type == "tool_call" || type == "tool_result")
                e.tools += p.value("Name").toString() + "\n" +
                           p.value(type == "tool_call" ? "ArgumentsJson" : "Content").toString() + "\n";
        }
        page.append(std::move(e));
    }
    if (mode == FinishReply) {
        const bool live = !entries.isEmpty() && entries.last().live;
        if (!page.isEmpty() && page.last().role == 2) {
            if (live) {
                entries.last() = std::move(page.last());
                const auto last = index(entries.size() - 1);
                emit dataChanged(last, last);
            } else if (page.last().sequence > lastSequence()) {
                beginInsertRows({}, entries.size(), entries.size());
                entries.append(std::move(page.last()));
                endInsertRows();
            }
        } else if (live) {
            beginRemoveRows({}, entries.size() - 1, entries.size() - 1);
            entries.removeLast();
            endRemoveRows();
        }
        return;
    }
    if (mode != Replace) {
        if (page.isEmpty())
            return;
        const int start = mode == Prepend ? 0 : entries.size();
        beginInsertRows({}, start, start + page.size() - 1);
        if (mode == Prepend)
            page.swap(entries);
        entries.append(std::move(page));
        endInsertRows();
    } else {
        beginResetModel();
        entries = std::move(page);
        endResetModel();
    }
}
void MessageModel::startReply(const QString &modelId) {
    if (!entries.isEmpty() && entries.last().role == 2)
        return;
    Entry e;
    e.sequence = lastSequence() + 1;
    e.role = 2;
    e.live = true;
    e.modelId = modelId;
    beginInsertRows({}, entries.size(), entries.size());
    entries.append(e);
    endInsertRows();
}
void MessageModel::delta(const QString &text, const QString &thought) {
    if ((text.isEmpty() && thought.isEmpty()) || entries.isEmpty() || !entries.last().live)
        return;
    auto &e = entries.last();
    QList<int> roles;
    if (!text.isEmpty()) {
        e.body += text;
        roles.append(Body);
    }
    if (!thought.isEmpty()) {
        e.thought += thought;
        roles.append(Thought);
    }
    auto idx = index(entries.size() - 1);
    emit dataChanged(idx, idx, roles);
}
