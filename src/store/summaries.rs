use super::*;

pub(super) const MIGRATE: &str = "
CREATE TABLE context_summaries (
    chat TEXT NOT NULL,
    path INTEGER NOT NULL,
    through INTEGER NOT NULL,
    text TEXT NOT NULL,
    PRIMARY KEY(chat,path),
    FOREIGN KEY(chat,path) REFERENCES paths(chat,path) ON DELETE CASCADE
) WITHOUT ROWID;
PRAGMA user_version=7;";

#[derive(Debug)]
pub struct ContextSummary {
    pub through: i64,
    pub text: String,
}

impl Store {
    pub fn context_summary(&self, chat: &Chat) -> Result<Option<ContextSummary>> {
        Ok(self
            .0
            .query_row(
                "SELECT through,text FROM context_summaries WHERE chat=?1 AND path=?2",
                params![chat.id, chat.path],
                |r| {
                    Ok(ContextSummary {
                        through: r.get(0)?,
                        text: r.get(1)?,
                    })
                },
            )
            .optional()?)
    }

    pub fn remove_context_summary(&self, chat: &Chat) -> Result<()> {
        self.0.execute(
            "DELETE FROM context_summaries WHERE chat=?1 AND path=?2",
            params![chat.id, chat.path],
        )?;
        Ok(())
    }

    pub(crate) fn store_context_summary(
        &mut self,
        chat: &Chat,
        through: i64,
        node: i64,
        text: String,
    ) -> Result<ContextSummary> {
        let tx = self
            .0
            .transaction_with_behavior(rusqlite::TransactionBehavior::Immediate)?;
        ensure!(
            paths::active(&tx, &chat.id)? == chat.path
                && summary_anchor(&tx, chat, through)? == node,
            "Conversation changed while generating the summary"
        );
        ensure!(
            tx.execute(
                "INSERT INTO context_summaries VALUES(?1,?2,?3,?4)
             ON CONFLICT(chat,path) DO UPDATE SET through=excluded.through,text=excluded.text
             WHERE context_summaries.through<excluded.through",
                params![chat.id, chat.path, through, text],
            )? == 1,
            "Choose a reply after the current summary"
        );
        tx.commit()?;
        Ok(ContextSummary { through, text })
    }

    pub(crate) fn summary_transcript(&self, chat: &Chat, through: i64) -> Result<(i64, String)> {
        use std::fmt::Write as _;
        let tx = self.0.unchecked_transaction()?;
        let anchor = summary_anchor(&tx, chat, through)?;
        let mut transcript = String::new();
        let start = if let Some(summary) = self.context_summary(chat)? {
            ensure!(
                through > summary.through,
                "Choose a reply after the current summary"
            );
            writeln!(transcript, "Previous summary:\n{}", summary.text)?;
            summary.through
        } else {
            0
        };
        let limit = (chat.assistant.context_limit.unwrap_or(32_000) as usize)
            .saturating_mul(4)
            .saturating_sub(2048);
        let mut after = start;
        while after < through {
            let messages = self.page_on(chat, after, true, 4)?;
            ensure!(!messages.is_empty(), "Message no longer exists");
            for message in messages
                .into_iter()
                .take_while(|message| message.seq <= through)
            {
                after = message.seq;
                writeln!(
                    transcript,
                    "\n{}:",
                    if message.role == Role::User {
                        "User"
                    } else {
                        "Assistant"
                    }
                )?;
                for part in message.parts {
                    match part {
                        Part::Text(text) => writeln!(transcript, "{text}")?,
                        Part::Document { name, text } => writeln!(transcript, "[{name}]\n{text}")?,
                        Part::Image { name, .. } => {
                            writeln!(transcript, "[Image filename: {name}]")?
                        }
                        _ => {}
                    }
                    ensure!(
                        transcript.len() <= limit,
                        "Choose an earlier reply to fit the context limit"
                    );
                }
            }
        }
        tx.commit()?;
        Ok((anchor, transcript))
    }
}

fn summary_anchor(db: &Connection, chat: &Chat, through: i64) -> Result<i64> {
    db.query_row(
        "SELECT node FROM messages_on_paths WHERE chat=?1 AND path=?2 AND seq=?3 AND role=1",
        params![chat.id, chat.path, through],
        |r| r.get(0),
    )
    .optional()?
    .context("Choose an assistant reply for the summary")
}
