#include "protocol.h"
#include <QHostAddress>
#include <QJsonDocument>
#include <limits>
namespace cq {
using Obj = QJsonObject;
using Arr = QJsonArray;
Api apiFor(const QString &type) {
    if (type == "anthropic")
        return Api::Messages;
    if (type == "responses")
        return Api::Responses;
    if (type == "openai-compatible")
        return Api::Chat;
    throw std::runtime_error("Unknown provider protocol");
}
QUrl endpoint(const QString &base, Api api, bool models) {
    QUrl url(base.trimmed(), QUrl::StrictMode);
    auto host = url.host();
    if (!url.isValid() || host.isEmpty() || url.authority().contains('@') || url.hasQuery() ||
        url.hasFragment() ||
        (url.scheme() != "https" &&
         !(url.scheme() == "http" && (host == "localhost" || QHostAddress(host).isLoopback()))))
        throw std::runtime_error("Invalid provider URL");
    auto path = url.path();
    while (path.endsWith('/'))
        path.chop(1);
    const QString suffix = api == Api::Chat        ? "/chat/completions"
                           : api == Api::Responses ? "/responses"
                                                   : "/messages";
    if (path.endsWith(suffix))
        path.chop(suffix.size());
    url.setPath(path + (models ? "/models" : suffix));
    return url;
}
void Sse::endLine() {
    if (firstLine) {
        firstLine = false;
        if (line.startsWith("\xef\xbb\xbf"))
            line.remove(0, 3);
    }
    if (line.isEmpty()) {
        if (!data.isEmpty()) {
            data.chop(1);
            receive(data);
            data.clear();
        }
    } else if (line == "data" || line.startsWith("data:")) {
        auto value = QByteArrayView(line).sliced(qMin(qsizetype(5), line.size()));
        if (value.startsWith(' '))
            value = value.sliced(1);
        data.append(value);
        data.append('\n');
    }
    line.clear();
}
void Sse::feed(QByteArrayView bytes) {
    for (char c : bytes) {
        if (c == '\n' && skipLf) {
            skipLf = false;
            continue;
        }
        skipLf = c == '\r';
        if (c == '\r' || c == '\n')
            endLine();
        else
            line.append(c);
        if (line.size() + data.size() > 16 * 1024 * 1024)
            throw std::runtime_error("Stream event too large");
    }
}
void Sse::finish() {
    if (!line.isEmpty())
        endLine();
    endLine();
}

static Obj project(Api api, const Row &row, qint64 &cost) {
    const bool user = row.value("role").toInt() == 1;
    Arr content;
    for (const auto &v : parseArray(row.value("content_json").toString())) {
        auto p = v.toObject();
        auto type = p.value("type").toString();
        if (type == "text" || type == "document") {
            auto text = p.value("Text").toString();
            if (type == "document")
                text.prepend("[" + p.value("FileName").toString() + "]\n");
            for (auto c : text)
                cost += c.unicode() < 128 ? 1 : 3;
            content.append(
                Obj{{"type", api == Api::Responses ? (user ? "input_text" : "output_text") : "text"},
                    {"text", text}});
        } else if (type == "image" && user) {
            auto uri = p.value("DataUri").toString();
            if (!uri.startsWith("data:image/") || !uri.contains(";base64,"))
                continue;
            cost += 4000;
            if (api == Api::Chat)
                content.append(Obj{{"type", "image_url"}, {"image_url", Obj{{"url", uri}}}});
            if (api == Api::Responses)
                content.append(Obj{{"type", "input_image"}, {"image_url", uri}});
            if (api == Api::Messages)
                content.append(Obj{{"type", "image"},
                                   {"source", Obj{{"type", "base64"},
                                                  {"media_type", p.value("MediaType")},
                                                  {"data", uri.section(',', 1)}}}});
        }
    }
    if (content.isEmpty())
        return {};
    return Obj{{"role", user ? "user" : "assistant"}, {"content", content}};
}
QJsonArray history(Store &db, const Row &chat, Api api) {
    QList<Obj> newest;
    auto prompt = chat.value("system_prompt").toString();
    qint64 remaining = chat.value("context_token_limit").toLongLong();
    remaining = (remaining > 0 ? remaining : 32000) * 4 - prompt.size() * 3;
    qint64 before = std::numeric_limits<qint64>::max();
    bool full = false;
    while (!full) {
        const auto page = db.page(chat.value("id").toString(), before, 16);
        if (page.isEmpty())
            break;
        for (const auto &row : page) {
            before = row.value("sequence").toLongLong();
            if (row.value("role") != 1 && row.value("role") != 2)
                continue;
            qint64 cost = 16;
            auto message = project(api, row, cost);
            if (message.isEmpty())
                continue;
            if (!newest.isEmpty() && cost > remaining) {
                full = true;
                break;
            }
            remaining -= cost;
            newest.append(message);
        }
    }
    while (!newest.isEmpty() && newest.last().value("role") == "assistant")
        newest.removeLast();
    Arr result;
    if (!prompt.isEmpty() && api == Api::Chat)
        result.append(Obj{{"role", "system"}, {"content", prompt}});
    for (auto it = newest.crbegin(); it != newest.crend(); ++it)
        result.append(*it);
    return result;
}
Obj requestBody(Api api, const Row &chat, const Arr &input, const QList<Tool> &tools, const QString &effort) {
    Obj body{{"model", chat.value("model_id").toString()},
             {"stream", true},
             {api == Api::Responses ? "input" : "messages", input}};
    for (const auto key : {"temperature", "top_p"})
        if (!chat.value(key).isNull())
            body[key] = chat.value(key).toDouble();
    const int limit = chat.value("max_output_tokens").toInt();
    if (limit > 0 || api == Api::Messages)
        body[api == Api::Responses ? "max_output_tokens" : "max_tokens"] = limit > 0 ? limit : 4096;
    const auto system = chat.value("system_prompt").toString();
    if (!system.isEmpty() && api != Api::Chat)
        body[api == Api::Responses ? "instructions" : "system"] = system;
    if (api == Api::Chat) {
        body["stream_options"] = Obj{{"include_usage", true}};
        if (!effort.isEmpty())
            body["reasoning_effort"] = effort;
    }
    if (api == Api::Responses && !effort.isEmpty())
        body["reasoning"] = Obj{{"effort", effort}};
    if (api == Api::Messages && !effort.isEmpty()) {
        body["thinking"] = effort == "none" ? Obj{{"type", "disabled"}} : Obj{{"type", "adaptive"}};
        if (effort != "none")
            body["output_config"] = Obj{{"effort", effort}};
    }
    Arr defs;
    for (const auto &t : tools) {
        Obj fn{{"name", t.name},
               {"description", t.description},
               {api == Api::Messages ? "input_schema" : "parameters", t.schema}};
        if (api == Api::Chat)
            fn = Obj{{"type", "function"}, {"function", fn}};
        if (api == Api::Responses)
            fn["type"] = "function";
        defs.append(fn);
    }
    if (!defs.isEmpty())
        body["tools"] = defs;
    return body;
}
static void readUsage(Row &out, Obj src) {
    for (auto pair : {std::pair{"input_tokens", "prompt_tokens"},
                      {"output_tokens", "completion_tokens"},
                      {"prompt_tokens", "prompt_tokens"},
                      {"completion_tokens", "completion_tokens"},
                      {"total_tokens", "total_tokens"}}) {
        if (src.value(pair.first).isDouble())
            out[pair.second] = src.value(pair.first).toInteger();
    }
    if (!src.contains("total_tokens") && out.contains("prompt_tokens") && out.contains("completion_tokens"))
        out["total_tokens"] =
            out.value("prompt_tokens").toLongLong() + out.value("completion_tokens").toLongLong();
}
void Round::consume(Api api, const QByteArray &data, const Delta &notify) {
    if (data == "[DONE]") {
        if (api == Api::Chat)
            completed = true;
        return;
    }
    if (data.trimmed().isEmpty())
        return;
    const auto doc = QJsonDocument::fromJson(data);
    if (!doc.isObject())
        throw std::runtime_error("Invalid provider stream");
    const auto obj = doc.object();
    const auto type = obj.value("type").toString();
    if (obj.contains("error") || type == "response.failed" || type == "response.incomplete")
        throw std::runtime_error("Provider reported an error");
    QString t, r;
    if (api == Api::Chat) {
        readUsage(usage, obj.value("usage").toObject());
        const auto choices = obj.value("choices").toArray();
        if (!choices.isEmpty()) {
            const auto choice = choices.first().toObject();
            const auto delta = choice.value("delta").toObject();
            t = delta.value("content").toString();
            r = delta.value("reasoning_content").toString(delta.value("reasoning").toString());
            for (const auto &v : delta.value("tool_calls").toArray()) {
                auto item = v.toObject();
                auto &call = calls[item.value("index").toInt()];
                call.id += item.value("id").toString();
                auto fn = item.value("function").toObject();
                call.name += fn.value("name").toString();
                call.arguments += fn.value("arguments").toString();
            }
            if (choice.value("finish_reason").isString())
                completed = true;
        }
    } else if (api == Api::Responses) {
        if (type == "response.output_text.delta")
            t = obj.value("delta").toString();
        if (type == "response.reasoning_summary_text.delta" || type == "response.reasoning_text.delta")
            r = obj.value("delta").toString();
        if (type == "response.output_item.done") {
            auto item = obj.value("item").toObject();
            outputItems.append(item);
            if (item.value("type") == "function_call")
                calls[obj.value("output_index").toInt()] = {item.value("call_id").toString(),
                                                            item.value("name").toString(),
                                                            item.value("arguments").toString()};
        }
        if (type == "response.completed") {
            completed = true;
            readUsage(usage, obj.value("response").toObject().value("usage").toObject());
        }
    } else {
        const int i = obj.value("index").toInt();
        if (type == "content_block_start") {
            auto block = obj.value("content_block").toObject();
            blocks[i] = block;
            if (block.value("type") == "tool_use")
                calls[i] = {block.value("id").toString(), block.value("name").toString(), {}};
            t = block.value("text").toString();
            r = block.value("thinking").toString();
        }
        if (type == "content_block_delta") {
            auto delta = obj.value("delta").toObject();
            t = delta.value("text").toString();
            r = delta.value("thinking").toString();
            for (auto key : {"text", "thinking", "signature"})
                if (delta.contains(key))
                    blocks[i][key] = blocks[i].value(key).toString() + delta.value(key).toString();
            if (delta.contains("partial_json"))
                calls[i].arguments += delta.value("partial_json").toString();
        }
        if (type == "content_block_stop" && calls.contains(i)) {
            if (calls[i].arguments.isEmpty())
                calls[i].arguments = QString::fromUtf8(
                    QJsonDocument(blocks[i].value("input").toObject()).toJson(QJsonDocument::Compact));
            blocks[i]["input"] = QJsonDocument::fromJson(calls[i].arguments.toUtf8()).object();
        }
        if (type == "message_start")
            readUsage(usage, obj.value("message").toObject().value("usage").toObject());
        if (type == "message_delta")
            readUsage(usage, obj.value("usage").toObject());
        if (type == "message_stop")
            completed = true;
    }
    text += t;
    reasoning += r;
    if (!t.isEmpty() || !r.isEmpty())
        notify(t, r);
}
void Round::replay(Api api, Arr &input, const QStringList &results) const {
    Arr toolCalls, replies;
    if (api == Api::Responses)
        for (const auto &v : outputItems)
            input.append(v);
    int n = 0;
    for (const auto &c : calls) {
        auto result = results.at(n++);
        if (api == Api::Messages)
            replies.append(Obj{{"type", "tool_result"}, {"tool_use_id", c.id}, {"content", result}});
        if (api == Api::Responses)
            input.append(Obj{{"type", "function_call_output"}, {"call_id", c.id}, {"output", result}});
        if (api == Api::Chat) {
            toolCalls.append(Obj{{"type", "function"},
                                 {"id", c.id},
                                 {"function", Obj{{"name", c.name}, {"arguments", c.arguments}}}});
            replies.append(Obj{{"role", "tool"}, {"tool_call_id", c.id}, {"content", result}});
        }
    }
    if (api == Api::Messages) {
        Arr content;
        for (const auto &b : blocks)
            content.append(b);
        input.append(Obj{{"role", "assistant"}, {"content", content}});
        input.append(Obj{{"role", "user"}, {"content", replies}});
    }
    if (api == Api::Chat) {
        Obj assistant{{"role", "assistant"}, {"content", text}, {"tool_calls", toolCalls}};
        if (!reasoning.isEmpty())
            assistant["reasoning_content"] = reasoning;
        input.append(assistant);
        for (auto v : replies)
            input.append(v);
    }
}
} // namespace cq
