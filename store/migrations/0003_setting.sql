-- 0003_setting.sql: user settings local to this installation.
--
-- Settings such as the day a week starts on are not sync candidates: they
-- stay on this device and are never recorded in the outbox.

CREATE TABLE setting (
    key   TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
