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
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("ensure manager plan schema: %w", err)
	}
	return nil
}
