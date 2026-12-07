use serde::{Deserialize, Serialize};
use std::path::PathBuf;

use super::*;

pub(super) const MIGRATE: &str = "
CREATE TABLE drafts(chat TEXT PRIMARY KEY, data TEXT NOT NULL) WITHOUT ROWID;
CREATE TRIGGER remove_chat_draft AFTER DELETE ON chats BEGIN
    DELETE FROM drafts WHERE chat=old.id;
END;
PRAGMA user_version=5;";

#[derive(Default, Serialize, Deserialize)]
pub struct StoredDraft {
    pub text: String,
    pub files: Vec<StoredAttachment>,
    pub edit: Option<i64>,
    pub retained: Vec<(usize, String)>,
    pub previous: Option<Box<StoredDraft>>,
    #[serde(default)]
    pub options: ChatOptions,
}

impl StoredDraft {
    fn is_empty(&self) -> bool {
        self.text.is_empty()
            && self.files.is_empty()
            && self.edit.is_none()
            && self.options == ChatOptions::default()
    }
}

#[derive(Serialize, Deserialize)]
pub enum StoredAttachment {
    File(PathBuf),
    Clipboard { mime: String, data: String },
}

impl Store {
    pub fn draft(&self, chat: Option<&str>) -> Result<Option<StoredDraft>> {
        Ok(self
            .0
            .query_row(
                "SELECT data FROM drafts WHERE chat=?1",
                [chat.unwrap_or_default()],
                |r| decode(r, 0),
            )
            .optional()?)
    }

    pub fn save_drafts(&mut self, drafts: Vec<(Option<Id>, StoredDraft)>) -> Result<()> {
        let drafts = drafts
            .into_iter()
            .map(|(chat, draft)| {
                let json = (!draft.is_empty())
                    .then(|| serde_json::to_string(&draft))
                    .transpose()?;
                Ok((chat.unwrap_or_default(), json))
            })
            .collect::<Result<Vec<_>>>()?;
        let tx = self.0.transaction()?;
        for (chat, draft) in drafts {
            if let Some(draft) = draft {
                tx.execute(
                    "INSERT INTO drafts(chat,data) SELECT ?1,?2
                    WHERE ?1='' OR EXISTS(SELECT 1 FROM chats WHERE id=?1)
                        OR EXISTS(SELECT 1 FROM projects WHERE id=substr(?1,9) AND ?1 LIKE 'project:%')
                    ON CONFLICT(chat) DO UPDATE SET data=excluded.data",
                    params![chat, draft],
                )?;
            } else {
                tx.execute("DELETE FROM drafts WHERE chat=?1", [chat])?;
            }
        }
        tx.commit()?;
        Ok(())
    }
}
