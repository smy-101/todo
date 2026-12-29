-- 0001_init.sql: the full v1 schema.
--
-- All sync candidate tables (goal, project, task, goal_log, attachment) carry
-- TEXT UUID primary keys and the same audit columns (created_at, updated_at,
-- updated_by_device_id, deleted, deleted_at). Deletes are soft everywhere;
-- only outbox uses an INTEGER AUTOINCREMENT key. schema_migrations is created
-- by the migration runner itself.

CREATE TABLE device (
    device_id  TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE goal (
    id                   TEXT PRIMARY KEY,
    title                TEXT NOT NULL,
    notes                TEXT NOT NULL DEFAULT '',
    target_month         TEXT NOT NULL,
    target_value         REAL,
    unit                 TEXT NOT NULL DEFAULT '',
    checkin_cadence      TEXT NOT NULL DEFAULT 'monthly'
                         CHECK (checkin_cadence IN ('monthly', 'quarterly')),
    archived_at          TEXT,
    created_at           TEXT NOT NULL,
    updated_at           TEXT NOT NULL,
    updated_by_device_id TEXT NOT NULL,
    deleted              INTEGER NOT NULL DEFAULT 0,
    deleted_at           TEXT
);

CREATE TABLE project (
    id                   TEXT PRIMARY KEY,
    title                TEXT NOT NULL,
    notes                TEXT NOT NULL DEFAULT '',
    goal_id              TEXT,
    deadline             TEXT,
    completed_at         TEXT,
    created_at           TEXT NOT NULL,
    updated_at           TEXT NOT NULL,
    updated_by_device_id TEXT NOT NULL,
    deleted              INTEGER NOT NULL DEFAULT 0,
    deleted_at           TEXT
);

CREATE TABLE task (
    id                   TEXT PRIMARY KEY,
    title                TEXT NOT NULL,
    notes                TEXT NOT NULL DEFAULT '',
    parent_type          TEXT CHECK (parent_type IN ('project', 'task', 'goal')),
    parent_id            TEXT,
    planned_date         TEXT,
    deadline             TEXT,
    sort_order           INTEGER NOT NULL DEFAULT 0,
    completed_at         TEXT,
    rollover_count       INTEGER NOT NULL DEFAULT 0,
    repeat_rule          TEXT,
    series_id            TEXT,
    created_at           TEXT NOT NULL,
    updated_at           TEXT NOT NULL,
    updated_by_device_id TEXT NOT NULL,
    deleted              INTEGER NOT NULL DEFAULT 0,
    deleted_at           TEXT
);

CREATE TABLE goal_log (
    id                   TEXT PRIMARY KEY,
    goal_id              TEXT NOT NULL,
    value                REAL NOT NULL,
    logged_at            TEXT NOT NULL,
    notes                TEXT NOT NULL DEFAULT '',
    created_at           TEXT NOT NULL,
    updated_at           TEXT NOT NULL,
    updated_by_device_id TEXT NOT NULL,
    deleted              INTEGER NOT NULL DEFAULT 0,
    deleted_at           TEXT
);

CREATE TABLE attachment (
    id                   TEXT PRIMARY KEY,
    task_id              TEXT NOT NULL,
    sha256               TEXT NOT NULL,
    size_bytes           INTEGER NOT NULL,
    mime_type            TEXT NOT NULL DEFAULT '',
    original_name        TEXT NOT NULL,
    mode                 TEXT NOT NULL CHECK (mode IN ('embedded', 'linked')),
    source_path          TEXT,
    created_at           TEXT NOT NULL,
    updated_at           TEXT NOT NULL,
    updated_by_device_id TEXT NOT NULL,
    deleted              INTEGER NOT NULL DEFAULT 0,
    deleted_at           TEXT
);

CREATE TABLE outbox (
    seq         INTEGER PRIMARY KEY AUTOINCREMENT,
    entity_type TEXT NOT NULL,
    entity_id   TEXT NOT NULL,
    op          TEXT NOT NULL,
    payload     TEXT NOT NULL,
    created_at  TEXT NOT NULL
);

CREATE INDEX idx_task_parent ON task (parent_type, parent_id, sort_order);
CREATE INDEX idx_task_planned_date ON task (planned_date);
CREATE INDEX idx_task_completed_at ON task (completed_at);
CREATE INDEX idx_task_deleted ON task (deleted, deleted_at);
CREATE INDEX idx_project_goal ON project (goal_id);
CREATE INDEX idx_goal_log_goal ON goal_log (goal_id, logged_at);
CREATE INDEX idx_attachment_task ON attachment (task_id);
CREATE INDEX idx_attachment_sha256 ON attachment (sha256);
CREATE INDEX idx_outbox_entity ON outbox (entity_type, entity_id);
