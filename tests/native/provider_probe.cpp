#include "workspace.h"
#include <QCoreApplication>
#include <QElapsedTimer>
#include <QTextStream>
#include <cstdio>

int main(int argc, char **argv) {
    QCoreApplication app(argc, argv);
    if (argc != 3)
        return 2;
    QTextStream input(stdin), output(stdout);
    const auto key = input.readLine();
    const QString base = app.arguments().at(1), model = app.arguments().at(2);
    bool ok = true;
    for (const QString &type : {QString("openai-compatible"), QString("responses"), QString("anthropic")}) {
        try {
            cq::Workspace w(":memory:");
            cq::Row provider{{"id", "probe"},    {"name", "Probe"},        {"provider_type", type},
                             {"base_url", base}, {"default_model", model}, {"effort", "high"}};
            w.saveProvider(provider, {});
            w.saveAssistant(
                {{"name", "Probe"}, {"context_token_limit", 1000000}, {"max_output_tokens", 2048}});
            auto chat = w.prepareTurn(w.db.createChat(), "probe", model,
                                      w.state().assistants.first().value("id").toString(),
                                      cq::compose("Reply with the single word OK.", {}), -1);
            std::atomic_bool stop = false;
            cq::Answer answer;
            int deltas = 0;
            QElapsedTimer time;
            time.start();
            cq::generate(w.db, chat, provider, key, w.db.settings(), stop, answer,
                         [&](auto &, auto &) { ++deltas; });
            if (answer.text.trimmed().isEmpty())
                throw std::runtime_error("No answer text");
            output << type << " completed, " << deltas << " deltas, " << answer.text.size()
                   << " answer characters, " << time.elapsed() << " ms" << Qt::endl;
        } catch (const std::exception &e) {
            output << type << " failed: " << e.what() << Qt::endl;
            ok = false;
        }
    }
    return ok ? 0 : 1;
}
