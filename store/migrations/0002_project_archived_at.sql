-- 0002_project_archived_at.sql: archiving a Project.
--
-- An archived Project leaves the sidebar's active and completed groups
-- without being completed or deleted.

ALTER TABLE project ADD COLUMN archived_at TEXT;
