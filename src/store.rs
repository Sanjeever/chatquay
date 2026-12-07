use std::{fmt, io::Write, path::Path, time::Duration};

use anyhow::{Context, Result, ensure};
use rusqlite::{Connection, OptionalExtension, Row, Transaction, params};
use serde::{Deserialize, Serialize, de::DeserializeOwned};

use crate::model::*;

mod backup;
mod drafts;
mod paths;
mod projects;
mod summaries;

pub use drafts::{StoredAttachment, StoredDraft};
pub use projects::{Project, ProjectEntry, ProjectFile};
pub use summaries::ContextSummary;

pub const PAGE: usize = 32;
const SCHEMA_VERSION: i64 = 8;

pub struct Store(Connection);

pub struct Workspace {
    pub chats: Vec<Chat>,
    pub projects: Vec<ProjectEntry>,
    pub providers: Vec<Provider>,
    pub assistants: Vec<Assistant>,
    pub settings: Settings,
}

#[derive(Debug)]
pub struct Hit {
    pub chat: Id,
    pub title: String,
    pub seq: Option<i64>,
    pub excerpt: String,
}

pub enum Turn {
    Send(Vec<Part>),
    Edit {
        seq: i64,
        parts: Vec<Part>,
        retained: Vec<usize>,
        replace_following: bool,
    },
    Regenerate {
        seq: i64,
        model: Option<Model>,
    },
    Continue,
}

#[derive(Debug)]
pub struct EditNeedsConfirmation;

impl fmt::Display for EditNeedsConfirmation {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        f.write_str("Editing this message replaces subsequent messages")
    }
}

impl std::error::Error for EditNeedsConfirmation {}

pub struct Prepared {
    pub chat: Chat,
    pub first_question: Option<(String, String)>,
    pub retry: Option<Retry>,
}

pub struct NewConversation {
    pub project: Option<Id>,
    pub model: Model,
    pub assistant: Assistant,
    pub options: ChatOptions,
}

#[derive(Serialize, Deserialize)]
pub(crate) struct ReplyRecord {
    #[serde(flatten)]
    pub source: ReplySource,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub parameters: Option<ReplyParameters>,
}

impl From<ReplySource> for ReplyRecord {
    fn from(source: ReplySource) -> Self {
        Self {
            source,
            parameters: None,
        }
    }
}

#[derive(Clone)]
pub struct Retry {
    pub seq: i64,
    pub(crate) previous_path: i64,
    pub(crate) model: Option<Model>,
}

impl Store {
    pub fn open(path: &Path) -> Result<Self> {
        let mut db = Connection::open(path)?;
        db.busy_timeout(Duration::from_secs(5))?;
        db.execute_batch("PRAGMA foreign_keys=ON; PRAGMA synchronous=NORMAL;")?;
        let version: i64 = db.pragma_query_value(None, "user_version", |row| row.get(0))?;
        ensure!(
            version <= SCHEMA_VERSION,
            "Workspace was created by a newer ChatQuay version"
        );
        if version < SCHEMA_VERSION {
            if version == 0 {
                db.execute_batch("PRAGMA journal_mode=WAL;")?;
            }
            let tx = db.transaction_with_behavior(rusqlite::TransactionBehavior::Immediate)?;
            let current: i64 = tx.pragma_query_value(None, "user_version", |row| row.get(0))?;
            if current == 0 {
                tx.execute_batch(
                    "CREATE TABLE chats (
                    id TEXT PRIMARY KEY, title TEXT NOT NULL, pinned INTEGER NOT NULL DEFAULT 0,
                    updated INTEGER NOT NULL, model TEXT NOT NULL, assistant TEXT NOT NULL
                );
                CREATE INDEX chat_order ON chats(pinned DESC,updated DESC,id DESC);
                CREATE TABLE messages (
                    chat TEXT NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
                    seq INTEGER NOT NULL, role INTEGER NOT NULL CHECK (role IN (0,1)),
                    parts TEXT NOT NULL, body TEXT NOT NULL, usage TEXT NOT NULL,
                    PRIMARY KEY(chat,seq)
                ) WITHOUT ROWID;
                CREATE TABLE profiles (kind INTEGER NOT NULL, id TEXT NOT NULL, data TEXT NOT NULL,
                    PRIMARY KEY(kind,id)) WITHOUT ROWID;
                CREATE TABLE settings (id INTEGER PRIMARY KEY CHECK (id=1), data TEXT NOT NULL);
                PRAGMA user_version=1;",
                )?;
            }
            if current < 2 {
                tx.execute_batch(
                    "ALTER TABLE messages ADD COLUMN view_parts TEXT;
                    UPDATE messages SET view_parts=(
                        SELECT json_group_array(json(CASE
                            WHEN json_type(value,'$.Image') IS NOT NULL THEN json_set(value,'$.Image.data','')
                            WHEN json_type(value,'$.Document') IS NOT NULL THEN json_set(value,'$.Document.text','')
                            ELSE value END))
                        FROM json_each(messages.parts)
                    ) WHERE EXISTS(
                        SELECT 1 FROM json_each(messages.parts)
                        WHERE json_type(value,'$.Image') IS NOT NULL OR json_type(value,'$.Document') IS NOT NULL
                    );
                    PRAGMA user_version=2;",
                )?;
            }
            if current < 3 {
                tx.execute_batch(
                    "ALTER TABLE messages ADD COLUMN reply_source TEXT;
                    PRAGMA user_version=3;",
                )?;
            }
            if current < 4 {
                tx.execute_batch(paths::MIGRATE)?;
            }
            if current < 5 {
                tx.execute_batch(drafts::MIGRATE)?;
            }
            if current < 6 {
                tx.execute_batch(projects::MIGRATE)?;
            }
            if current < 7 {
                tx.execute_batch(summaries::MIGRATE)?;
            }
            if current < 8 {
                tx.execute_batch(
                    "ALTER TABLE chats ADD COLUMN options TEXT NOT NULL DEFAULT '{}';
                    PRAGMA user_version=8;",
                )?;
            }
            tx.commit()?;
        }
        Ok(Self(db))
    }

    pub fn workspace(&self) -> Result<Workspace> {
        Ok(Workspace {
            chats: self.chats(0)?,
            projects: self.projects()?,
            providers: self.profiles(0)?,
            assistants: self.profiles(1)?,
            settings: self.settings()?,
        })
    }

    pub fn chats(&self, offset: usize) -> Result<Vec<Chat>> {
        let mut stmt = self.0.prepare_cached(
            "SELECT id,title,pinned,model,assistant,active_path,project,options FROM chats ORDER BY pinned DESC,updated DESC,id DESC LIMIT 64 OFFSET ?1"
        )?;
        Ok(stmt
            .query_map([offset], chat_row)?
            .collect::<rusqlite::Result<_>>()?)
    }

    pub fn chat(&self, id: &str) -> Result<Chat> {
        chat_by_id(&self.0, id)
    }

    fn profiles<T: DeserializeOwned>(&self, kind: i64) -> Result<Vec<T>> {
        let mut stmt = self.0.prepare_cached(
            "SELECT data FROM profiles WHERE kind=?1 ORDER BY json_extract(data,'$.name') COLLATE NOCASE,id"
        )?;
        Ok(stmt
            .query_map([kind], |row| decode(row, 0))?
            .collect::<rusqlite::Result<_>>()?)
    }

    pub fn provider(&self, id: &str) -> Result<Provider> {
        self.0
            .query_row(
                "SELECT data FROM profiles WHERE kind=0 AND id=?1",
                [id],
                |r| decode(r, 0),
            )
            .optional()?
            .context("The selected provider was deleted")
    }

    pub fn save_provider(&self, provider: &mut Provider) -> Result<()> {
        provider.name = provider.name.trim().to_owned();
        ensure!(!provider.name.is_empty(), "Enter a provider name");
        crate::protocol::endpoint(&provider.base_url, provider.api, false)?;
        let mut seen = std::collections::HashSet::new();
        provider.models = provider
            .models
            .iter()
            .map(|m| m.trim())
            .filter(|m| !m.is_empty() && seen.insert(*m))
            .map(str::to_owned)
            .collect();
        ensure!(!provider.models.is_empty(), "Enter at least one model");
        self.save_profile(0, &provider.id, provider)
    }

    pub fn save_assistant(&self, assistant: &Assistant) -> Result<()> {
        ensure!(!assistant.name.trim().is_empty(), "Enter an assistant name");
        ensure!(
            assistant
                .temperature
                .is_none_or(|n| (0.0..=2.0).contains(&n))
                && assistant.top_p.is_none_or(|n| (0.0..=1.0).contains(&n))
                && assistant.max_output != Some(0)
                && assistant.context_limit != Some(0),
            "Invalid sampling or token limit"
        );
        self.save_profile(1, &assistant.id, assistant)
    }

    fn save_profile(&self, kind: i64, id: &str, value: &impl Serialize) -> Result<()> {
        self.0.execute(
            "INSERT INTO profiles VALUES(?1,?2,?3)
            ON CONFLICT(kind,id) DO UPDATE SET data=excluded.data",
            params![kind, id, serde_json::to_string(value)?],
        )?;
        Ok(())
    }

    pub fn delete_profile(&self, provider: bool, id: &str) -> Result<()> {
        self.0.execute(
            "DELETE FROM profiles WHERE kind=?1 AND id=?2",
            params![i64::from(!provider), id],
        )?;
        Ok(())
    }

    pub fn settings(&self) -> Result<Settings> {
        read_settings(&self.0)
    }

    pub fn save_settings(&self, settings: &Settings) -> Result<()> {
        save_settings(&self.0, settings)
    }

    pub fn rename(&self, id: &str, title: &str) -> Result<()> {
        ensure!(!title.trim().is_empty(), "Enter a conversation title");
        self.0.execute(
            "UPDATE chats SET title=?2,updated=?3 WHERE id=?1",
            params![id, title.trim(), now()],
        )?;
        Ok(())
    }

    pub fn apply_title(
        &self,
        id: &str,
        previous: &str,
        question: &str,
        title: &str,
    ) -> Result<bool> {
        Ok(self.0.execute(
            "UPDATE chats SET title=?4 WHERE id=?1 AND title=?2
            AND (SELECT body FROM messages WHERE chat=?1 ORDER BY seq LIMIT 1)=?3",
            params![id, previous, question, title],
        )? == 1)
    }

    pub fn pin(&self, id: &str, pinned: bool) -> Result<()> {
        self.0.execute(
            "UPDATE chats SET pinned=?2 WHERE id=?1",
            params![id, pinned],
        )?;
        Ok(())
    }

    pub fn delete(&self, id: &str) -> Result<()> {
        self.0.execute("DELETE FROM chats WHERE id=?1", [id])?;
        Ok(())
    }

    pub fn truncate_after(&self, id: &str, seq: i64) -> Result<()> {
        let tx = Transaction::new_unchecked(&self.0, rusqlite::TransactionBehavior::Immediate)?;
        paths::truncate(&tx, id, paths::active(&tx, id)?, seq)?;
        tx.commit()?;
        Ok(())
    }

    pub fn switch_path(&self, chat: &str, path: i64) -> Result<()> {
        paths::set_active(&self.0, chat, path)
    }

    pub(crate) fn discard_retry(&self, chat: &Chat, retry: &Retry) -> Result<()> {
        let tx = Transaction::new_unchecked(&self.0, rusqlite::TransactionBehavior::Immediate)?;
        paths::discard_empty(&tx, &chat.id, chat.path, retry.previous_path, retry.seq)?;
        tx.commit()?;
        Ok(())
    }

    pub fn set_chat_model(&self, chat: &str, model: &Model) -> Result<()> {
        ensure!(!model.name.trim().is_empty(), "Choose a model");
        ensure!(
            self.0.execute(
                "UPDATE chats SET model=?2 WHERE id=?1
                 AND EXISTS(SELECT 1 FROM profiles WHERE kind=0 AND id=?3)",
                params![chat, serde_json::to_string(model)?, model.provider],
            )? == 1,
            "Choose an available provider"
        );
        Ok(())
    }

    pub fn set_chat_options(&self, chat: &str, options: &ChatOptions) -> Result<()> {
        ensure!(
            self.0.execute(
                "UPDATE chats SET options=?2 WHERE id=?1",
                params![chat, serde_json::to_string(options)?],
            )? == 1,
            "Conversation no longer exists"
        );
        Ok(())
    }

    pub fn fork(
        &mut self,
        source: &str,
        through: i64,
        model: Option<Model>,
        title: &str,
    ) -> Result<Chat> {
        let tx = self
            .0
            .transaction_with_behavior(rusqlite::TransactionBehavior::Immediate)?;
        let original = chat_by_id(&tx, source)?;
        let chat = Chat {
            id: id(),
            path: 1,
            project: original.project,
            title: title.into(),
            pinned: false,
            model: model.unwrap_or(original.model),
            assistant: original.assistant,
            options: original.options,
        };
        insert_chat(&tx, &chat)?;
        tx.execute(
            "INSERT INTO message_nodes(chat,seq,role,parts,body,usage,view_parts,reply_source)
            SELECT ?2,seq,role,parts,body,usage,view_parts,reply_source FROM messages
            WHERE chat=?1 AND seq<=?3",
            params![source, chat.id, through],
        )?;
        tx.execute(
            "INSERT INTO path_messages SELECT chat,1,seq,seq FROM message_nodes WHERE chat=?1",
            [&chat.id],
        )?;
        tx.execute(
            "INSERT INTO context_summaries SELECT ?3,1,through,text FROM context_summaries
             WHERE chat=?1 AND path=?2 AND through<=?4",
            params![source, original.path, chat.id, through],
        )?;
        tx.commit()?;
        Ok(chat)
    }

    pub fn prepare(
        &mut self,
        chat: Option<&str>,
        model: Model,
        assistant: Assistant,
        turn: Turn,
    ) -> Result<Prepared> {
        self.prepare_in(chat, None, model, assistant, turn)
    }

    pub fn prepare_in(
        &mut self,
        chat: Option<&str>,
        project: Option<Id>,
        model: Model,
        assistant: Assistant,
        turn: Turn,
    ) -> Result<Prepared> {
        self.prepare_with(
            chat,
            NewConversation {
                project,
                model,
                assistant,
                options: ChatOptions::default(),
            },
            turn,
        )
    }

    pub fn prepare_with(
        &mut self,
        chat: Option<&str>,
        profile: NewConversation,
        turn: Turn,
    ) -> Result<Prepared> {
        let tx = self
            .0
            .transaction_with_behavior(rusqlite::TransactionBehavior::Immediate)?;
        let mut settings = read_settings(&tx)?;
        let mut chat = if let Some(id) = chat {
            chat_by_id(&tx, id)?
        } else {
            ensure!(!profile.model.name.trim().is_empty(), "Choose a model");
            let chat = Chat {
                id: id(),
                path: 1,
                project: profile.project,
                title: String::new(),
                pinned: false,
                model: profile.model,
                assistant: profile.assistant,
                options: profile.options,
            };
            settings.last_model = Some(chat.model.clone());
            settings.last_assistant = Some(chat.assistant.id.clone()).filter(|id| !id.is_empty());
            save_settings(&tx, &settings)?;
            insert_chat(&tx, &chat)?;
            chat
        };
        let chosen = match &turn {
            Turn::Regenerate {
                model: Some(model), ..
            } => model,
            _ => &chat.model,
        };
        ensure!(!chosen.name.trim().is_empty(), "Choose a model");
        ensure!(
            tx.query_row(
                "SELECT EXISTS(SELECT 1 FROM profiles WHERE kind=0 AND id=?1)",
                [&chosen.provider],
                |r| r.get::<_, bool>(0)
            )?,
            "Choose an available provider"
        );
        let mut retry = None;
        let parts = match turn {
            Turn::Send(parts) => {
                ensure!(!parts.is_empty(), "Write a message or attach a file");
                parts
            }
            Turn::Edit {
                seq,
                mut parts,
                retained,
                replace_following,
            } => {
                let previous = message_at(&tx, &chat.id, seq)?;
                ensure!(previous.role == Role::User, "Choose a user message");
                if !replace_following
                    && tx.query_row(
                        "SELECT EXISTS(SELECT 1 FROM messages WHERE chat=?1 AND seq>?2)",
                        params![chat.id, seq],
                        |row| row.get::<_, bool>(0),
                    )?
                {
                    return Err(EditNeedsConfirmation.into());
                }
                let mut previous: Vec<_> = previous.parts.into_iter().map(Some).collect();
                for index in retained {
                    let part = previous
                        .get_mut(index)
                        .and_then(Option::take)
                        .filter(|part| part.name().is_some())
                        .context("Attachment no longer exists")?;
                    parts.push(part);
                }
                ensure!(!parts.is_empty(), "Write a message or attach a file");
                paths::truncate(&tx, &chat.id, chat.path, seq - 1)?;
                parts
            }
            Turn::Regenerate { seq, model } => {
                ensure!(
                    message_at(&tx, &chat.id, seq)?.role == Role::Assistant,
                    "Choose an assistant reply"
                );
                retry = Some(Retry {
                    seq,
                    previous_path: chat.path,
                    model,
                });
                chat.path = paths::branch(&tx, &chat.id, chat.path, seq)?;
                Vec::new()
            }
            Turn::Continue => {
                let role: Option<u8> = tx
                    .query_row(
                        "SELECT role FROM messages WHERE chat=?1 ORDER BY seq DESC LIMIT 1",
                        [&chat.id],
                        |row| row.get(0),
                    )
                    .optional()?;
                ensure!(
                    role == Some(0),
                    "The conversation must end with a user message"
                );
                Vec::new()
            }
        };
        let first_question = if parts.is_empty() {
            None
        } else {
            let message = append(
                &tx,
                &chat.id,
                chat.path,
                Role::User,
                parts,
                Usage::default(),
                None,
            )?;
            if chat.title.is_empty() {
                let body = search_body(&message.parts);
                let question = body.split_whitespace().collect::<Vec<_>>().join(" ");
                chat.title = if question.is_empty() {
                    if settings.chinese {
                        "图片对话".into()
                    } else {
                        "Image conversation".into()
                    }
                } else {
                    question.chars().take(60).collect()
                };
                tx.execute(
                    "UPDATE chats SET title=?2 WHERE id=?1",
                    params![chat.id, chat.title],
                )?;
                Some((chat.title.clone(), body))
            } else {
                None
            }
        };
        tx.execute(
            "UPDATE chats SET updated=?2 WHERE id=?1",
            params![chat.id, now()],
        )?;
        tx.commit()?;
        Ok(Prepared {
            chat,
            first_question,
            retry,
        })
    }

    pub fn append_answer(
        &self,
        id: &str,
        parts: Vec<Part>,
        usage: Usage,
        source: ReplySource,
    ) -> Result<Message> {
        let tx = Transaction::new_unchecked(&self.0, rusqlite::TransactionBehavior::Immediate)?;
        let path = paths::active(&tx, id)?;
        let message = append(
            &tx,
            id,
            path,
            Role::Assistant,
            parts,
            usage,
            Some(source.into()),
        )?;
        tx.commit()?;
        Ok(message)
    }

    pub fn append_answer_on(
        &self,
        chat: &str,
        path: i64,
        parts: Vec<Part>,
        usage: Usage,
        source: ReplySource,
    ) -> Result<Message> {
        self.append_reply(chat, path, parts, usage, source.into())
    }

    pub(crate) fn append_reply(
        &self,
        chat: &str,
        path: i64,
        parts: Vec<Part>,
        usage: Usage,
        record: ReplyRecord,
    ) -> Result<Message> {
        let tx = Transaction::new_unchecked(&self.0, rusqlite::TransactionBehavior::Immediate)?;
        let mut message = append(&tx, chat, path, Role::Assistant, parts, usage, Some(record))?;
        message.versions = paths::reply_versions(&tx, chat, path, message.seq)?;
        tx.commit()?;
        Ok(message)
    }

    pub fn page(
        &self,
        chat: &str,
        boundary: i64,
        newer: bool,
        limit: usize,
    ) -> Result<Vec<Message>> {
        self.read_page(
            chat,
            paths::active(&self.0, chat)?,
            boundary,
            newer,
            limit,
            false,
        )
    }

    pub(crate) fn page_on(
        &self,
        chat: &Chat,
        boundary: i64,
        newer: bool,
        limit: usize,
    ) -> Result<Vec<Message>> {
        self.read_page(&chat.id, chat.path, boundary, newer, limit, false)
    }

    pub fn timeline(
        &self,
        chat: &str,
        boundary: i64,
        newer: bool,
        limit: usize,
    ) -> Result<Vec<Message>> {
        self.read_page(
            chat,
            paths::active(&self.0, chat)?,
            boundary,
            newer,
            limit,
            true,
        )
    }

    pub fn message(&self, chat: &str, seq: i64) -> Result<Message> {
        message_at(&self.0, chat, seq)
    }

    fn read_page(
        &self,
        chat: &str,
        path: i64,
        boundary: i64,
        newer: bool,
        limit: usize,
        timeline: bool,
    ) -> Result<Vec<Message>> {
        let sql = match (newer, timeline) {
            (true, false) => {
                "SELECT seq,role,parts,usage,reply_source FROM messages_on_paths WHERE chat=?1 AND path=?4 AND seq>?2 ORDER BY seq LIMIT ?3"
            }
            (false, false) => {
                "SELECT seq,role,parts,usage,reply_source FROM messages_on_paths WHERE chat=?1 AND path=?4 AND seq<?2 ORDER BY seq DESC LIMIT ?3"
            }
            (true, true) => {
                "SELECT seq,role,coalesce(view_parts,parts),usage,reply_source FROM messages_on_paths WHERE chat=?1 AND path=?4 AND seq>?2 ORDER BY seq LIMIT ?3"
            }
            (false, true) => {
                "SELECT seq,role,coalesce(view_parts,parts),usage,reply_source FROM messages_on_paths WHERE chat=?1 AND path=?4 AND seq<?2 ORDER BY seq DESC LIMIT ?3"
            }
        };
        let mut stmt = self.0.prepare_cached(sql)?;
        let mut messages: Vec<_> = stmt
            .query_map(params![chat, boundary, limit, path], message_row)?
            .collect::<rusqlite::Result<_>>()?;
        if !newer {
            messages.reverse();
        }
        if timeline
            && self.0.query_row(
                "SELECT EXISTS(SELECT 1 FROM paths WHERE chat=?1 AND path<>?2)",
                params![chat, path],
                |r| r.get::<_, bool>(0),
            )?
        {
            for message in messages
                .iter_mut()
                .filter(|message| message.role == Role::Assistant)
            {
                message.versions = paths::reply_versions(&self.0, chat, path, message.seq)?;
            }
        }
        Ok(messages)
    }

    pub fn search(&self, term: &str, offset: usize) -> Result<Vec<Hit>> {
        let term = term.trim();
        if term.is_empty() {
            return Ok(Vec::new());
        }
        let mut stmt = self.0.prepare_cached(
            "SELECT id,title,seq,excerpt FROM (
                SELECT id,title,NULL AS seq,'' AS excerpt,pinned,updated FROM chats WHERE instr(lower(title),lower(?1))>0
                UNION ALL
                SELECT c.id,c.title,m.seq,substr(m.body,max(1,instr(lower(m.body),lower(?1))-32),120),c.pinned,c.updated
                FROM messages m JOIN chats c ON c.id=m.chat WHERE instr(lower(m.body),lower(?1))>0
            ) ORDER BY pinned DESC,updated DESC,id DESC,seq DESC LIMIT 64 OFFSET ?2"
        )?;
        Ok(stmt
            .query_map(params![term, offset], |r| {
                Ok(Hit {
                    chat: r.get(0)?,
                    title: r.get(1)?,
                    seq: r.get(2)?,
                    excerpt: r.get(3)?,
                })
            })?
            .collect::<rusqlite::Result<_>>()?)
    }

    pub fn export(&self, chat: &str, mut out: impl Write) -> Result<()> {
        let snapshot = self.0.unchecked_transaction()?;
        let title = self.chat(chat)?.title;
        writeln!(out, "# {title}\n")?;
        let mut after = 0;
        let mut image_id = 0;
        let mut images = tempfile_spool::Spool::new();
        loop {
            let rows = self.page(chat, after, true, PAGE)?;
            if rows.is_empty() {
                break;
            }
            for row in rows {
                after = row.seq;
                let role = if row.role == Role::User {
                    "User"
                } else {
                    "Assistant"
                };
                write!(out, "## {role}")?;
                if let Some(source) = &row.source {
                    write!(out, " · {}", source.to_string().replace(['\r', '\n'], " "))?;
                }
                writeln!(out, "\n")?;
                for part in row.parts {
                    match part {
                        Part::Text(text) => writeln!(out, "{text}\n")?,
                        Part::Document { name, text } => {
                            let fence = "`".repeat(
                                text.split(|c| c != '`')
                                    .map(str::len)
                                    .max()
                                    .unwrap_or(0)
                                    .saturating_add(1)
                                    .max(3),
                            );
                            writeln!(out, "**{name}**\n\n{fence}text\n{text}\n{fence}\n")?;
                        }
                        Part::Image { name, mime, data } => {
                            image_id += 1;
                            let name = name.replace(['[', ']', '\r', '\n'], " ");
                            writeln!(out, "![{name}][chatquay-image-{image_id}]\n")?;
                            writeln!(
                                images,
                                "[chatquay-image-{image_id}]: data:{mime};base64,{data}"
                            )?;
                        }
                        _ => {}
                    }
                }
            }
        }
        images.copy_to(out)?;
        snapshot.commit()?;
        Ok(())
    }
}

fn decode<T: DeserializeOwned>(row: &Row<'_>, index: usize) -> rusqlite::Result<T> {
    serde_json::from_str(row.get_ref(index)?.as_str()?).map_err(|err| {
        rusqlite::Error::FromSqlConversionFailure(index, rusqlite::types::Type::Text, Box::new(err))
    })
}

fn now() -> i64 {
    chrono::Utc::now().timestamp_millis()
}

fn read_settings(db: &Connection) -> Result<Settings> {
    Ok(db
        .query_row("SELECT data FROM settings WHERE id=1", [], |r| decode(r, 0))
        .optional()?
        .unwrap_or_default())
}

fn save_settings(db: &Connection, settings: &Settings) -> Result<()> {
    db.execute(
        "INSERT INTO settings VALUES(1,?1) ON CONFLICT(id) DO UPDATE SET data=excluded.data",
        [serde_json::to_string(settings)?],
    )?;
    Ok(())
}

fn chat_row(row: &Row<'_>) -> rusqlite::Result<Chat> {
    Ok(Chat {
        id: row.get(0)?,
        path: row.get(5)?,
        project: row.get(6)?,
        options: decode(row, 7)?,
        title: row.get(1)?,
        pinned: row.get(2)?,
        model: decode(row, 3)?,
        assistant: decode(row, 4)?,
    })
}

fn chat_by_id(db: &Connection, id: &str) -> Result<Chat> {
    db.query_row(
        "SELECT id,title,pinned,model,assistant,active_path,project,options FROM chats WHERE id=?1",
        [id],
        chat_row,
    )
    .optional()?
    .context("Conversation no longer exists")
}

fn insert_chat(db: &Connection, chat: &Chat) -> Result<()> {
    db.execute(
        "INSERT INTO chats(id,title,updated,model,assistant,project,options) VALUES(?1,?2,?3,?4,?5,?6,?7)",
        params![
            chat.id,
            chat.title,
            now(),
            serde_json::to_string(&chat.model)?,
            serde_json::to_string(&chat.assistant)?,
            chat.project,
            serde_json::to_string(&chat.options)?,
        ],
    )?;
    db.execute("INSERT INTO paths VALUES(?1,1)", [&chat.id])?;
    Ok(())
}

fn message_at(db: &Connection, chat: &str, seq: i64) -> Result<Message> {
    db.query_row(
        "SELECT seq,role,parts,usage,reply_source FROM messages WHERE chat=?1 AND seq=?2",
        params![chat, seq],
        message_row,
    )
    .optional()?
    .context("Message no longer exists")
}

fn message_row(row: &Row<'_>) -> rusqlite::Result<Message> {
    let reply = if row.get_ref(4)? == rusqlite::types::ValueRef::Null {
        None
    } else {
        Some(decode::<ReplyRecord>(row, 4)?)
    };
    let (source, parameters) = reply_fields(reply);
    Ok(Message {
        seq: row.get(0)?,
        role: if row.get::<_, u8>(1)? == 0 {
            Role::User
        } else {
            Role::Assistant
        },
        parts: decode(row, 2)?,
        usage: decode(row, 3)?,
        source,
        parameters,
        versions: None,
    })
}

fn reply_fields(reply: Option<ReplyRecord>) -> (Option<ReplySource>, Option<ReplyParameters>) {
    reply.map_or((None, None), |reply| (Some(reply.source), reply.parameters))
}

fn search_body(parts: &[Part]) -> String {
    parts
        .iter()
        .filter_map(|part| match part {
            Part::Text(text) => Some(text.as_str()),
            Part::Document { text, .. } => Some(text.as_str()),
            Part::Image { name, .. } => Some(name.as_str()),
            _ => None,
        })
        .collect::<Vec<_>>()
        .join("\n")
}

fn append(
    db: &Connection,
    chat: &str,
    path: i64,
    role: Role,
    parts: Vec<Part>,
    usage: Usage,
    reply: Option<ReplyRecord>,
) -> Result<Message> {
    let content = serde_json::to_string(&parts)?;
    let view_parts = if parts.iter().any(|part| part.name().is_some()) {
        use std::borrow::Cow;
        let view: Vec<_> = parts
            .iter()
            .map(|part| match part {
                Part::Image { name, mime, .. } => Cow::Owned(Part::Image {
                    name: name.clone(),
                    mime: mime.clone(),
                    data: String::new(),
                }),
                Part::Document { name, .. } => Cow::Owned(Part::Document {
                    name: name.clone(),
                    text: String::new(),
                }),
                _ => Cow::Borrowed(part),
            })
            .collect();
        Some(serde_json::to_string(&view)?)
    } else {
        None
    };
    let node = db.query_row(
        "INSERT INTO message_nodes(chat,seq,role,parts,body,usage,view_parts,reply_source)
        SELECT ?1,coalesce(max(seq),0)+1,?2,?3,?4,?5,?6,?7 FROM message_nodes WHERE chat=?1 RETURNING seq",
        params![
            chat,
            u8::from(role == Role::Assistant),
            content,
            search_body(&parts),
            serde_json::to_string(&usage)?,
            view_parts,
            reply.as_ref().map(serde_json::to_string).transpose()?
        ],
        |row| row.get(0),
    )?;
    let seq = paths::append(db, chat, path, node)?;
    let (source, parameters) = reply_fields(reply);
    Ok(Message {
        seq,
        role,
        parts,
        usage,
        source,
        parameters,
        versions: None,
    })
}

mod tempfile_spool {
    use std::io::{self, Seek, Write};

    pub struct Spool(tempfile::SpooledTempFile);

    impl Spool {
        pub fn new() -> Self {
            Self(tempfile::spooled_tempfile(256 * 1024))
        }
        pub fn copy_to(mut self, mut out: impl Write) -> io::Result<()> {
            self.0.rewind()?;
            io::copy(&mut self.0, &mut out)?;
            Ok(())
        }
    }

    impl Write for Spool {
        fn write(&mut self, bytes: &[u8]) -> io::Result<usize> {
            self.0.write(bytes)
        }
        fn flush(&mut self) -> io::Result<()> {
            self.0.flush()
        }
    }
}
