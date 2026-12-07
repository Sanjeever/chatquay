use super::*;

pub(super) const MIGRATE: &str = "
CREATE INDEX IF NOT EXISTS chat_order ON chats(pinned DESC,updated DESC,id DESC);
CREATE TABLE search_keys (
    id INTEGER PRIMARY KEY,
    chat TEXT NOT NULL,
    node INTEGER NOT NULL,
    UNIQUE(chat,node),
    FOREIGN KEY(chat,node) REFERENCES message_nodes(chat,seq) ON DELETE CASCADE
);
CREATE VIRTUAL TABLE message_text USING fts5(
    body, content='', contentless_delete=1, tokenize='trigram'
);
INSERT INTO search_keys(chat,node) SELECT chat,seq FROM message_nodes WHERE body<>'';
INSERT INTO message_text(rowid,body)
    SELECT key.id,message.body FROM search_keys key
    JOIN message_nodes message ON message.chat=key.chat AND message.seq=key.node;
CREATE TRIGGER index_message AFTER INSERT ON message_nodes WHEN NEW.body<>'' BEGIN
    INSERT INTO search_keys(chat,node) VALUES(NEW.chat,NEW.seq);
    INSERT INTO message_text(rowid,body) VALUES(last_insert_rowid(),NEW.body);
END;
CREATE TRIGGER unindex_message AFTER DELETE ON search_keys BEGIN
    DELETE FROM message_text WHERE rowid=OLD.id;
END;
PRAGMA user_version=9;";

const RECENT_LIMIT: usize = 1024;
const SHORT_RECENT_LIMIT: usize = 4096;
const SEARCH_PAGE: usize = 64;

const RECENT: &str = "
WITH recent AS MATERIALIZED (
    SELECT c.id AS chat,p.node
    FROM chats c INDEXED BY chat_order
    CROSS JOIN path_messages p ON p.chat=c.id AND p.path=c.active_path
    ORDER BY c.pinned DESC,c.updated DESC,c.id DESC,p.seq DESC LIMIT ?3
), matches AS MATERIALIZED (
    SELECT r.chat,r.node,instr(lower(m.body),?1) AS position
    FROM recent r
    CROSS JOIN message_nodes m ON m.chat=r.chat AND m.seq=r.node
    WHERE instr(lower(m.body),?1)>0
)";

const SCAN: &str = "
WITH matches AS MATERIALIZED (
    SELECT chat,seq AS node,instr(lower(body),?1) AS position
    FROM message_nodes WHERE instr(lower(body),?1)>0
)";

const INDEXED: &str = "
WITH matches AS MATERIALIZED (
    SELECT key.chat,key.node,instr(lower(m.body),?1) AS position
    FROM message_text
    CROSS JOIN search_keys key ON key.id=message_text.rowid
    CROSS JOIN message_nodes m ON m.chat=key.chat AND m.seq=key.node
    WHERE message_text MATCH ?3 AND instr(lower(m.body),?1)>0
)";

const RESULTS: &str = "
, first_page AS MATERIALIZED (
    SELECT id,title,seq,chat_node,position,pinned,updated FROM (
        SELECT id,title,NULL AS seq,NULL AS chat_node,0 AS position,pinned,updated
        FROM chats WHERE instr(lower(title),?1)>0
        UNION ALL
        SELECT c.id,c.title,p.seq,h.node,h.position,c.pinned,c.updated
        FROM matches h
        CROSS JOIN chats c ON c.id=h.chat
        CROSS JOIN path_messages p INDEXED BY path_message_node
            ON p.chat=h.chat AND p.path=c.active_path AND p.node=h.node
    ) ORDER BY pinned DESC,updated DESC,id DESC,seq DESC LIMIT ?4 OFFSET ?2
)
SELECT f.id,f.title,f.seq,coalesce(substr(m.body,max(1,f.position-32),120),'')";

const ORDERED: &str = "
FROM first_page f
LEFT JOIN message_nodes m ON m.chat=f.id AND m.seq=f.chat_node
ORDER BY f.pinned DESC,f.updated DESC,f.id DESC,f.seq DESC";

impl Store {
    pub fn search(&self, term: &str, offset: usize) -> Result<Vec<Hit>> {
        let term = term.trim().to_ascii_lowercase();
        if term.is_empty() {
            return Ok(Vec::new());
        }
        let indexed = term.chars().nth(2).is_some() && !term.contains('\0');
        let recent_limit = if indexed {
            RECENT_LIMIT
        } else {
            SHORT_RECENT_LIMIT
        };
        if offset <= recent_limit - SEARCH_PAGE {
            // Recent messages can fill a page by themselves for common queries.
            let (recent, complete) = self.search_page(
                RECENT,
                ", (SELECT count(*) FROM recent)<?3 OR (SELECT count(*) FROM matches)>=?2+?4",
                &term,
                offset,
                &recent_limit,
            )?;
            if complete {
                return Ok(recent);
            }
        }

        let (hits, _) = if indexed {
            // Quoting the whole term makes FTS operators and punctuation literal.
            let phrase = format!("\"{}\"", term.replace('"', "\"\""));
            self.search_page(INDEXED, ", 1", &term, offset, &phrase)?
        } else {
            self.search_page(SCAN, ", 1", &term, offset, &rusqlite::types::Null)?
        };
        Ok(hits)
    }

    fn search_page(
        &self,
        plan: &str,
        completeness: &str,
        term: &str,
        offset: usize,
        parameter: &dyn rusqlite::ToSql,
    ) -> Result<(Vec<Hit>, bool)> {
        let sql = format!("{plan}{RESULTS}{completeness}{ORDERED}");
        let mut statement = self.0.prepare_cached(&sql)?;
        let parameters: &[&dyn rusqlite::ToSql] = &[&term, &offset, parameter, &SEARCH_PAGE];
        let mut cursor = statement.query(parameters)?;
        let mut rows = Vec::new();
        let mut complete = false;
        while let Some(r) = cursor.next()? {
            complete = r.get(4)?;
            rows.push(Hit {
                chat: r.get(0)?,
                title: r.get(1)?,
                seq: r.get(2)?,
                excerpt: r.get(3)?,
            });
        }
        Ok((rows, complete))
    }
}
