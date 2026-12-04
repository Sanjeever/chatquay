#include "transport.h"
#include <QtTest>
using namespace cq;
class ProtocolTest : public QObject {
    Q_OBJECT
private slots:
    void framing() {
        QList<QByteArray> events;
        Sse s([&](auto v) { events.append(v); });
        for (auto c : QByteArray("\xef\xbb\xbf"
                                 "data: 你\r:hi\r\ndata: two\r\n\r\ndata: EOF"))
            s.feed(QByteArray(1, c));
        s.finish();
        QCOMPARE(events, (QList<QByteArray>{"你\ntwo", "EOF"}));
    }
    void endpoints() {
        QCOMPARE(endpoint("https://example.org/v1/responses", Api::Responses, true).path(), "/v1/models");
        QCOMPARE(endpoint("http://[::1]:8080/v1", Api::Chat).path(), "/v1/chat/completions");
        const QString lan = "http://192.168.10.165:8080/v1/chat/completions";
        QCOMPARE(endpoint(lan, Api::Chat), QUrl(lan));
        QCOMPARE(endpoint(lan, Api::Chat, true), QUrl("http://192.168.10.165:8080/v1/models"));
        QCOMPARE(endpoint("http://example.org/v1", Api::Responses), QUrl("http://example.org/v1/responses"));
        for (auto u :
             {"http:///v1", "http://a@host", "ftp://example.org/v1", "file:///etc", "https://ok/?k=v", "https://ok/#x"})
            QVERIFY_THROWS_EXCEPTION(std::runtime_error, endpoint(u, Api::Chat));
        QVERIFY(!Transport::request(Api::Chat, QUrl(), {}).hasRawHeader("Authorization"));
    }
    void protocolRounds() {
        for (auto api : {Api::Chat, Api::Messages, Api::Responses}) {
            Row chat{{"model_id", "m"}, {"system_prompt", "hello"}, {"max_output_tokens", 2000}};
            auto body = requestBody(api, chat, {}, {{"test", "test", {{"type", "object"}}}}, "high");
            QCOMPARE(body.value("tools").toArray().size(), 1);
            Round r;
            auto feed = [&](QByteArray b) { r.consume(api, b, [](auto, auto) {}); };
            if (api == Api::Chat) {
                feed(
                    R"({"choices":[{"delta":{"tool_calls":[{"index":0,"id":"a","function":{"name":"test","arguments":"{}"}}]}}]})");
                feed("[DONE]");
            } else if (api == Api::Responses) {
                feed(
                    R"({"type":"response.output_item.done","item":{"type":"function_call","call_id":"a","name":"test","arguments":"{}"}})");
                feed(
                    R"({"type":"response.completed","response":{"usage":{"input_tokens":7,"output_tokens":2}}})");
            } else {
                feed(
                    R"({"type":"content_block_start","index":1,"content_block":{"type":"tool_use","name":"test","id":"a","input":{}}})");
                feed(R"({"type":"content_block_stop","index":1})");
                feed(R"({"type":"message_stop"})");
            }
            QVERIFY(r.completed);
            QCOMPARE(r.calls.first().arguments, "{}");
            QJsonArray input;
            r.replay(api, input, {"value"});
            QCOMPARE(input.size(), 2);
            QVERIFY(compact(input).contains("value"));
        }
    }
};
QTEST_GUILESS_MAIN(ProtocolTest)
#include "protocol_test.moc"
