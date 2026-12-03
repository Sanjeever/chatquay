#pragma once
#include <QJsonArray>
#include <QSqlDatabase>
#include <QVariantMap>
#include <functional>
#include <stdexcept>

namespace cq {
using Row = QVariantMap;
using Rows = QList<Row>;
QString newId();
qint64 ticks();
QString compact(const QJsonArray &array);
QJsonArray parseArray(const QString &text);

// One connection per worker. Bind all values. Transactions may not nest.
class Store {
public:
    explicit Store(const QString &file);
    ~Store();
    Q_DISABLE_COPY_MOVE(Store)
    Rows query(const QString &sql, const QVariantList &args = {});
    void transaction(const std::function<void()> &work);
    Rows page(const QString &chat, qint64 before, int limit);
    QString createChat();
    Row append(const QString &chat, int role, const QJsonArray &parts, const QString &model = {},
               const Row &usage = {});
    void setSetting(const QString &key, const QString &value);
    Row settings();

private:
    void migrate();
    QSqlDatabase db;
};
} // namespace cq
