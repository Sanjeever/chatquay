use std::io::{self, BufRead, Write};

use serde_json::{Value, json};

fn main() -> io::Result<()> {
    let mut output = io::stdout().lock();
    for line in io::stdin().lock().lines() {
        let message: Value = serde_json::from_str(&line?)?;
        let Some(id) = message.get("id") else {
            continue;
        };
        let result = match message["method"].as_str() {
            Some("initialize") => {
                json!({"protocolVersion":"2025-11-25","capabilities":{"tools":{}}})
            }
            Some("tools/list") if message["params"]["cursor"].is_null() => {
                json!({"tools":[],"nextCursor":"next"})
            }
            Some("tools/list") => json!({"tools":[{
                "name":"fixture.echo","description":"Echo the fixture value.",
                "inputSchema":{"type":"object","properties":{"value":{"type":"string"}}}
            }]}),
            Some("tools/call") if message["params"]["name"] == "fixture.echo" => json!({
                "content":[{"type":"text","text":message["params"]["arguments"]["value"]}]
            }),
            other => panic!("unexpected fixture method {other:?}"),
        };
        writeln!(
            output,
            "{}",
            json!({"jsonrpc":"2.0","id":id,"result":result})
        )?;
        output.flush()?;
    }
    Ok(())
}
