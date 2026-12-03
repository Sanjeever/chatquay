#pragma once
#include <QString>
namespace cq::secrets {
QString read(const QString &key);
void write(const QString &key, const QString &value);
void remove(const QString &key);
} // namespace cq::secrets
