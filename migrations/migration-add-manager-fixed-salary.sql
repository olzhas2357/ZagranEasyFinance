-- Adds a fixed base salary per manager, used together with commission_percent_default
-- to compute a manager's total monthly salary (fixed + percent of paid clients).
ALTER TABLE managers
  ADD COLUMN IF NOT EXISTS fixed_salary NUMERIC(12,2) NOT NULL DEFAULT 0
    CHECK (fixed_salary >= 0);
