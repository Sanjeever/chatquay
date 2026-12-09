CREATE TABLE settings (name TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE TABLE providers (id TEXT PRIMARY KEY, data TEXT NOT NULL);
CREATE TABLE assistants (id TEXT PRIMARY KEY, data TEXT NOT NULL);
CREATE TABLE projects (id TEXT PRIMARY KEY, name TEXT NOT NULL, instruction TEXT NOT NULL, memory TEXT NOT NULL DEFAULT '');
CREATE TABLE project_files (
    id INTEGER PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects ON DELETE CASCADE,
    name TEXT NOT NULL,
    mime TEXT NOT NULL,
    data BLOB NOT NULL
);
CREATE TABLE chats (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    project_id TEXT REFERENCES projects ON DELETE SET NULL,
    branch_id INTEGER,
    model TEXT NOT NULL,
    assistant TEXT NOT NULL,
    pinned INTEGER NOT NULL DEFAULT 0,
    tools INTEGER NOT NULL DEFAULT 0,
    updated INTEGER NOT NULL
);
CREATE TABLE branches (
    id INTEGER PRIMARY KEY,
    chat_id TEXT NOT NULL REFERENCES chats ON DELETE CASCADE,
    parent_id INTEGER REFERENCES branches ON DELETE SET NULL,
    fork_position INTEGER NOT NULL DEFAULT 0,
    summary TEXT NOT NULL DEFAULT '',
    summary_through INTEGER NOT NULL DEFAULT 0,
    anchor TEXT NOT NULL DEFAULT ''
);
CREATE TABLE messages (
    id INTEGER PRIMARY KEY,
    text TEXT NOT NULL,
    role TEXT NOT NULL,
    status TEXT NOT NULL,
    detail TEXT NOT NULL
);
CREATE TABLE branch_messages (
    branch_id INTEGER NOT NULL REFERENCES branches ON DELETE CASCADE,
    position INTEGER NOT NULL,
    message_id INTEGER NOT NULL REFERENCES messages,
    PRIMARY KEY (branch_id, position)
) WITHOUT ROWID;
CREATE INDEX branch_messages_message ON branch_messages(message_id, branch_id);
CREATE TABLE drafts (
    chat_id TEXT PRIMARY KEY REFERENCES chats ON DELETE CASCADE,
    text TEXT NOT NULL
);
CREATE TABLE attachments (
    id INTEGER PRIMARY KEY,
    message_id INTEGER REFERENCES messages ON DELETE CASCADE,
    draft_id TEXT REFERENCES drafts ON DELETE CASCADE,
    name TEXT NOT NULL,
    mime TEXT NOT NULL,
    data BLOB NOT NULL,
    CHECK ((message_id IS NULL) <> (draft_id IS NULL))
);
CREATE INDEX attachments_message ON attachments(message_id, id);
CREATE INDEX attachments_draft ON attachments(draft_id, id);
CREATE VIRTUAL TABLE message_search USING fts5(text, content='messages', content_rowid='id', tokenize='trigram case_sensitive 0');
CREATE TRIGGER message_insert AFTER INSERT ON messages BEGIN
    INSERT INTO message_search(rowid,text) VALUES (new.id,new.text);
END;
CREATE TRIGGER message_delete AFTER DELETE ON messages BEGIN
    INSERT INTO message_search(message_search,rowid,text) VALUES ('delete',old.id,old.text);
END;
CREATE TRIGGER message_update AFTER UPDATE OF text ON messages BEGIN
    INSERT INTO message_search(message_search,rowid,text) VALUES ('delete',old.id,old.text);
    INSERT INTO message_search(rowid,text) VALUES (new.id,new.text);
END;
