use std::collections::BTreeMap;

use anyhow::{Result, ensure};
use serde_json::{Value, json};
use url::Url;

use crate::{model::*, store::Store};

pub fn endpoint(base: &str, api: Api, models: bool) -> Result<Url> {
    let mut url = Url::parse(base.trim()).map_err(|_| anyhow::anyhow!("Invalid provider URL"))?;
    ensure!(
        matches!(url.scheme(), "http" | "https")
            && url.host().is_some()
            && url.username().is_empty()
            && url.password().is_none()
            && url.query().is_none()
            && url.fragment().is_none(),
        "Invalid provider URL"
    );
    let suffix = match api {
        Api::Chat => "/chat/completions",
        Api::Responses => "/responses",
        Api::Messages => "/messages",
    };
    let path = url.path().trim_end_matches('/');
    let path = path.strip_suffix(suffix).unwrap_or(path);
    let path = format!("{path}{}", if models { "/models" } else { suffix });
    url.set_path(&path);
    Ok(url)
}

pub fn authenticate(
    request: reqwest::RequestBuilder,
    api: Api,
    secret: &str,
) -> reqwest::RequestBuilder {
    let request = if api == Api::Messages {
        request.header("anthropic-version", "2023-06-01")
    } else {
        request
    };
    match (api, secret.is_empty()) {
        (_, true) => request,
        (Api::Messages, false) => request.header("x-api-key", secret),
        (_, false) => request.bearer_auth(secret),
    }
}

#[derive(Default)]
pub struct Sse {
    line: Vec<u8>,
    data: Vec<u8>,
    saw_line: bool,
    skip_lf: bool,
}

impl Sse {
    pub fn feed(
        &mut self,
        bytes: &[u8],
        mut receive: impl FnMut(&[u8]) -> Result<()>,
    ) -> Result<()> {
        for &byte in bytes {
            if byte == b'\n' && self.skip_lf {
                self.skip_lf = false;
                continue;
            }
            self.skip_lf = byte == b'\r';
            if matches!(byte, b'\n' | b'\r') {
                self.end_line(&mut receive)?;
            } else {
                self.line.push(byte);
            }
            ensure!(
                self.line.len() + self.data.len() <= 16 * 1024 * 1024,
                "Provider stream event is too large"
            );
        }
        Ok(())
    }

    pub fn finish(&mut self, mut receive: impl FnMut(&[u8]) -> Result<()>) -> Result<()> {
        if !self.line.is_empty() {
            self.end_line(&mut receive)?;
        }
        self.end_line(&mut receive)
    }

    fn end_line(&mut self, mut receive: impl FnMut(&[u8]) -> Result<()>) -> Result<()> {
        let line = if self.saw_line {
            &self.line
        } else {
            self.saw_line = true;
            self.line
                .strip_prefix(b"\xef\xbb\xbf")
                .unwrap_or(&self.line)
        };
        if line.is_empty() {
            if self.data.pop().is_some() {
                receive(&self.data)?;
                self.data.clear();
            }
        } else if let Some(data) = line
            .strip_prefix(b"data:")
            .or_else(|| (line == b"data").then_some(&[][..]))
        {
            self.data
                .extend_from_slice(data.strip_prefix(b" ").unwrap_or(data));
            self.data.push(b'\n');
        }
        self.line.clear();
        Ok(())
    }
}

pub fn history(store: &Store, chat: &Chat, api: Api) -> Result<Vec<Value>> {
    history_after(store, chat, api, 0)
}

pub(crate) fn history_after(
    store: &Store,
    chat: &Chat,
    api: Api,
    through: i64,
) -> Result<Vec<Value>> {
    let prompt = &chat.assistant.prompt;
    let mut remaining =
        i64::from(chat.assistant.context_limit.unwrap_or(32_000)) * 4 - prompt.len() as i64;
    let mut before = i64::MAX;
    let mut items = Vec::new();
    'history: loop {
        let page = store.page_on(chat, before, false, 16)?;
        if page.is_empty() {
            break;
        }
        for message in page.into_iter().rev() {
            if message.seq <= through {
                break 'history;
            }
            before = message.seq;
            let role = if message.role == Role::User {
                "user"
            } else {
                "assistant"
            };
            let text_type = match (api, message.role) {
                (Api::Responses, Role::User) => "input_text",
                (Api::Responses, Role::Assistant) => "output_text",
                _ => "text",
            };
            let mut cost = 16;
            let mut parts = Vec::new();
            for part in message.parts {
                let text = match part {
                    Part::Text(text) => text,
                    Part::Document { name, text } => format!("[{name}]\n{text}"),
                    Part::Image { mime, data, .. } if message.role == Role::User => {
                        cost += 4000;
                        parts.push(match api {
                            Api::Chat => json!({"type":"image_url","image_url":{"url":format!("data:{mime};base64,{data}")}}),
                            Api::Responses => json!({"type":"input_image","image_url":format!("data:{mime};base64,{data}")}),
                            Api::Messages => json!({"type":"image","source":{"type":"base64","media_type":mime,"data":data}}),
                        });
                        continue;
                    }
                    _ => continue,
                };
                cost += text.len() as i64;
                parts.push(json!({"type":text_type,"text":text}));
            }
            if parts.is_empty() {
                continue;
            }
            if !items.is_empty() && cost > remaining {
                break 'history;
            }
            remaining -= cost;
            items.push(json!({"role":role,"content":parts}));
        }
    }
    while items.last().is_some_and(|m| m["role"] == "assistant") {
        items.pop();
    }
    if api == Api::Chat && !prompt.is_empty() {
        items.push(json!({"role":"system","content":prompt}));
    }
    items.reverse();
    Ok(items)
}

pub struct Tool {
    pub name: String,
    pub description: String,
    pub schema: Value,
}

#[derive(Default)]
pub struct Call {
    pub id: String,
    pub name: String,
    pub arguments: String,
}

pub fn request(
    api: Api,
    model: &str,
    assistant: &Assistant,
    input: &[Value],
    tools: &[Tool],
    effort: &str,
) -> Value {
    let mut body = json!({"model":model,"stream":true});
    body[if api == Api::Responses {
        "input"
    } else {
        "messages"
    }] = json!(input);
    if let Some(value) = assistant.temperature {
        body["temperature"] = json!(value);
    }
    if let Some(value) = assistant.top_p {
        body["top_p"] = json!(value);
    }
    if let Some(value) = assistant
        .max_output
        .or((api == Api::Messages).then_some(4096))
    {
        body[if api == Api::Responses {
            "max_output_tokens"
        } else {
            "max_tokens"
        }] = json!(value);
    }
    if api != Api::Chat && !assistant.prompt.is_empty() {
        body[if api == Api::Responses {
            "instructions"
        } else {
            "system"
        }] = json!(assistant.prompt);
    }
    if api == Api::Chat {
        body["stream_options"] = json!({"include_usage":true});
    }
    if !effort.is_empty() {
        match api {
            Api::Chat => body["reasoning_effort"] = json!(effort),
            Api::Responses => body["reasoning"] = json!({"effort":effort}),
            Api::Messages => {
                body["thinking"] =
                    json!({"type":if effort == "none" { "disabled" } else { "adaptive" }});
                if effort != "none" {
                    body["output_config"] = json!({"effort":effort});
                }
            }
        }
    }
    if !tools.is_empty() {
        body["tools"] = json!(
            tools
                .iter()
                .map(|tool| {
                    let mut def = json!({"name":tool.name,"description":tool.description});
                    def[if api == Api::Messages {
                        "input_schema"
                    } else {
                        "parameters"
                    }] = tool.schema.clone();
                    match api {
                        Api::Chat => json!({"type":"function","function":def}),
                        Api::Responses => {
                            def["type"] = json!("function");
                            def
                        }
                        Api::Messages => def,
                    }
                })
                .collect::<Vec<_>>()
        );
    }
    body
}

pub fn string(value: &Value) -> &str {
    value.as_str().unwrap_or_default()
}

#[derive(Default)]
pub struct Round {
    pub text: String,
    pub reasoning: String,
    pub calls: BTreeMap<u64, Call>,
    pub usage: Usage,
    pub complete: bool,
    pub terminal: bool,
    output: BTreeMap<u64, Value>,
}

impl Round {
    pub fn consume(
        &mut self,
        api: Api,
        bytes: &[u8],
        mut notify: impl FnMut(&str, &str),
    ) -> Result<()> {
        if bytes == b"[DONE]" {
            self.complete |= api == Api::Chat;
            self.terminal |= api == Api::Chat;
            return Ok(());
        }
        if bytes.iter().all(u8::is_ascii_whitespace) {
            return Ok(());
        }
        let value: Value = serde_json::from_slice(bytes)
            .map_err(|_| anyhow::anyhow!("Invalid provider stream event"))?;
        ensure!(value.is_object(), "Invalid provider stream event");
        let kind = string(&value["type"]);
        ensure!(
            value.get("error").is_none()
                && !matches!(kind, "error" | "response.failed" | "response.incomplete"),
            "Provider reported a stream error"
        );
        let mut text = "";
        let mut reasoning = "";
        match api {
            Api::Chat => {
                self.usage(&value["usage"]);
                let choice = &value["choices"][0];
                let delta = &choice["delta"];
                text = string(&delta["content"]);
                reasoning = delta["reasoning_content"]
                    .as_str()
                    .unwrap_or_else(|| string(&delta["reasoning"]));
                // Some gateways return the full message in a single stream event.
                if delta.is_null() {
                    text = string(&choice["message"]["content"]);
                }
                for item in delta["tool_calls"].as_array().into_iter().flatten() {
                    let call = self
                        .calls
                        .entry(item["index"].as_u64().unwrap_or(0))
                        .or_default();
                    call.id.push_str(string(&item["id"]));
                    call.name.push_str(string(&item["function"]["name"]));
                    call.arguments
                        .push_str(string(&item["function"]["arguments"]));
                }
                self.complete |= choice["finish_reason"].is_string();
            }
            Api::Responses => {
                let index = value["output_index"].as_u64().unwrap_or(0);
                match kind {
                    "response.output_text.delta" => text = string(&value["delta"]),
                    "response.reasoning_summary_text.delta" | "response.reasoning_text.delta" => {
                        reasoning = string(&value["delta"])
                    }
                    "response.output_item.done" => {
                        let item = value["item"].clone();
                        if item["type"] == "function_call" {
                            self.calls.insert(
                                index,
                                Call {
                                    id: string(&item["call_id"]).into(),
                                    name: string(&item["name"]).into(),
                                    arguments: string(&item["arguments"]).into(),
                                },
                            );
                        }
                        self.output.insert(index, item);
                    }
                    "response.completed" => {
                        self.complete = true;
                        self.terminal = true;
                        self.usage(&value["response"]["usage"]);
                    }
                    _ => {}
                }
            }
            Api::Messages => {
                let index = value["index"].as_u64().unwrap_or(0);
                match kind {
                    "content_block_start" => {
                        let block = &value["content_block"];
                        if block["type"] == "tool_use" {
                            self.calls.insert(
                                index,
                                Call {
                                    id: string(&block["id"]).into(),
                                    name: string(&block["name"]).into(),
                                    arguments: String::new(),
                                },
                            );
                        }
                        text = string(&block["text"]);
                        reasoning = string(&block["thinking"]);
                        self.output.insert(index, block.clone());
                    }
                    "content_block_delta" => {
                        let delta = &value["delta"];
                        text = string(&delta["text"]);
                        reasoning = string(&delta["thinking"]);
                        if let Some(block) = self.output.get_mut(&index) {
                            for field in ["text", "thinking", "signature"] {
                                if let Some(fragment) = delta[field].as_str() {
                                    block[field] =
                                        json!(format!("{}{fragment}", string(&block[field])));
                                }
                            }
                        }
                        if let Some(fragment) = delta["partial_json"].as_str() {
                            self.calls
                                .entry(index)
                                .or_default()
                                .arguments
                                .push_str(fragment);
                        }
                    }
                    "content_block_stop" => {
                        if let Some(call) = self.calls.get_mut(&index) {
                            let block = self
                                .output
                                .get_mut(&index)
                                .ok_or_else(|| anyhow::anyhow!("Missing tool block"))?;
                            if call.arguments.is_empty() {
                                call.arguments = block["input"].to_string();
                            }
                            block["input"] = serde_json::from_str(&call.arguments)
                                .map_err(|_| anyhow::anyhow!("Invalid Anthropic tool arguments"))?;
                        }
                    }
                    "message_start" => self.usage(&value["message"]["usage"]),
                    "message_delta" => self.usage(&value["usage"]),
                    "message_stop" => {
                        self.complete = true;
                        self.terminal = true;
                    }
                    _ => {}
                }
            }
        }
        self.text.push_str(text);
        self.reasoning.push_str(reasoning);
        if !text.is_empty() || !reasoning.is_empty() {
            notify(text, reasoning);
        }
        Ok(())
    }

    fn usage(&mut self, value: &Value) {
        self.usage.input = value["input_tokens"]
            .as_u64()
            .or(value["prompt_tokens"].as_u64())
            .unwrap_or(self.usage.input);
        self.usage.output = value["output_tokens"]
            .as_u64()
            .or(value["completion_tokens"].as_u64())
            .unwrap_or(self.usage.output);
        self.usage.total = value["total_tokens"]
            .as_u64()
            .unwrap_or_else(|| self.usage.input.saturating_add(self.usage.output));
    }

    pub fn replay(&self, api: Api, input: &mut Vec<Value>, results: &[String]) {
        let calls = self.calls.values();
        match api {
            Api::Chat => {
                let tools: Vec<_> = calls
                    .clone()
                    .map(|c| {
                        json!({"type":"function","id":c.id,
                    "function":{"name":c.name,"arguments":c.arguments}})
                    })
                    .collect();
                let mut turn = json!({"role":"assistant","content":self.text,"tool_calls":tools});
                if !self.reasoning.is_empty() {
                    turn["reasoning_content"] = json!(self.reasoning);
                }
                input.push(turn);
                input.extend(
                    calls
                        .zip(results)
                        .map(|(c, o)| json!({"role":"tool","tool_call_id":c.id,"content":o})),
                );
            }
            Api::Responses => {
                input.extend(self.output.values().cloned());
                input.extend(calls.zip(results).map(
                    |(c, o)| json!({"type":"function_call_output","call_id":c.id,"output":o}),
                ));
            }
            Api::Messages => {
                input.push(
                    json!({"role":"assistant","content":self.output.values().collect::<Vec<_>>()}),
                );
                let replies: Vec<_> = calls
                    .zip(results)
                    .map(|(c, o)| json!({"type":"tool_result","tool_use_id":c.id,"content":o}))
                    .collect();
                input.push(json!({"role":"user","content":replies}));
            }
        }
    }
}
