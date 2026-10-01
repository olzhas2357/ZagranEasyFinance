package db

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
)

func EnsureTimesheetSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const schema = `
CREATE TABLE IF NOT EXISTS employee_work_schedules(
  user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  employee_id INT NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
  weekday SMALLINT NOT NULL CHECK(weekday BETWEEN 1 AND 7),
  planned_hours NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK(planned_hours BETWEEN 0 AND 24),
  PRIMARY KEY(employee_id,weekday)
);
CREATE TABLE IF NOT EXISTS timesheet_entries(
  id SERIAL PRIMARY KEY,user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  employee_id INT NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
  work_date DATE NOT NULL,hours NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK(hours BETWEEN 0 AND 24),
  kind VARCHAR(20) NOT NULL DEFAULT 'worked' CHECK(kind IN('worked','day_off','vacation','sick','absence')),
  comment TEXT NOT NULL DEFAULT '',updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE(user_id,employee_id,work_date)
);
ALTER TABLE timesheet_entries ADD COLUMN IF NOT EXISTS planned_hours NUMERIC(5,2) CHECK(planned_hours BETWEEN 0 AND 24);
CREATE TABLE IF NOT EXISTS timesheet_month_approvals(
  user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  employee_id INT NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
  month DATE NOT NULL,planned_hours NUMERIC(8,2) NOT NULL DEFAULT 0,
  worked_hours NUMERIC(8,2) NOT NULL DEFAULT 0,
  status VARCHAR(20) NOT NULL DEFAULT 'approved' CHECK(status IN('approved','reopened')),
  approved_by INT REFERENCES users(id) ON DELETE SET NULL,approved_at TIMESTAMPTZ,
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),PRIMARY KEY(user_id,employee_id,month)
);
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS planned_hours NUMERIC(8,2) NOT NULL DEFAULT 0;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS worked_hours NUMERIC(8,2) NOT NULL DEFAULT 0;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS missing_hours NUMERIC(8,2) NOT NULL DEFAULT 0;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS overtime_hours NUMERIC(8,2) NOT NULL DEFAULT 0;
INSERT INTO employee_work_schedules(user_id,employee_id,weekday,planned_hours)
SELECT e.user_id,e.id,d,CASE WHEN d<=5 THEN 8 ELSE 0 END FROM employees e CROSS JOIN generate_series(1,7) d
ON CONFLICT(employee_id,weekday) DO NOTHING;

CREATE OR REPLACE FUNCTION create_default_employee_schedule() RETURNS TRIGGER AS $default_employee_schedule$
BEGIN
  INSERT INTO employee_work_schedules(user_id,employee_id,weekday,planned_hours)
  SELECT NEW.user_id,NEW.id,d,CASE WHEN d<=5 THEN 8 ELSE 0 END FROM generate_series(1,7) d
  ON CONFLICT(employee_id,weekday) DO NOTHING;
  RETURN NEW;
END;
$default_employee_schedule$ LANGUAGE plpgsql;
DROP TRIGGER IF EXISTS trigger_create_default_employee_schedule ON employees;
CREATE TRIGGER trigger_create_default_employee_schedule AFTER INSERT ON employees
FOR EACH ROW EXECUTE FUNCTION create_default_employee_schedule();
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("ensure timesheet schema: %w", err)
	}
	return nil
}
