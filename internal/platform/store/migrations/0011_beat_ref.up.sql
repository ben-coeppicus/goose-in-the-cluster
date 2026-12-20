-- Run-scoped beats: many runs play the same module, so each run's beat row
-- gets a unique primary key and keeps the authored beat id in ref.
ALTER TABLE beats ADD COLUMN ref TEXT NOT NULL DEFAULT '';
CREATE INDEX idx_beats_run_ref ON beats(run_id, ref);
