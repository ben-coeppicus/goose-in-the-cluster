-- Daemon runtime state per session: where the role-scoped kubeconfig lives,
-- the provisioned cluster to dispose on session end (FR-78), the last SSE
-- event seen (Last-Event-ID resume, FR-77), and the display name used to join.
ALTER TABLE local_sessions ADD COLUMN kubeconfig_path TEXT NOT NULL DEFAULT '';
ALTER TABLE local_sessions ADD COLUMN provision_job_id TEXT NOT NULL DEFAULT '';
ALTER TABLE local_sessions ADD COLUMN last_event_id TEXT NOT NULL DEFAULT '';
ALTER TABLE local_sessions ADD COLUMN display_name TEXT NOT NULL DEFAULT '';
ALTER TABLE local_sessions ADD COLUMN is_host INTEGER NOT NULL DEFAULT 0;
