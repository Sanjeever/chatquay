use anyhow::{Result, ensure};
use rusqlite::{Connection, params};

pub(super) const MIGRATE: &str = "
ALTER TABLE chats ADD COLUMN active_path INTEGER NOT NULL DEFAULT 1;
ALTER TABLE messages RENAME TO message_nodes;
CREATE TABLE paths (
    chat TEXT NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
    path INTEGER NOT NULL,
    PRIMARY KEY(chat,path)
) WITHOUT ROWID;
CREATE TABLE path_messages (
    chat TEXT NOT NULL,
    path INTEGER NOT NULL,
    seq INTEGER NOT NULL,
    node INTEGER NOT NULL,
    PRIMARY KEY(chat,path,seq),
    FOREIGN KEY(chat,path) REFERENCES paths(chat,path) ON DELETE CASCADE,
    FOREIGN KEY(chat,node) REFERENCES message_nodes(chat,seq) ON DELETE CASCADE
) WITHOUT ROWID;
CREATE INDEX path_message_node ON path_messages(chat,node,seq,path);
INSERT INTO paths SELECT id,1 FROM chats;
INSERT INTO path_messages SELECT chat,1,seq,seq FROM message_nodes;
CREATE VIEW messages_on_paths AS
    SELECT entry.chat,entry.path,entry.seq,entry.node,msg.role,msg.parts,msg.body,
        msg.usage,msg.view_parts,msg.reply_source
    FROM path_messages entry
    JOIN message_nodes msg ON msg.chat=entry.chat AND msg.seq=entry.node;
CREATE VIEW messages AS
    SELECT m.* FROM messages_on_paths m JOIN chats c ON c.id=m.chat AND c.active_path=m.path;
PRAGMA user_version=4;";

pub(super) fn active(db: &Connection, chat: &str) -> Result<i64> {
    Ok(db.query_row(
        "SELECT coalesce((SELECT active_path FROM chats WHERE id=?1),0)",
        [chat],
        |r| r.get(0),
    )?)
}

fn versions(db: &Connection, chat: &str, path: i64, seq: i64) -> Result<Vec<i64>> {
    let mut stmt = db.prepare_cached(
        "SELECT coalesce(max(CASE WHEN reply.path=?2 THEN reply.path END),min(reply.path))
        FROM path_messages parent
        JOIN path_messages common ON common.chat=parent.chat AND common.seq=parent.seq
            AND common.node=parent.node
        JOIN path_messages reply ON reply.chat=common.chat AND reply.path=common.path
            AND reply.seq=?3
        JOIN message_nodes msg ON msg.chat=reply.chat AND msg.seq=reply.node AND msg.role=1
        WHERE parent.chat=?1 AND parent.path=?2 AND parent.seq=?3-1
        GROUP BY reply.node ORDER BY reply.node",
    )?;
    Ok(stmt
        .query_map(params![chat, path, seq], |r| r.get(0))?
        .collect::<rusqlite::Result<_>>()?)
}

pub(super) fn previous_replies(
    db: &Connection,
    chat: &str,
    path: i64,
    question: i64,
) -> Result<Option<crate::model::ReplyVersions>> {
    let mut paths = versions(db, chat, path, question + 1)?;
    if paths.is_empty() {
        return Ok(None);
    }
    let selected = paths.len();
    paths.push(path);
    Ok(Some(crate::model::ReplyVersions { paths, selected }))
}

pub(super) fn discard_empty(
    db: &Connection,
    chat: &str,
    path: i64,
    previous: i64,
    seq: i64,
) -> Result<()> {
    let has_reply: bool = db.query_row(
        "SELECT EXISTS(SELECT 1 FROM path_messages WHERE chat=?1 AND path=?2 AND seq>=?3)",
        params![chat, path, seq],
        |r| r.get(0),
    )?;
    if !has_reply {
        if active(db, chat)? == path {
            set_active(db, chat, previous)?;
        }
        db.execute(
            "DELETE FROM paths WHERE chat=?1 AND path=?2",
            params![chat, path],
        )?;
    }
    Ok(())
}

pub(super) fn reply_versions(
    db: &Connection,
    chat: &str,
    path: i64,
    seq: i64,
) -> Result<Option<crate::model::ReplyVersions>> {
    let paths = versions(db, chat, path, seq)?;
    if paths.len() > 1
        && let Some(selected) = paths.iter().position(|item| *item == path)
    {
        return Ok(Some(crate::model::ReplyVersions { paths, selected }));
    }
    Ok(None)
}

pub(super) fn set_active(db: &Connection, chat: &str, path: i64) -> Result<()> {
    ensure!(
        db.execute(
            "UPDATE chats SET active_path=?2 WHERE id=?1
             AND EXISTS(SELECT 1 FROM paths WHERE chat=?1 AND path=?2)",
            params![chat, path],
        )? == 1,
        "Conversation path no longer exists"
    );
    Ok(())
}

pub(super) fn branch(db: &Connection, chat: &str, origin: i64, before: i64) -> Result<i64> {
    let path = db.query_row(
        "INSERT INTO paths SELECT ?1,max(path)+1 FROM paths WHERE chat=?1 RETURNING path",
        [chat],
        |row| row.get(0),
    )?;
    db.execute(
        "INSERT INTO path_messages SELECT chat,?3,seq,node FROM path_messages
         WHERE chat=?1 AND path=?2 AND seq<?4",
        params![chat, origin, path, before],
    )?;
    db.execute(
        "INSERT INTO context_summaries SELECT chat,?3,through,text FROM context_summaries
         WHERE chat=?1 AND path=?2 AND through<?4",
        params![chat, origin, path, before],
    )?;
    set_active(db, chat, path)?;
    Ok(path)
}

pub(super) fn truncate(db: &Connection, chat: &str, path: i64, through: i64) -> Result<()> {
    db.execute(
        "DELETE FROM context_summaries WHERE chat=?1 AND path=?2 AND through>?3",
        params![chat, path, through],
    )?;
    db.execute(
        "DELETE FROM path_messages WHERE chat=?1 AND path=?2 AND seq>?3",
        params![chat, path, through],
    )?;
    db.execute(
        "DELETE FROM message_nodes AS msg WHERE chat=?1 AND NOT EXISTS(
            SELECT 1 FROM path_messages entry WHERE entry.chat=msg.chat AND entry.node=msg.seq
        )",
        [chat],
    )?;
    Ok(())
}

pub(super) fn append(db: &Connection, chat: &str, path: i64, node: i64) -> Result<i64> {
    Ok(db.query_row(
        "INSERT INTO path_messages
         SELECT ?1,?2,coalesce(max(seq),0)+1,?3 FROM path_messages WHERE chat=?1 AND path=?2
         RETURNING seq",
        params![chat, path, node],
        |row| row.get(0),
    )?)
}
