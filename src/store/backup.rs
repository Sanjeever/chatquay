use rusqlite::OpenFlags;

use super::*;

impl Store {
    pub fn backup_to(&self, destination: &Path) -> Result<()> {
        snapshot(&self.0, destination)
    }

    pub fn restore_backup(source: &Path, destination: &Path) -> Result<()> {
        let db = open_read_only(source)?;
        check(&db)?;
        snapshot(&db, destination)
    }

    pub fn verify_backup(path: &Path) -> Result<()> {
        check(&open_read_only(path)?)
    }
}

fn open_read_only(path: &Path) -> Result<Connection> {
    let db = Connection::open_with_flags(path, OpenFlags::SQLITE_OPEN_READ_ONLY)?;
    db.execute_batch("PRAGMA trusted_schema=OFF;")?;
    db.busy_timeout(Duration::from_secs(5))?;
    Ok(db)
}

fn check(db: &Connection) -> Result<()> {
    let version: i64 = db.pragma_query_value(None, "user_version", |r| r.get(0))?;
    let tables: u8 = db.query_row(
        "SELECT count(*) FROM sqlite_schema WHERE type='table' AND name IN ('chats','settings','profiles')",
        [],
        |row| row.get(0),
    )?;
    ensure!(
        (1..=SCHEMA_VERSION).contains(&version) && tables == 3,
        "Unsupported ChatQuay workspace file"
    );
    let integrity: String = db.query_row("PRAGMA quick_check", [], |row| row.get(0))?;
    ensure!(integrity == "ok", "Workspace integrity check failed");
    let mut keys = db.prepare("PRAGMA foreign_key_check")?;
    ensure!(
        keys.query([])?.next()?.is_none(),
        "Workspace integrity check failed"
    );
    Ok(())
}

fn snapshot(db: &Connection, destination: &Path) -> Result<()> {
    ensure!(
        !destination.exists(),
        "A file already exists at the destination"
    );
    let directory = destination
        .parent()
        .filter(|path| !path.as_os_str().is_empty())
        .unwrap_or(Path::new("."));
    let staged = tempfile::NamedTempFile::new_in(directory)?;
    db.execute(
        "VACUUM INTO ?1",
        [staged.path().to_str().context("Invalid workspace path")?],
    )?;
    check(&open_read_only(staged.path())?)?;
    staged.as_file().sync_all()?;
    staged
        .persist_noclobber(destination)
        .context("Could not save the workspace file")?;
    Ok(())
}
