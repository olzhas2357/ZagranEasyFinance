package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func EnsureManagerPlanSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const schema = `
ALTER TABLE clients ADD COLUMN IF NOT EXISTS completed_at TIMESTAMPTZ;
UPDATE clients SET completed_at=updated_at
WHERE completed_at IS NULL AND (status='completed' OR (funnel='sales' AND stage_id=5));

CREATE OR REPLACE FUNCTION set_client_completed_at() RETURNS TRIGGER AS $set_client_completed_at$
BEGIN
  IF NEW.status='completed' OR (NEW.funnel='sales' AND NEW.stage_id=5) THEN
	NEW.completed_at=CASE WHEN TG_OP='INSERT' THEN COALESCE(NEW.completed_at,NOW()) ELSE COALESCE(OLD.completed_at,NOW()) END;
	ELSIF TG_OP='UPDATE' AND (OLD.status='completed' OR (OLD.funnel='sales' AND OLD.stage_id=5)) THEN
    NEW.completed_at=NULL;
  END IF;
  RETURN NEW;
END;
$set_client_completed_at$ LANGUAGE plpgsql;
DROP TRIGGER IF EXISTS trigger_set_client_completed_at ON clients;
CREATE TRIGGER trigger_set_client_completed_at BEFORE INSERT OR UPDATE ON clients
FOR EACH ROW EXECUTE FUNCTION set_client_completed_at();

CREATE TABLE IF NOT EXISTS manager_monthly_plans (
  id SERIAL PRIMARY KEY,
  user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  manager_id INT NOT NULL REFERENCES managers(id) ON DELETE CASCADE,
  month DATE NOT NULL,
  planned_revenue NUMERIC(15,2) NOT NULL DEFAULT 0 CHECK(planned_revenue>=0),
  planned_clients INT NOT NULL DEFAULT 0 CHECK(planned_clients>=0),
  planned_sales INT NOT NULL DEFAULT 0 CHECK(planned_sales>=0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE(user_id,manager_id,month)
);
CREATE INDEX IF NOT EXISTS idx_manager_monthly_plans_month ON manager_monthly_plans(user_id,month);

ALTER TABLE manager_monthly_plans ADD COLUMN IF NOT EXISTS planned_daily_calls INT NOT NULL DEFAULT 0 CHECK(planned_daily_calls>=0);
ALTER TABLE manager_monthly_plans ADD COLUMN IF NOT EXISTS planned_daily_followups INT NOT NULL DEFAULT 0 CHECK(planned_daily_followups>=0);
ALTER TABLE manager_monthly_plans ADD COLUMN IF NOT EXISTS planned_daily_qualified_leads INT NOT NULL DEFAULT 0 CHECK(planned_daily_qualified_leads>=0);
ALTER TABLE manager_monthly_plans ADD COLUMN IF NOT EXISTS planned_daily_meetings INT NOT NULL DEFAULT 0 CHECK(planned_daily_meetings>=0);
ALTER TABLE manager_monthly_plans ADD COLUMN IF NOT EXISTS planned_weekly_successful_meetings INT NOT NULL DEFAULT 0 CHECK(planned_weekly_successful_meetings>=0);
ALTER TABLE manager_monthly_plans ADD COLUMN IF NOT EXISTS actual_successful_meetings INT NOT NULL DEFAULT 0 CHECK(actual_successful_meetings>=0);
ALTER TABLE manager_monthly_plans ADD COLUMN IF NOT EXISTS planned_daily_new_leads INT NOT NULL DEFAULT 0 CHECK(planned_daily_new_leads>=0);
ALTER TABLE manager_monthly_plans ADD COLUMN IF NOT EXISTS planned_daily_successful_meetings INT NOT NULL DEFAULT 0 CHECK(planned_daily_successful_meetings>=0);

CREATE TABLE IF NOT EXISTS manager_daily_activity (
  user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  manager_id INT NOT NULL REFERENCES managers(id) ON DELETE CASCADE,
  activity_date DATE NOT NULL,
  calls INT NOT NULL DEFAULT 0 CHECK(calls>=0),
  followups INT NOT NULL DEFAULT 0 CHECK(followups>=0),
  qualified_leads INT NOT NULL DEFAULT 0 CHECK(qualified_leads>=0),
  scheduled_meetings INT NOT NULL DEFAULT 0 CHECK(scheduled_meetings>=0),
  successful_meetings INT NOT NULL DEFAULT 0 CHECK(successful_meetings>=0),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY(user_id,manager_id,activity_date)
);
ALTER TABLE manager_daily_activity ADD COLUMN IF NOT EXISTS successful_meetings INT NOT NULL DEFAULT 0 CHECK(successful_meetings>=0);
ALTER TABLE manager_daily_activity ADD COLUMN IF NOT EXISTS new_leads INT;
ALTER TABLE manager_daily_activity ADD COLUMN IF NOT EXISTS processed_leads INT NOT NULL DEFAULT 0 CHECK(processed_leads>=0);
ALTER TABLE manager_daily_activity ADD COLUMN IF NOT EXISTS unprocessed_leads INT NOT NULL DEFAULT 0 CHECK(unprocessed_leads>=0);
UPDATE manager_daily_activity SET new_leads=0 WHERE new_leads IS NULL;
ALTER TABLE manager_daily_activity ALTER COLUMN new_leads SET DEFAULT 0;
ALTER TABLE manager_daily_activity ALTER COLUMN new_leads SET NOT NULL;
DO $manager_activity_constraints$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint
    WHERE conname='manager_daily_activity_new_leads_check'
      AND conrelid='manager_daily_activity'::regclass
  ) THEN
    ALTER TABLE manager_daily_activity
      ADD CONSTRAINT manager_daily_activity_new_leads_check CHECK(new_leads>=0);
  END IF;
END;
$manager_activity_constraints$;
CREATE INDEX IF NOT EXISTS idx_manager_daily_activity_date ON manager_daily_activity(user_id,activity_date);

CREATE TABLE IF NOT EXISTS manager_kpi_weights (
  user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  metric_key TEXT NOT NULL CHECK(metric_key IN ('revenue','new_leads','deals','calls','followups','qualified_leads','scheduled_meetings','successful_meetings')),
  weight NUMERIC(5,2) NOT NULL DEFAULT 12.5 CHECK(weight>=0 AND weight<=100),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY(user_id,metric_key)
);
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("ensure manager plan schema: %w", err)
	}
	return nil
}
