package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func EnsurePayrollSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const schema = `
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS payment_transaction_id INT REFERENCES transactions(id) ON DELETE SET NULL;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS paid_at TIMESTAMPTZ;
CREATE UNIQUE INDEX IF NOT EXISTS idx_salaries_payment_transaction
  ON salaries(payment_transaction_id) WHERE payment_transaction_id IS NOT NULL;

DO $payroll_backfill$
DECLARE salary_row RECORD; created_transaction_id INT;
BEGIN
  FOR salary_row IN
    SELECT s.id,s.user_id,s.total_salary,s.month,e.name
    FROM salaries s JOIN employees e ON e.id=s.employee_id
    WHERE s.status='paid' AND s.payment_transaction_id IS NULL
  LOOP
    INSERT INTO transactions(user_id,amount,type,category,description,date,source)
    VALUES(salary_row.user_id,salary_row.total_salary,'expense','Зарплата',
           'Зарплата ' || salary_row.name || ' за ' || to_char(salary_row.month,'MM.YYYY'),
           (salary_row.month + INTERVAL '1 month - 1 day')::date,'manual')
    RETURNING id INTO created_transaction_id;
    UPDATE salaries SET payment_transaction_id=created_transaction_id,
      paid_at=COALESCE(paid_at,updated_at),updated_at=NOW() WHERE id=salary_row.id;
  END LOOP;
END $payroll_backfill$;
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("ensure payroll schema: %w", err)
	}
	return nil
}
