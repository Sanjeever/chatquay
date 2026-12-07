use super::*;

pub(super) const MIGRATE: &str = "
CREATE TABLE projects (
    id TEXT PRIMARY KEY, name TEXT NOT NULL, instructions TEXT NOT NULL
);
ALTER TABLE chats ADD COLUMN project TEXT REFERENCES projects(id) ON DELETE SET NULL;
CREATE INDEX project_chat_order ON chats(project,pinned DESC,updated DESC,id DESC);
CREATE TABLE project_files (
    project TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    id TEXT NOT NULL, name TEXT NOT NULL, body TEXT NOT NULL,
    PRIMARY KEY(project,id)
) WITHOUT ROWID;
CREATE TRIGGER remove_project_draft AFTER DELETE ON projects BEGIN
    DELETE FROM drafts WHERE chat='project:'||old.id;
END;
PRAGMA user_version=6;";

const PROJECT_CONTEXT_LIMIT: usize = 48 * 1024;

#[derive(Clone, Default)]
pub struct Project {
    pub id: Id,
    pub name: String,
    pub instructions: String,
}

#[derive(Clone)]
pub struct ProjectEntry {
    pub id: Id,
    pub name: String,
}

#[derive(Clone)]
pub struct ProjectFile {
    pub id: Id,
    pub name: String,
}

impl Store {
    pub fn projects(&self) -> Result<Vec<ProjectEntry>> {
        Ok(self
            .0
            .prepare_cached("SELECT id,name FROM projects ORDER BY name COLLATE NOCASE,id")?
            .query_map([], |r| {
                Ok(ProjectEntry {
                    id: r.get(0)?,
                    name: r.get(1)?,
                })
            })?
            .collect::<rusqlite::Result<_>>()?)
    }

    pub fn project(&self, id: &str) -> Result<Project> {
        self.0
            .query_row(
                "SELECT id,name,instructions FROM projects WHERE id=?1",
                [id],
                project_row,
            )
            .optional()?
            .context("Project no longer exists")
    }

    pub fn save_project(&mut self, project: &mut Project) -> Result<()> {
        ensure!(!project.name.trim().is_empty(), "Enter a project name");
        let tx = self
            .0
            .transaction_with_behavior(rusqlite::TransactionBehavior::Immediate)?;
        let file_size = project_file_size(&tx, &project.id)?;
        ensure!(
            file_size + project.instructions.len() <= PROJECT_CONTEXT_LIMIT,
            "Project context exceeds 48 KiB"
        );
        if project.id.is_empty() {
            project.id = id();
            tx.execute(
                "INSERT INTO projects VALUES(?1,?2,?3)",
                params![project.id, project.name.trim(), project.instructions],
            )?;
        } else {
            ensure!(
                tx.execute(
                    "UPDATE projects SET name=?2,instructions=?3 WHERE id=?1",
                    params![project.id, project.name.trim(), project.instructions]
                )? == 1,
                "Project no longer exists"
            );
        }
        tx.commit()?;
        Ok(())
    }

    pub fn delete_project(&self, project: &str) -> Result<()> {
        self.0
            .execute("DELETE FROM projects WHERE id=?1", [project])?;
        Ok(())
    }

    pub fn project_chats(&self, project: &str, offset: usize) -> Result<Vec<Chat>> {
        Ok(self
            .0
            .prepare_cached(
                "SELECT id,title,pinned,model,assistant,active_path,project,options FROM chats
             WHERE project=?1 ORDER BY pinned DESC,updated DESC,id DESC LIMIT 64 OFFSET ?2",
            )?
            .query_map(params![project, offset], chat_row)?
            .collect::<rusqlite::Result<_>>()?)
    }

    pub fn set_project(&self, chat: &str, project: Option<&str>) -> Result<()> {
        ensure!(
            self.0.execute(
                "UPDATE chats SET project=?2 WHERE id=?1",
                params![chat, project]
            )? == 1,
            "Conversation no longer exists"
        );
        Ok(())
    }

    pub fn project_files(&self, project: &str) -> Result<Vec<ProjectFile>> {
        Ok(self.0.prepare_cached(
            "SELECT id,name FROM project_files WHERE project=?1 ORDER BY name COLLATE NOCASE,id",
        )?.query_map([project], |r| Ok(ProjectFile { id: r.get(0)?, name: r.get(1)? }))?
            .collect::<rusqlite::Result<_>>()?)
    }

    pub fn add_project_files(&mut self, project: &str, files: Vec<Part>) -> Result<()> {
        let tx = self
            .0
            .transaction_with_behavior(rusqlite::TransactionBehavior::Immediate)?;
        let size = tx.query_row(
            "SELECT length(CAST(instructions AS BLOB)) FROM projects WHERE id=?1",
            [project],
            |r| r.get::<_, usize>(0),
        )? + project_file_size(&tx, project)?;
        let mut remaining = PROJECT_CONTEXT_LIMIT.saturating_sub(size);
        for file in files {
            let Part::Document { name, text } = file else {
                anyhow::bail!("Project files must be UTF-8 text");
            };
            remaining = remaining
                .checked_sub(name.len() + text.len())
                .context("Project context exceeds 48 KiB")?;
            tx.execute(
                "INSERT INTO project_files VALUES(?1,?2,?3,?4)",
                params![project, id(), name, text],
            )?;
        }
        tx.commit()?;
        Ok(())
    }

    pub fn remove_project_file(&self, project: &str, file: &str) -> Result<()> {
        self.0.execute(
            "DELETE FROM project_files WHERE project=?1 AND id=?2",
            params![project, file],
        )?;
        Ok(())
    }

    pub(crate) fn project_context(&self, id: &str) -> Result<String> {
        let snapshot = self.0.unchecked_transaction()?;
        let mut context = self.project(id)?.instructions;
        {
            let mut files = snapshot.prepare_cached(
                "SELECT name,body FROM project_files WHERE project=?1 ORDER BY name COLLATE NOCASE,id",
            )?;
            let mut files = files.query([id])?;
            while let Some(row) = files.next()? {
                use std::fmt::Write as _;
                let name: String = row.get(0)?;
                let body: String = row.get(1)?;
                write!(context, "\n\n[Project file: {name}]\n{body}")?;
            }
        }
        snapshot.commit()?;
        Ok(context)
    }
}

fn project_file_size(db: &Connection, project: &str) -> Result<usize> {
    Ok(db.query_row(
        "SELECT coalesce(sum(length(CAST(name AS BLOB))+length(CAST(body AS BLOB))),0)
         FROM project_files WHERE project=?1",
        [project],
        |r| r.get(0),
    )?)
}

fn project_row(row: &Row<'_>) -> rusqlite::Result<Project> {
    Ok(Project {
        id: row.get(0)?,
        name: row.get(1)?,
        instructions: row.get(2)?,
    })
}
