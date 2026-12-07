use std::path::PathBuf;

use chatquay::{
    generation::Generation,
    model::*,
    protocol::{self, Round, Sse},
    store::{PAGE, Store, Turn},
};
use serde_json::json;
use tokio::{
    io::{AsyncReadExt, AsyncWriteExt},
    net::TcpListener,
    time::{Duration, timeout},
};
use tokio_util::sync::CancellationToken;

fn fixture(base_url: String) -> (tempfile::TempDir, PathBuf, Store, Provider, Model) {
    let dir = tempfile::tempdir().unwrap();
    let path = dir.path().join("test.sqlite");
    let store = Store::open(&path).unwrap();
    let mut provider = Provider {
        id: id(),
        name: "Local".into(),
        api: Api::Chat,
        base_url,
        models: vec!["demo".into()],
        effort: String::new(),
    };
    store.save_provider(&mut provider).unwrap();
    let model = Model {
        provider: provider.id.clone(),
        name: "demo".into(),
    };
    (dir, path, store, provider, model)
}

#[test]
fn long_history_search_branch_edit_export_and_cascade() {
    let (_dir, path, mut store, provider, model) = fixture("http://127.0.0.1/v1".into());
    let source = ReplySource {
        provider: provider.name,
        model: model.name.clone(),
    };
    let assistant = Assistant {
        name: "Research".into(),
        prompt: "Explain clearly".into(),
        context_limit: Some(128),
        ..Default::default()
    };
    let send = |text: String| Turn::Send(vec![Part::Text(text)]);
    let chat = store
        .prepare(None, model.clone(), assistant.clone(), send("起点".into()))
        .unwrap()
        .chat;
    for index in 2..=2048 {
        if index % 2 == 0 {
            store
                .append_answer(
                    &chat.id,
                    vec![
                        Part::Text(format!("回复 {index}")),
                        Part::Reasoning("private reasoning".into()),
                    ],
                    Usage::default(),
                    source.clone(),
                )
                .unwrap();
        } else {
            store
                .prepare(
                    Some(&chat.id),
                    model.clone(),
                    Assistant::default(),
                    send(format!("检索_100% {index}{}", "\n中文".repeat(index % 31))),
                )
                .unwrap();
        }
    }
    let store = Store::open(&path).unwrap();
    let latest = store.page(&chat.id, i64::MAX, false, PAGE).unwrap();
    assert_eq!((latest[0].seq, latest[PAGE - 1].seq), (2017, 2048));
    assert_eq!(
        store.page(&chat.id, latest[0].seq, false, PAGE).unwrap()[PAGE - 1].seq,
        2016
    );
    let hits = store.search("检索_100% 999", 0).unwrap();
    assert_eq!(hits[0].seq, Some(999));
    assert!(store.search("private reasoning", 0).unwrap().is_empty());
    let mut store = Store::open(&path).unwrap();
    let branch_model = Model {
        provider: model.provider.clone(),
        name: "branch-model".into(),
    };
    let branch = store
        .fork(&chat.id, 1000, Some(branch_model), "分支")
        .unwrap();
    assert_eq!(branch.assistant.prompt, "Explain clearly");
    assert_eq!(
        store.timeline(&branch.id, 1, true, 1).unwrap()[0]
            .source
            .as_ref(),
        Some(&source),
    );
    let unconfirmed = store.prepare(
        Some(&branch.id),
        model.clone(),
        Assistant::default(),
        Turn::Edit {
            seq: 999,
            parts: vec![Part::Text("替换".into())],
            retained: Vec::new(),
            replace_following: false,
        },
    );
    assert!(matches!(
        unconfirmed,
        Err(error) if error.is::<chatquay::store::EditNeedsConfirmation>()
    ));
    assert_eq!(store.page(&branch.id, 998, true, PAGE).unwrap().len(), 2);
    store
        .prepare(
            Some(&branch.id),
            model,
            Assistant::default(),
            Turn::Edit {
                seq: 999,
                parts: vec![Part::Text("替换".into())],
                retained: Vec::new(),
                replace_following: true,
            },
        )
        .unwrap();
    let after = store.page(&branch.id, 998, true, PAGE).unwrap();
    assert_eq!(after[0].text(), "替换");
    assert_eq!(after.len(), 1);
    let mut markdown = Vec::new();
    store.export(&branch.id, &mut markdown).unwrap();
    let markdown = String::from_utf8(markdown).unwrap();
    assert!(markdown.starts_with("# 分支"));
    assert!(markdown.contains("## Assistant · Local · demo\n"));
    assert!(markdown.contains("替换") && !markdown.contains("private reasoning"));
    assert_eq!(store.page(&chat.id, 2047, true, 1).unwrap()[0].seq, 2048);
    store.delete(&branch.id).unwrap();
    assert!(store.page(&branch.id, 0, true, 1).unwrap().is_empty());
}

#[test]
fn sse_frames_and_tool_replay_across_protocols() {
    let mut sse = Sse::default();
    let mut events = Vec::new();
    for &byte in "\u{feff}data: 第\r\ndata: 二行\r\n\r\ndata: 尾".as_bytes() {
        sse.feed(&[byte], |event| {
            events.push(event.to_vec());
            Ok(())
        })
        .unwrap();
    }
    sse.finish(|event| {
        events.push(event.to_vec());
        Ok(())
    })
    .unwrap();
    assert_eq!(events, ["第\n二行".as_bytes(), "尾".as_bytes()]);
    assert!(protocol::endpoint("https://key@localhost/v1", Api::Chat, false).is_err());
    assert_eq!(
        protocol::endpoint("http://localhost/v1/messages/", Api::Messages, true)
            .unwrap()
            .path(),
        "/v1/models"
    );
    for (api, events, field) in [
        (
            Api::Chat,
            vec![
                json!({"choices":[{"delta":{"tool_calls":[{"index":0,"id":"one","function":{"name":"get_current_time","arguments":"{"}}]}}]}),
                json!({"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"}"}}]},"finish_reason":"tool_calls"}],"usage":{"total_tokens":5}}),
            ],
            "tool_call_id",
        ),
        (
            Api::Responses,
            vec![
                json!({"type":"response.output_item.done","output_index":0,"item":{"type":"function_call","call_id":"one","name":"get_current_time","arguments":"{}"}}),
                json!({"type":"response.completed","response":{"usage":{"total_tokens":5}}}),
            ],
            "call_id",
        ),
        (
            Api::Messages,
            vec![
                json!({"type":"content_block_start","index":0,"content_block":{"type":"tool_use","id":"one","name":"get_current_time","input":{}}}),
                json!({"type":"content_block_delta","index":0,"delta":{"partial_json":"{}"}}),
                json!({"type":"content_block_stop","index":0}),
                json!({"type":"message_start","message":{"usage":{"input_tokens":3}}}),
                json!({"type":"message_delta","usage":{"output_tokens":2}}),
                json!({"type":"message_stop"}),
            ],
            "tool_use_id",
        ),
    ] {
        let mut round = Round::default();
        for frame in events {
            round
                .consume(api, frame.to_string().as_bytes(), |_, _| {})
                .unwrap();
        }
        assert!(round.complete);
        assert_eq!(round.usage.total, 5);
        let mut input = Vec::new();
        round.replay(api, &mut input, &["fixture-result".into()]);
        let last = input.last().unwrap();
        let result = if api == Api::Messages {
            &last["content"][0]
        } else {
            last
        };
        assert_eq!(result[field], "one");
        assert!(result.to_string().contains("fixture-result"));
    }
}

#[test]
fn timeline_omits_attachment_bodies_and_fork_keeps_full_parts() {
    let (_dir, _path, mut store, _, model) = fixture("http://127.0.0.1/v1".into());
    let parts = vec![
        Part::Text("带附件".into()),
        Part::Document {
            name: "notes.txt".into(),
            text: "私有正文".into(),
        },
        Part::Image {
            name: "image.png".into(),
            mime: "image/png".into(),
            data: "AQID".into(),
        },
    ];
    let chat = store
        .prepare(None, model, Assistant::default(), Turn::Send(parts.clone()))
        .unwrap()
        .chat;
    let preview = store.timeline(&chat.id, 0, true, 1).unwrap().remove(0);
    assert_eq!(preview.text(), "带附件");
    assert!(
        matches!(&preview.parts[1],Part::Document {name,text} if name == "notes.txt" && text.is_empty())
    );
    assert!(
        matches!(&preview.parts[2],Part::Image {name,data,..} if name == "image.png" && data.is_empty())
    );
    assert_eq!(store.search("私有正文", 0).unwrap()[0].seq, Some(1));
    let branch = store.fork(&chat.id, 1, None, "复制").unwrap();
    assert_eq!(store.message(&branch.id, 1).unwrap().parts, parts);
    let mut output = Vec::new();
    store.export(&branch.id, &mut output).unwrap();
    let output = String::from_utf8(output).unwrap();
    assert!(output.contains("私有正文") && output.contains("data:image/png;base64,AQID"));
    store
        .prepare(
            Some(&branch.id),
            branch.model,
            Assistant::default(),
            Turn::Edit {
                seq: 1,
                parts: Vec::new(),
                retained: vec![2],
                replace_following: false,
            },
        )
        .unwrap();
    assert_eq!(
        store.message(&branch.id, 1).unwrap().parts,
        [parts[2].clone()]
    );
}

async fn request(stream: &mut tokio::net::TcpStream) -> Vec<u8> {
    let mut data = Vec::new();
    loop {
        let mut bytes = [0; 4096];
        let n = stream.read(&mut bytes).await.unwrap();
        assert!(n > 0);
        data.extend_from_slice(&bytes[..n]);
        if let Some(headers) = data.windows(4).position(|w| w == b"\r\n\r\n") {
            let length: usize = String::from_utf8_lossy(&data[..headers])
                .to_ascii_lowercase()
                .lines()
                .find_map(|line| {
                    line.strip_prefix("content-length:")
                        .map(|n| n.trim().parse().unwrap())
                })
                .unwrap();
            if data.len() >= headers + 4 + length {
                return data;
            }
        }
    }
}

#[cfg(any(target_os = "windows", target_os = "macos"))]
#[tokio::test(flavor = "multi_thread", worker_threads = 2)]
async fn stopping_one_live_conversation_leaves_the_other_running() {
    let server = TcpListener::bind("127.0.0.1:0").await.unwrap();
    let url = format!("http://{}/v1", server.local_addr().unwrap());
    let (finish_other, finish) = tokio::sync::oneshot::channel();
    let task = tokio::spawn(async move {
        let mut stopped = None;
        let mut other = None;
        for _ in 0..2 {
            let (mut socket, _) = server.accept().await.unwrap();
            let query = String::from_utf8(request(&mut socket).await).unwrap();
            let first = query.contains("hold-first");
            let marker = if first { "partial" } else { "second" };
            let delta = json!({"choices": [{"delta": {"content": marker}}]});
            socket.write_all(format!(
                "HTTP/1.1 200 OK\r\nContent-Type: text/event-stream\r\nConnection: close\r\n\r\ndata: {delta}\n\n"
            ).as_bytes()).await.unwrap();
            if first {
                stopped = Some(socket);
            } else {
                other = Some(socket);
            }
        }
        finish.await.unwrap();
        let mut stopped = stopped.unwrap();
        assert_eq!(stopped.read(&mut [0]).await.unwrap(), 0);
        other.unwrap().write_all(
            b"data: {\"choices\":[{\"delta\":{\"content\":\" finished\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n"
        ).await.unwrap();
    });
    let (_dir, path, mut store, _, model) = fixture(url);
    let [first, second] = ["hold-first", "hold-second"].map(|question| {
        store
            .prepare(
                None,
                model.clone(),
                Assistant::default(),
                Turn::Send(vec![Part::Text(question.into())]),
            )
            .unwrap()
            .chat
    });
    let runtime = tokio::runtime::Handle::current();
    let a = chatquay::generation::start(&runtime, path.clone(), first.clone());
    let b = chatquay::generation::start(&runtime, path, second.clone());
    timeout(Duration::from_secs(10), async {
        assert_eq!(a.updates.recv().await.unwrap().text, "partial");
        assert_eq!(b.updates.recv().await.unwrap().text, "second");
        a.stop.cancel();
        assert!(a.task.await.unwrap().unwrap().cancelled);
        assert!(!b.task.is_finished());
        finish_other.send(()).unwrap();
        assert!(!b.task.await.unwrap().unwrap().cancelled);
        task.await.unwrap();
    })
    .await
    .unwrap();
    assert_eq!(store.message(&first.id, 2).unwrap().text(), "partial");
    assert_eq!(
        store.message(&second.id, 2).unwrap().text(),
        "second finished"
    );
}

#[tokio::test(flavor = "multi_thread", worker_threads = 2)]
async fn local_stream_batches_utf8_replays_tool_and_persists_partial_reply() {
    let server = TcpListener::bind("127.0.0.1:0").await.unwrap();
    let url = format!("http://{}/v1", server.local_addr().unwrap());
    let task = tokio::spawn(async move {
        let (mut socket, _) = server.accept().await.unwrap();
        let first = String::from_utf8(request(&mut socket).await).unwrap();
        assert!(first.starts_with("POST /v1/chat/completions "));
        assert!(first.contains("get_current_time"));
        socket.write_all(b"HTTP/1.1 200 OK\r\nContent-Type: text/event-stream\r\nConnection: close\r\n\r\ndata: {\"choices\":[{\"delta\":{\"tool_calls\":[{\"index\":0,\"id\":\"time-1\",\"function\":{\"name\":\"get_current_time\",\"arguments\":\"{}\"}}]},\"finish_reason\":\"tool_calls\"}]}\r\n\r\ndata: [DONE]\r\n\r\n").await.unwrap();
        drop(socket);
        let (mut socket, _) = server.accept().await.unwrap();
        let second = String::from_utf8(request(&mut socket).await).unwrap();
        assert!(second.contains("\"tool_call_id\":\"time-1\"") && second.contains("utc"));
        socket
            .write_all(
                b"HTTP/1.1 200 OK\r\nContent-Type: text/event-stream\r\nConnection: close\r\n\r\n",
            )
            .await
            .unwrap();
        let mut chunks = Vec::new();
        chunks.extend_from_slice(
            "data: {\"choices\":[{\"delta\":{\"reasoning_content\":\"局部推理\"}}]}\r\n\r\n"
                .as_bytes(),
        );
        for _ in 0..24 {
            chunks.extend_from_slice(
                "data: {\"choices\":[{\"delta\":{\"content\":\"中文测试\"}}]}\r\n\r\n".as_bytes(),
            );
        }
        let split = chunks.iter().position(|b| *b >= 128).unwrap() + 1;
        socket.write_all(&chunks[..split]).await.unwrap();
        socket.write_all(&chunks[split..]).await.unwrap();
        let mut byte = [0; 1];
        assert_eq!(socket.read(&mut byte).await.unwrap(), 0);
    });
    let (_dir, path, mut store, provider, model) = fixture(url);
    let chat = store
        .prepare(
            None,
            model,
            Assistant::default(),
            Turn::Send(vec![Part::Text("你好".into())]),
        )
        .unwrap()
        .chat;
    let stop = CancellationToken::new();
    let generation = Generation::with_credentials(
        &store,
        &chat,
        provider,
        Settings::default(),
        String::new(),
        String::new(),
        stop.clone(),
    )
    .unwrap();
    let (tx, rx) = async_channel::bounded(4);
    let operation = {
        let path = path.clone();
        let id = chat.id.clone();
        tokio::spawn(async move { generation.run(&path, &id, tx).await.unwrap() })
    };
    let batch = timeout(Duration::from_secs(5), rx.recv())
        .await
        .unwrap()
        .unwrap();
    assert!(batch.text.len() > "中文测试".len());
    assert_eq!(batch.reasoning, "局部推理");
    stop.cancel();
    let saved = timeout(Duration::from_secs(5), operation)
        .await
        .unwrap()
        .unwrap();
    assert!(saved.cancelled && saved.issue.is_none());
    let message = saved.message.unwrap();
    assert_eq!(message.text(), "中文测试".repeat(24));
    assert_eq!(
        store.message(&chat.id, 2).unwrap().source,
        Some(ReplySource {
            provider: "Local".into(),
            model: "demo".into(),
        }),
    );
    assert!(matches!(&message.parts[0],Part::Tool { id, .. } if id == "time-1"));
    assert!(message.parts.contains(&Part::Reasoning("局部推理".into())));
    assert_eq!(
        store.page(&chat.id, 1, true, PAGE).unwrap()[0].text(),
        message.text()
    );
    timeout(Duration::from_secs(5), task)
        .await
        .unwrap()
        .unwrap();
}

#[cfg(feature = "desktop-test")]
#[tokio::test(flavor = "multi_thread", worker_threads = 2)]
async fn local_mcp_lists_pages_and_replays_call_output() {
    let server = TcpListener::bind("127.0.0.1:0").await.unwrap();
    let url = format!("http://{}/v1", server.local_addr().unwrap());
    let task = tokio::spawn(async move {
        let (mut stream, _) = server.accept().await.unwrap();
        let first = String::from_utf8(request(&mut stream).await).unwrap();
        assert!(first.contains("mcp__fixture_echo"));
        let sse = json!({"choices":[{"delta":{"tool_calls":[{"index":0,"id":"echo-1",
            "function":{"name":"mcp__fixture_echo","arguments":"{\"value\":\"回环\"}"}}]},"finish_reason":"tool_calls"}]});
        stream.write_all(format!("HTTP/1.1 200 OK\r\nConnection: close\r\nContent-Type: text/event-stream\r\n\r\ndata: {sse}\n\ndata: [DONE]\n\n").as_bytes()).await.unwrap();
        drop(stream);
        let (mut stream, _) = server.accept().await.unwrap();
        let replay = String::from_utf8(request(&mut stream).await).unwrap();
        assert!(replay.contains("echo-1") && replay.contains("回环"));
        stream.write_all(b"HTTP/1.1 200 OK\r\nConnection: close\r\nContent-Type: text/event-stream\r\n\r\ndata: {\"choices\":[{\"delta\":{\"content\":\"OK\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n").await.unwrap();
    });
    let (_temp, path, mut store, provider, model) = fixture(url);
    let chat = store
        .prepare(
            None,
            model,
            Assistant::default(),
            Turn::Send(vec![Part::Text("测试".into())]),
        )
        .unwrap()
        .chat;
    let config = Settings {
        mcp: Some(McpConfig {
            program: PathBuf::from(env!("CARGO_BIN_EXE_chatquay-mcp-fixture")),
            args: Vec::new(),
        }),
        ..Default::default()
    };
    let generation = Generation::with_credentials(
        &store,
        &chat,
        provider,
        config,
        String::new(),
        String::new(),
        CancellationToken::new(),
    )
    .unwrap();
    let (tx, rx) = async_channel::bounded(4);
    let outcome = timeout(Duration::from_secs(10), generation.run(&path, &chat.id, tx))
        .await
        .unwrap()
        .unwrap();
    assert!(outcome.issue.is_none(), "{:?}", outcome.issue);
    let reply = outcome.message.unwrap();
    assert_eq!(reply.text(), "OK");
    assert!(matches!(&reply.parts[0],Part::Tool { output, .. } if output.contains("回环")));
    assert_eq!(rx.recv().await.unwrap().text, "OK");
    task.await.unwrap();
}
