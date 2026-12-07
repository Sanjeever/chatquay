use std::{
    collections::{HashMap, HashSet},
    process::Stdio,
    time::Duration,
};

use anyhow::{Context, Result, ensure};
use serde_json::{Value, json};
use tokio::{
    io::{AsyncBufReadExt, AsyncReadExt, AsyncWriteExt, BufReader},
    process::{Child, ChildStdin, ChildStdout, Command},
};

use crate::{
    generation::response_json,
    model::{McpConfig, WebSearch},
    protocol::{Call, Tool, string},
};

pub struct Toolbox {
    pub definitions: Vec<Tool>,
    mcp: Option<Mcp>,
    search: WebSearch,
    search_key: String,
}

impl Toolbox {
    pub async fn new(
        mcp: Option<&McpConfig>,
        search: WebSearch,
        search_key: String,
    ) -> Result<Self> {
        let mut definitions = vec![Tool {
            name: "get_current_time".into(),
            description: "Get the local and UTC date and time.".into(),
            schema: json!({"type":"object","properties":{}}),
        }];
        if search != WebSearch::Off {
            definitions.push(Tool { name:"web_search".into(), description:"Search the web for a query.".into(),
                schema:json!({"type":"object","properties":{"query":{"type":"string"}},"required":["query"]}) });
        }
        let mcp = if let Some(config) = mcp {
            let mut mcp = Mcp::start(config).await?;
            definitions.extend(mcp.tools().await?);
            Some(mcp)
        } else {
            None
        };
        Ok(Self {
            definitions,
            mcp,
            search,
            search_key,
        })
    }

    pub async fn call(&mut self, client: &reqwest::Client, call: &Call) -> String {
        let arguments = if call.arguments.is_empty() {
            Ok(json!({}))
        } else {
            serde_json::from_str::<Value>(&call.arguments)
        };
        let Ok(arguments) = arguments else {
            return json!({"error":"Invalid tool arguments"}).to_string();
        };
        if !arguments.is_object() {
            return json!({"error":"Invalid tool arguments"}).to_string();
        }
        let result = match call.name.as_str() {
            "get_current_time" => Ok(
                json!({"local":chrono::Local::now().to_rfc3339(),"utc":chrono::Utc::now().to_rfc3339()}),
            ),
            "web_search" if self.search != WebSearch::Off => {
                self.search(client, string(&arguments["query"])).await
            }
            _ => match &mut self.mcp {
                Some(mcp) if mcp.names.contains_key(&call.name) => {
                    let name = mcp.names[&call.name].clone();
                    mcp.request("tools/call", json!({"name":name,"arguments":arguments}))
                        .await
                        .map_err(|_| anyhow::anyhow!("MCP tool request failed"))
                }
                _ => Err(anyhow::anyhow!("Unknown tool")),
            },
        };
        match result {
            Ok(result) => {
                let output = result.to_string();
                if output.len() > 128 * 1024 {
                    let end = output.floor_char_boundary(32 * 1024);
                    json!({"truncated":true,"preview": &output[..end]}).to_string()
                } else {
                    output
                }
            }
            Err(error) => json!({"error":error.to_string()}).to_string(),
        }
    }

    async fn search(&self, client: &reqwest::Client, query: &str) -> Result<Value> {
        ensure!(!query.trim().is_empty(), "Missing search query");
        ensure!(!self.search_key.is_empty(), "Missing web search key");
        let request = match self.search {
            WebSearch::Brave => client
                .get("https://api.search.brave.com/res/v1/web/search")
                .header("X-Subscription-Token", &self.search_key)
                .query(&[("q", query), ("count", "5")]),
            WebSearch::Tavily => client
                .post("https://api.tavily.com/search")
                .bearer_auth(&self.search_key)
                .json(&json!({"query":query,"max_results":5})),
            WebSearch::Off => return Ok(json!({})),
        };
        let data = response_json(request).await?;
        let (results, snippet) = if self.search == WebSearch::Brave {
            (&data["web"]["results"], "description")
        } else {
            (&data["results"], "content")
        };
        let results: Vec<_> = results.as_array().into_iter().flatten().take(5).map(|r|
            json!({"title":r["title"],"url":r["url"],"snippet":string(&r[snippet]).chars().take(2000).collect::<String>()})).collect();
        Ok(json!({"query":query,"results":results}))
    }
}

struct Mcp {
    _child: Child,
    stdin: ChildStdin,
    stdout: BufReader<ChildStdout>,
    serial: u64,
    names: HashMap<String, String>,
    has_tools: bool,
}

impl Mcp {
    async fn start(config: &McpConfig) -> Result<Self> {
        let mut command = Command::new(&config.program);
        command
            .args(&config.args)
            .stdin(Stdio::piped())
            .stdout(Stdio::piped())
            .stderr(Stdio::null())
            .kill_on_drop(true);
        #[cfg(windows)]
        command.creation_flags(0x08000000); // CREATE_NO_WINDOW
        let mut child = command
            .spawn()
            .map_err(|_| anyhow::anyhow!("Could not start the configured MCP server"))?;
        let stdin = child.stdin.take().context("MCP stdin unavailable")?;
        let stdout = BufReader::new(child.stdout.take().context("MCP stdout unavailable")?);
        let mut mcp = Self {
            _child: child,
            stdin,
            stdout,
            serial: 0,
            names: HashMap::new(),
            has_tools: false,
        };
        let reply = mcp
            .request(
                "initialize",
                json!({"protocolVersion":"2025-11-25","capabilities":{},
            "clientInfo":{"name":"ChatQuay","version":env!("CARGO_PKG_VERSION")}}),
            )
            .await?;
        ensure!(
            matches!(
                string(&reply["protocolVersion"]),
                "2024-11-05" | "2025-03-26" | "2025-06-18" | "2025-11-25"
            ),
            "Unsupported MCP version"
        );
        mcp.has_tools = reply["capabilities"].get("tools").is_some();
        tokio::time::timeout(
            Duration::from_secs(5),
            mcp.send(json!({"jsonrpc":"2.0","method":"notifications/initialized"})),
        )
        .await??;
        Ok(mcp)
    }

    async fn tools(&mut self) -> Result<Vec<Tool>> {
        if !self.has_tools {
            return Ok(Vec::new());
        }
        let mut tools = Vec::new();
        let mut seen = HashSet::new();
        let mut cursor = String::new();
        for _ in 0..16 {
            let params = if cursor.is_empty() {
                json!({})
            } else {
                json!({"cursor":cursor})
            };
            let result = self.request("tools/list", params).await?;
            for entry in result["tools"]
                .as_array()
                .context("Invalid MCP tool list")?
            {
                let original = string(&entry["name"]);
                let suffix: String = original
                    .chars()
                    .map(|c| {
                        if c.is_ascii_alphanumeric() || c == '-' || c == '_' {
                            c
                        } else {
                            '_'
                        }
                    })
                    .collect();
                let name = format!("mcp__{suffix}");
                ensure!(
                    !original.is_empty() && name.len() <= 64 && tools.len() < 128,
                    "Invalid or excessive MCP tools"
                );
                ensure!(
                    self.names.insert(name.clone(), original.into()).is_none(),
                    "Duplicate MCP tool name"
                );
                tools.push(Tool {
                    name,
                    description: string(&entry["description"]).into(),
                    schema: entry["inputSchema"].clone(),
                });
            }
            cursor = string(&result["nextCursor"]).to_owned();
            if cursor.is_empty() {
                return Ok(tools);
            }
            ensure!(
                seen.insert(cursor.clone()),
                "MCP server repeated a pagination cursor"
            );
        }
        anyhow::bail!("MCP tool list exceeded the page limit")
    }

    async fn send(&mut self, value: Value) -> Result<()> {
        let mut bytes = serde_json::to_vec(&value)?;
        bytes.push(b'\n');
        self.stdin
            .write_all(&bytes)
            .await
            .context("Could not write to MCP server")
    }

    async fn request(&mut self, method: &str, params: Value) -> Result<Value> {
        self.serial += 1;
        let serial = self.serial;
        tokio::time::timeout(Duration::from_secs(30), async {
            self.send(json!({"jsonrpc":"2.0","id":serial,"method":method,"params":params})).await?;
            let mut line = Vec::new();
            loop {
                line.clear();
                let n = (&mut self.stdout).take(1024 * 1024 + 1).read_until(b'\n',&mut line).await?;
                ensure!(n > 0 && n <= 1024 * 1024 && line.ends_with(b"\n"), "Invalid MCP response framing");
                let value: Value = serde_json::from_slice(&line).map_err(|_| anyhow::anyhow!("Invalid MCP response"))?;
                if value["id"].as_u64() == Some(serial) && value.get("method").is_none() {
                    return value.get("result").cloned().context("MCP server rejected the request");
                }
                if let Some(id) = value.get("id").filter(|_| value.get("method").is_some()) {
                    self.send(json!({"jsonrpc":"2.0","id":id,"error":{"code":-32601,"message":"Method not found"}})).await?;
                }
            }
        }).await.context("MCP request timed out")?
    }
}
