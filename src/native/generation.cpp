#include "generation.h"
#include <QRegularExpression>
namespace cq {
QJsonArray Answer::parts() const {
    auto result = tools;
    auto body = text;
    auto thought = reasoning;
    if (thought.isEmpty() && body.contains("<think", Qt::CaseInsensitive)) {
        static const QRegularExpression tag(R"(<think(?:\s[^>]*)?>(.*?)(?:</think\s*>|$))",
                                            QRegularExpression::DotMatchesEverythingOption |
                                                QRegularExpression::CaseInsensitiveOption);
        auto matches = tag.globalMatch(text);
        while (matches.hasNext()) {
            auto m = matches.next();
            if (!thought.isEmpty())
                thought += '\n';
            thought += m.captured(1);
        }
        body.remove(tag);
    }
    if (!thought.isEmpty())
        result.append(QJsonObject{{"type", "reasoning"}, {"Text", thought}});
    if (!body.isEmpty())
        result.append(QJsonObject{{"type", "text"}, {"Text", body}});
    return result;
}
void generate(Store &db, const Row &chat, const Row &provider, const QString &key, const Row &settings,
              const std::atomic_bool &stop, Answer &answer, const Delta &update) {
    const auto api = apiFor(provider.value("provider_type").toString());
    const auto url = endpoint(provider.value("base_url").toString(), api);
    Transport network(stop);
    ToolBox tools(settings, network, stop);
    auto input = history(db, chat, api);
    auto effort = settings.value("effort:" + provider.value("id").toString()).toString();
    for (int step = 0; step < 8; ++step) {
        auto body = requestBody(api, chat, input, tools.available, effort);
        auto round = network.stream(api, url, key, body, [&](auto &t, auto &r) {
            answer.text += t;
            answer.reasoning += r;
            update(t, r);
        });
        for (auto it = round.usage.cbegin(); it != round.usage.cend(); ++it)
            answer.usage[it.key()] = answer.usage.value(it.key()).toLongLong() + it.value().toLongLong();
        if (round.calls.isEmpty())
            return;
        QStringList results;
        for (const auto &call : round.calls) {
            if (stop)
                throw Stopped{};
            if (call.name.isEmpty() || call.id.isEmpty())
                throw std::runtime_error("Invalid tool call");
            answer.tools.append(QJsonObject{{"type", "tool_call"},
                                            {"CallId", call.id},
                                            {"Name", call.name},
                                            {"ArgumentsJson", call.arguments}});
            auto result = tools.execute(call);
            results.append(result);
            answer.tools.append(QJsonObject{
                {"type", "tool_result"}, {"CallId", call.id}, {"Name", call.name}, {"Content", result}});
        }
        round.replay(api, input, results);
    }
    throw std::runtime_error("Tool round limit reached");
}
} // namespace cq
