-- Run-scoped objectives: a module's objective id is reused by every run of the
-- module (many flocks play the same module in a gathering), so each run's row
-- gets a unique primary key and keeps the authored id in ref.
ALTER TABLE objectives ADD COLUMN ref TEXT NOT NULL DEFAULT '';
CREATE INDEX idx_objectives_run_ref ON objectives(run_id, ref);
