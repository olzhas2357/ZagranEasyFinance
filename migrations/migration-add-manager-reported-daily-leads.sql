ALTER TABLE manager_daily_activity
  ADD COLUMN IF NOT EXISTS new_leads INT;
ALTER TABLE manager_daily_activity
  ADD COLUMN IF NOT EXISTS processed_leads INT NOT NULL DEFAULT 0 CHECK (processed_leads >= 0);
ALTER TABLE manager_daily_activity
  ADD COLUMN IF NOT EXISTS unprocessed_leads INT NOT NULL DEFAULT 0 CHECK (unprocessed_leads >= 0);

UPDATE manager_daily_activity SET new_leads = 0 WHERE new_leads IS NULL;
ALTER TABLE manager_daily_activity
  ALTER COLUMN new_leads SET DEFAULT 0,
  ALTER COLUMN new_leads SET NOT NULL;

DO $manager_activity_constraints$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname = 'manager_daily_activity_new_leads_check'
      AND conrelid = 'manager_daily_activity'::regclass
  ) THEN
    ALTER TABLE manager_daily_activity
      ADD CONSTRAINT manager_daily_activity_new_leads_check CHECK (new_leads >= 0);
  END IF;
END;
$manager_activity_constraints$;
