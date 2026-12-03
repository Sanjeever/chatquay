#pragma once
#include "tools.h"
namespace cq {
struct Answer {
    QString text, reasoning;
    QJsonArray tools;
    Row usage;
    QJsonArray parts() const;
};
void generate(Store &db, const Row &chat, const Row &provider, const QString &key, const Row &settings,
              const std::atomic_bool &stop, Answer &answer, const Delta &update);
} // namespace cq
