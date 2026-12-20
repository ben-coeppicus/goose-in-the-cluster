-- Pause bookkeeping: when the current pause began and how many seconds of
-- earlier pauses have accumulated, so time budgets exclude paused time.
ALTER TABLE runs ADD COLUMN paused_at TEXT;
ALTER TABLE runs ADD COLUMN paused_seconds INTEGER NOT NULL DEFAULT 0;
