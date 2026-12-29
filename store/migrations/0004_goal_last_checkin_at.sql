-- 0004_goal_last_checkin_at.sql: Check-in state of a Goal.
--
-- last_checkin_at records the last Check-in (or Goal Log, which counts as a
-- Check-in). A Goal whose last Check-in is one month (monthly cadence) or
-- three months (quarterly cadence) old is due; a Goal never checked in anchors
-- on created_at.

ALTER TABLE goal ADD COLUMN last_checkin_at TEXT;
