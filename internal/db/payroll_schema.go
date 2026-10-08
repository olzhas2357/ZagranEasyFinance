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
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS pension_rate NUMERIC(6,4) NOT NULL DEFAULT 10;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS pension_contribution NUMERIC(15,2) NOT NULL DEFAULT 0;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS income_tax_rate NUMERIC(6,4) NOT NULL DEFAULT 10;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS income_tax NUMERIC(15,2) NOT NULL DEFAULT 0;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS medical_rate NUMERIC(6,4) NOT NULL DEFAULT 2;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS medical_contribution NUMERIC(15,2) NOT NULL DEFAULT 0;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS statutory_deductions NUMERIC(15,2) NOT NULL DEFAULT 0;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS social_rate NUMERIC(6,4) NOT NULL DEFAULT 5;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS social_contribution NUMERIC(15,2) NOT NULL DEFAULT 0;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS net_salary NUMERIC(15,2) NOT NULL DEFAULT 0;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS employer_cost NUMERIC(15,2) NOT NULL DEFAULT 0;
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS calculation_country_code CHAR(2) NOT NULL DEFAULT 'KZ';
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS currency_code CHAR(3) NOT NULL DEFAULT 'KZT';
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS deduction_policy_version VARCHAR(40) NOT NULL DEFAULT 'KZ-2025';
ALTER TABLE salaries ADD COLUMN IF NOT EXISTS social_transaction_id INT REFERENCES transactions(id) ON DELETE SET NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_salaries_payment_transaction
  ON salaries(payment_transaction_id) WHERE payment_transaction_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_salaries_social_transaction
  ON salaries(social_transaction_id) WHERE social_transaction_id IS NOT NULL;

UPDATE salaries s SET
	  pension_rate=10,
	  income_tax_rate=10,
	  medical_rate=2,
	  social_rate=CASE WHEN EXTRACT(YEAR FROM month)>=2025 THEN 5 ELSE 3.5 END,
	  pension_contribution=ROUND(GREATEST(total_salary,0)*0.10,2),
	  income_tax=ROUND(GREATEST(total_salary,0)*0.10,2),
	  medical_contribution=ROUND(GREATEST(total_salary,0)*0.02,2),
	  statutory_deductions=ROUND(GREATEST(total_salary,0)*0.10,2)+ROUND(GREATEST(total_salary,0)*0.10,2)+ROUND(GREATEST(total_salary,0)*0.02,2),
	  social_contribution=ROUND(LEAST(GREATEST(total_salary-ROUND(GREATEST(total_salary,0)*0.10,2),85000),595000)*(CASE WHEN EXTRACT(YEAR FROM month)>=2025 THEN 0.05 ELSE 0.035 END),2),
	  net_salary=total_salary-(ROUND(GREATEST(total_salary,0)*0.10,2)+ROUND(GREATEST(total_salary,0)*0.10,2)+ROUND(GREATEST(total_salary,0)*0.02,2)),
		  employer_cost=total_salary+ROUND(LEAST(GREATEST(total_salary-ROUND(GREATEST(total_salary,0)*0.10,2),85000),595000)*(CASE WHEN EXTRACT(YEAR FROM month)>=2025 THEN 0.05 ELSE 0.035 END),2),
		  calculation_country_code='KZ',currency_code='KZT',deduction_policy_version='KZ-2025'
FROM users u JOIN companies c ON c.id=u.company_id
WHERE s.user_id=u.id AND c.country_code='KZ' AND s.total_salary>0;

UPDATE salaries s SET pension_rate=0,pension_contribution=0,income_tax_rate=0,income_tax=0,
  medical_rate=0,medical_contribution=0,statutory_deductions=0,social_rate=0,social_contribution=0,
  net_salary=s.total_salary,employer_cost=s.total_salary,calculation_country_code='KG',currency_code='KGS',
  deduction_policy_version='KG-NOT-CONFIGURED'
FROM users u JOIN companies c ON c.id=u.company_id
WHERE s.user_id=u.id AND c.country_code='KG';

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

DO $social_backfill$
DECLARE salary_row RECORD; created_transaction_id INT;
BEGIN
  FOR salary_row IN SELECT s.id,s.user_id,s.social_contribution,s.month,e.name
    FROM salaries s JOIN employees e ON e.id=s.employee_id
    WHERE s.status='paid' AND s.social_transaction_id IS NULL AND s.social_contribution>0
  LOOP
    INSERT INTO transactions(user_id,amount,type,category,description,date,source)
    VALUES(salary_row.user_id,salary_row.social_contribution,'expense','Социальные отчисления',
      'Социальные отчисления за ' || salary_row.name || ' за ' || to_char(salary_row.month,'MM.YYYY'),
      (salary_row.month+INTERVAL '1 month - 1 day')::date,'manual') RETURNING id INTO created_transaction_id;
    UPDATE salaries SET social_transaction_id=created_transaction_id,updated_at=NOW() WHERE id=salary_row.id;
  END LOOP;
END $social_backfill$;
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("ensure payroll schema: %w", err)
	}
	return nil
}
