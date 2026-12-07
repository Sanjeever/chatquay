use std::path::{Path, PathBuf};

use anyhow::{Context, Result, ensure};
use base64::{Engine, engine::general_purpose::STANDARD};
use serde::{Deserialize, Serialize};
use uuid::Uuid;

pub type Id = String;

pub fn id() -> Id {
    Uuid::new_v4().to_string()
}

pub fn data_path() -> Result<PathBuf> {
    let directory = match std::env::var_os("CHATQUAY_DATA_DIR") {
        Some(path) => PathBuf::from(path),
        None => directories::ProjectDirs::from("", "", "ChatQuay")
            .context("Could not locate the application data directory")?
            .data_local_dir()
            .to_owned(),
    };
    std::fs::create_dir_all(&directory)?;
    Ok(directory.join("workspace-v1.sqlite"))
}

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum Api {
    #[default]
    Chat,
    Responses,
    Messages,
}

#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct Model {
    pub provider: Id,
    pub name: String,
}

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct Provider {
    pub id: Id,
    pub name: String,
    pub api: Api,
    pub base_url: String,
    pub models: Vec<String>,
    pub effort: String,
}

#[derive(Clone, Debug, Default, Serialize, Deserialize)]
pub struct Assistant {
    pub id: Id,
    pub name: String,
    pub prompt: String,
    pub model: Option<Model>,
    pub temperature: Option<f64>,
    pub top_p: Option<f64>,
    pub max_output: Option<u32>,
    pub context_limit: Option<u32>,
}

#[derive(Clone, Copy, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub enum Role {
    User,
    Assistant,
}

#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct Usage {
    pub input: u64,
    pub output: u64,
    pub total: u64,
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub enum Part {
    Text(String),
    Document {
        name: String,
        text: String,
    },
    Image {
        name: String,
        mime: String,
        data: String,
    },
    Reasoning(String),
    Tool {
        id: String,
        name: String,
        arguments: String,
        output: String,
    },
}

impl Part {
    pub fn attachment(path: &Path) -> Result<Self> {
        use std::io::Read;

        const LIMIT: u64 = 16 * 1024 * 1024;
        let name = path
            .file_name()
            .context("Missing attachment name")?
            .to_string_lossy()
            .into_owned();
        let mut bytes = Vec::new();
        std::fs::File::open(path)
            .context("Could not open attachment")?
            .take(LIMIT + 1)
            .read_to_end(&mut bytes)?;
        ensure!(bytes.len() as u64 <= LIMIT, "Attachment exceeds 16 MiB");
        let mime = match image::guess_format(&bytes) {
            Ok(image::ImageFormat::Png) => Some("image/png"),
            Ok(image::ImageFormat::Jpeg) => Some("image/jpeg"),
            Ok(image::ImageFormat::Gif) => Some("image/gif"),
            Ok(image::ImageFormat::WebP) => Some("image/webp"),
            _ => None,
        };
        if let Some(mime) = mime {
            return Ok(Self::Image {
                name,
                mime: mime.into(),
                data: STANDARD.encode(bytes),
            });
        }
        ensure!(!bytes.contains(&0), "Unsupported attachment format");
        let text = String::from_utf8(bytes)
            .context("The attachment must be UTF-8 text or a supported image")?;
        Ok(Self::Document { name, text })
    }

    pub fn name(&self) -> Option<&str> {
        match self {
            Self::Document { name, .. } | Self::Image { name, .. } => Some(name),
            _ => None,
        }
    }
}

#[derive(Clone, Debug, PartialEq, Eq, Serialize, Deserialize)]
pub struct ReplySource {
    pub provider: String,
    pub model: String,
}

impl std::fmt::Display for ReplySource {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        write!(f, "{} · {}", self.provider, self.model)
    }
}

#[derive(Clone, Debug)]
pub struct Message {
    pub seq: i64,
    pub role: Role,
    pub parts: Vec<Part>,
    pub usage: Usage,
    pub source: Option<ReplySource>,
    pub parameters: Option<ReplyParameters>,
    pub versions: Option<ReplyVersions>,
}

#[derive(Clone, Debug)]
pub struct ReplyVersions {
    pub paths: Vec<i64>,
    pub selected: usize,
}

impl Message {
    pub fn text(&self) -> String {
        self.parts
            .iter()
            .filter_map(|part| match part {
                Part::Text(text) => Some(text.as_str()),
                _ => None,
            })
            .collect::<Vec<_>>()
            .join("\n\n")
    }
}

#[derive(Clone, Debug)]
pub struct Chat {
    pub id: Id,
    pub path: i64,
    pub project: Option<Id>,
    pub title: String,
    pub pinned: bool,
    pub model: Model,
    pub assistant: Assistant,
    pub options: ChatOptions,
}

#[derive(Clone, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub struct ChatOptions {
    pub search: Option<WebSearch>,
    pub mcp: Option<bool>,
    pub effort: Option<String>,
}

impl ChatOptions {
    pub fn search(&self, settings: &Settings) -> WebSearch {
        self.search.unwrap_or(settings.search)
    }

    pub fn mcp<'a>(&self, settings: &'a Settings) -> Option<&'a McpConfig> {
        settings.mcp.as_ref().filter(|_| self.mcp != Some(false))
    }
}

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct ReplyParameters {
    pub effort: String,
    pub temperature: Option<f64>,
    pub top_p: Option<f64>,
    pub max_output: Option<u32>,
    pub context_limit: u32,
    pub search: WebSearch,
    pub mcp: bool,
}

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum Theme {
    #[default]
    System,
    Light,
    Dark,
}

#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, Serialize, Deserialize)]
pub enum WebSearch {
    #[default]
    Off,
    Tavily,
    Brave,
}

impl WebSearch {
    pub fn credential(self) -> Option<&'static str> {
        match self {
            Self::Off => None,
            Self::Tavily => Some("search:tavily"),
            Self::Brave => Some("search:brave"),
        }
    }
}

#[derive(Clone, Debug, Default, Serialize, Deserialize)]
pub struct Settings {
    pub chinese: bool,
    pub theme: Theme,
    pub reduce_motion: bool,
    pub search: WebSearch,
    pub mcp: Option<McpConfig>,
    pub last_model: Option<Model>,
    pub last_assistant: Option<Id>,
}

#[derive(Clone, Debug, Serialize, Deserialize)]
pub struct McpConfig {
    pub program: PathBuf,
    pub args: Vec<String>,
}

#[cfg(any(target_os = "windows", target_os = "macos"))]
pub fn read_secret(target: &str) -> Result<String> {
    match keyring::Entry::new("ChatQuay Rust", target)?.get_password() {
        Ok(secret) => Ok(secret),
        Err(keyring::Error::NoEntry) => Ok(String::new()),
        Err(_) => anyhow::bail!("Could not read the system credential"),
    }
}

#[cfg(any(target_os = "windows", target_os = "macos"))]
pub fn set_secret(target: &str, secret: &str) -> Result<()> {
    let entry = keyring::Entry::new("ChatQuay Rust", target)?;
    let result = if secret.is_empty() {
        entry.delete_credential()
    } else {
        entry.set_password(secret)
    };
    match result {
        Ok(()) | Err(keyring::Error::NoEntry) if secret.is_empty() => Ok(()),
        Ok(()) => Ok(()),
        Err(_) => anyhow::bail!("Could not update the system credential"),
    }
}

#[cfg(not(any(target_os = "windows", target_os = "macos")))]
pub fn read_secret(_: &str) -> Result<String> {
    anyhow::bail!("System credentials are available on Windows and macOS")
}

#[cfg(not(any(target_os = "windows", target_os = "macos")))]
pub fn set_secret(_: &str, _: &str) -> Result<()> {
    anyhow::bail!("System credentials are available on Windows and macOS")
}
