use std::{path::PathBuf, time::Duration};

use anyhow::{Context, Result, ensure};
use serde_json::json;
use tokio::{
    io::{AsyncBufReadExt, AsyncReadExt, AsyncWriteExt, BufReader},
    net::TcpListener,
    runtime::Handle,
};
use tokio_util::sync::CancellationToken;

use chatquay::{
    generation::{Generation, discover},
    model::{Api, Assistant, Model, Part, Provider, Settings, id},
    rich::{self, Kind},
    store::{Store, Turn},
};

const REPLY: &str = concat!(
    "## 渲染测试\n\n**粗体**和 `code`\n\n",
    "| A | B |\n|---|---|\n| 1 | 2 |\n\n",
    "行内公式 $E=mc^2$。\n\n",
    "$$\\frac{1}{\\sqrt{x}}$$\n\n",
    "```mermaid\nflowchart LR\nA[开始] --> B[处理中] --> C[完成]\n```\n",
);

pub fn run(runtime: &Handle) -> Result<()> {
    let profile = tempfile::tempdir()?;
    let path = profile.path().join("smoke.sqlite");
    let task = runtime.spawn(async move {
        tokio::time::timeout(Duration::from_secs(10), round_trip(path)).await?
    });
    let reply = runtime.block_on(task)??;
    let document = rich::prepare(&reply, false);
    ensure!(
        matches!(&document.atoms[..], [inline, display, diagram]
            if matches!(inline.kind, Kind::Inline)
                && matches!(display.kind, Kind::Display)
                && matches!(diagram.kind, Kind::Diagram)),
        "The reply did not render its formulas and diagram"
    );
    Ok(())
}

async fn round_trip(path: PathBuf) -> Result<String> {
    let listener = TcpListener::bind("127.0.0.1:0").await?;
    let mut provider = Provider {
        id: id(),
        name: "Local fixture".into(),
        api: Api::Chat,
        base_url: format!("http://{}/v1", listener.local_addr()?),
        models: vec!["fixture".into()],
        effort: String::new(),
    };
    let model = Model {
        provider: provider.id.clone(),
        name: "fixture".into(),
    };
    let client = async {
        ensure!(
            discover(&provider, "").await? == [model.name.as_str()],
            "Model discovery returned an unexpected list"
        );
        let mut store = Store::open(&path)?;
        ensure!(
            store.workspace()?.chats.is_empty(),
            "Unexpected staged workspace"
        );
        store.save_provider(&mut provider)?;
        let prepared = store.prepare(
            None,
            model,
            Assistant::default(),
            Turn::Send(vec![Part::Text("Render a sample".into())]),
        )?;
        let generation = Generation::with_credentials(
            &store,
            &prepared.chat,
            provider,
            Settings::default(),
            String::new(),
            String::new(),
            CancellationToken::new(),
        )?;
        let (sender, receiver) = async_channel::bounded(4);
        let outcome = generation.run(&path, &prepared.chat.id, sender).await?;
        let reply = store.message(&prepared.chat.id, 2)?.text();
        ensure!(
            outcome.issue.is_none() && receiver.recv().await?.text == reply && reply == REPLY,
            "The streamed reply was not delivered and saved"
        );
        Ok(reply)
    };
    let server = async {
        respond(
            &listener,
            "GET /v1/models",
            "application/json",
            r#"{"data":[{"id":"fixture"}]}"#,
        )
        .await?;
        let data = json!({"choices": [{"delta": {"content": REPLY}, "finish_reason": "stop"}]});
        let events = format!("data: {data}\r\n\r\ndata: [DONE]\r\n\r\n");
        respond(
            &listener,
            "POST /v1/chat/completions",
            "text/event-stream",
            &events,
        )
        .await
    };
    let (reply, ()) = tokio::try_join!(client, server)?;
    Ok(reply)
}

async fn respond(listener: &TcpListener, request: &str, mime: &str, body: &str) -> Result<()> {
    let (socket, _) = listener.accept().await?;
    let mut stream = BufReader::new(socket);
    let mut line = String::new();
    stream.read_line(&mut line).await?;
    ensure!(
        line.starts_with(&format!("{request} ")),
        "Unexpected fixture request"
    );
    let mut length = 0;
    loop {
        line.clear();
        ensure!(
            stream.read_line(&mut line).await? > 0,
            "Missing fixture headers"
        );
        if line == "\r\n" {
            break;
        }
        if let Some(value) = line.to_ascii_lowercase().strip_prefix("content-length:") {
            length = value
                .trim()
                .parse::<usize>()
                .context("Invalid fixture body length")?;
        }
    }
    stream.read_exact(&mut vec![0; length]).await?;
    let response = format!(
        "HTTP/1.1 200 OK\r\nContent-Type: {mime}\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{body}",
        body.len()
    );
    stream.get_mut().write_all(response.as_bytes()).await?;
    Ok(())
}
