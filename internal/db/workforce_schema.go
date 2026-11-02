package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EnsureWorkforceSchema makes employees the canonical people and salary source.
// A manager is an extension of an employee, not a second independent person.
func EnsureWorkforceSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const schema = `
ALTER TABLE managers ADD COLUMN IF NOT EXISTS employee_id INT REFERENCES employees(id) ON DELETE RESTRICT;

-- Link unambiguous existing records by email first.
UPDATE managers m
SET employee_id = e.id
FROM employees e
WHERE m.employee_id IS NULL
  AND e.user_id = m.user_id
  AND NULLIF(trim(e.email), '') IS NOT NULL
  AND lower(trim(e.email)) = lower(trim(m.email))
  AND (SELECT COUNT(*) FROM employees candidate
       WHERE candidate.user_id=m.user_id
         AND NULLIF(trim(candidate.email), '') IS NOT NULL
         AND lower(trim(candidate.email))=lower(trim(m.email))) = 1
  AND (SELECT COUNT(*) FROM managers candidate
       WHERE candidate.user_id=m.user_id
         AND NULLIF(trim(candidate.email), '') IS NOT NULL
         AND lower(trim(candidate.email))=lower(trim(m.email))) = 1;

-- Then link by name only when both sides are unique within the company.
UPDATE managers m
SET employee_id = e.id
FROM employees e
WHERE m.employee_id IS NULL
  AND e.user_id = m.user_id
  AND lower(regexp_replace(trim(e.name), '\\s+', ' ', 'g')) =
      lower(regexp_replace(trim(m.name), '\\s+', ' ', 'g'))
	AND NOT EXISTS (SELECT 1 FROM managers linked WHERE linked.employee_id=e.id)
  AND (SELECT COUNT(*) FROM employees candidate
       WHERE candidate.user_id=m.user_id
         AND lower(regexp_replace(trim(candidate.name), '\\s+', ' ', 'g')) =
             lower(regexp_replace(trim(m.name), '\\s+', ' ', 'g'))) = 1
  AND (SELECT COUNT(*) FROM managers candidate
       WHERE candidate.user_id=m.user_id
         AND lower(regexp_replace(trim(candidate.name), '\\s+', ' ', 'g')) =
             lower(regexp_replace(trim(m.name), '\\s+', ' ', 'g'))) = 1;

-- Preserve every old manager: create an employee only for unmatched records.
DO $workforce_backfill$
DECLARE
  manager_row RECORD;
  new_employee_id INT;
BEGIN
  FOR manager_row IN
    SELECT id,user_id,name,email,fixed_salary,is_active
    FROM managers WHERE employee_id IS NULL AND NOT is_director ORDER BY id
  LOOP
    INSERT INTO employees (user_id,name,email,position,role,default_salary,status)
    VALUES (manager_row.user_id,manager_row.name,COALESCE(manager_row.email,''),'Менеджер','manager',
            COALESCE(manager_row.fixed_salary,0),
            CASE WHEN manager_row.is_active THEN 'active' ELSE 'inactive' END)
    RETURNING id INTO new_employee_id;
    UPDATE managers SET employee_id=new_employee_id WHERE id=manager_row.id;
  END LOOP;
END $workforce_backfill$;

-- Keep a non-zero legacy manager salary when the matched employee had no salary yet.
UPDATE employees e
SET default_salary=m.fixed_salary, updated_at=NOW()
FROM managers m
WHERE m.employee_id=e.id AND COALESCE(e.default_salary,0)=0 AND COALESCE(m.fixed_salary,0)>0;

-- From this point the employee salary is canonical.
UPDATE managers m
SET name=e.name,
    email=NULLIF(trim(e.email),''),
    fixed_salary=e.default_salary,
    is_active=(e.status='active' AND e.role='manager'),
    updated_at=NOW()
FROM employees e WHERE m.employee_id=e.id;

CREATE UNIQUE INDEX IF NOT EXISTS idx_managers_employee_id ON managers(employee_id);

CREATE OR REPLACE FUNCTION sync_employee_manager_profile()
RETURNS TRIGGER AS $sync_employee_manager_profile$
BEGIN
  IF NEW.role = 'manager' THEN
    INSERT INTO managers (user_id,employee_id,name,email,fixed_salary,commission_percent_default,is_active)
    VALUES (NEW.user_id,NEW.id,NEW.name,NULLIF(trim(NEW.email),''),NEW.default_salary,0,NEW.status='active')
    ON CONFLICT (employee_id) DO UPDATE SET
      name=EXCLUDED.name,
      email=EXCLUDED.email,
      fixed_salary=EXCLUDED.fixed_salary,
      is_active=EXCLUDED.is_active,
      updated_at=NOW();
  ELSE
    UPDATE managers SET is_active=FALSE,updated_at=NOW() WHERE employee_id=NEW.id;
  END IF;
  RETURN NEW;
END;
$sync_employee_manager_profile$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_sync_employee_manager_profile ON employees;
CREATE TRIGGER trigger_sync_employee_manager_profile
AFTER INSERT OR UPDATE OF name,email,role,default_salary,status ON employees
FOR EACH ROW EXECUTE FUNCTION sync_employee_manager_profile();
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("ensure workforce schema: %w", err)
	}
	return nil
}
