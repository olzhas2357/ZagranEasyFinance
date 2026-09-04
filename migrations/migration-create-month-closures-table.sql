-- One accounting period per user and month.
CREATE TABLE IF NOT EXISTS month_closures (
  id SERIAL PRIMARY KEY,
  user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  month CHAR(7) NOT NULL CHECK (month ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
  year INT NOT NULL CHECK (year BETWEEN 2000 AND 2200),
  status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'pending', 'closed')),
  total_income NUMERIC(15,2) NOT NULL DEFAULT 0,
  total_expense NUMERIC(15,2) NOT NULL DEFAULT 0,
  net_result NUMERIC(15,2) NOT NULL DEFAULT 0,
  closed_by INT REFERENCES users(id) ON DELETE SET NULL,
  closed_at TIMESTAMPTZ,
  notes TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (user_id, month)
);

CREATE INDEX IF NOT EXISTS idx_month_closures_user_year ON month_closures(user_id, year DESC);
CREATE INDEX IF NOT EXISTS idx_month_closures_user_status ON month_closures(user_id, status);

CREATE OR REPLACE FUNCTION update_month_closures_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = CURRENT_TIMESTAMP;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trigger_month_closures_updated_at ON month_closures;
CREATE TRIGGER trigger_month_closures_updated_at
BEFORE UPDATE ON month_closures
FOR EACH ROW EXECUTE FUNCTION update_month_closures_updated_at();
