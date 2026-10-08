ALTER TABLE companies ADD COLUMN IF NOT EXISTS country_code CHAR(2) NOT NULL DEFAULT 'KZ';
ALTER TABLE companies ADD COLUMN IF NOT EXISTS base_currency_code CHAR(3) NOT NULL DEFAULT 'KZT';

DO $constraints$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname='companies_country_code_check') THEN
    ALTER TABLE companies ADD CONSTRAINT companies_country_code_check CHECK (country_code IN ('KZ','KG'));
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname='companies_base_currency_code_check') THEN
    ALTER TABLE companies ADD CONSTRAINT companies_base_currency_code_check
      CHECK ((country_code='KZ' AND base_currency_code='KZT') OR (country_code='KG' AND base_currency_code='KGS'));
  END IF;
END $constraints$;

CREATE TABLE IF NOT EXISTS exchange_rates (
  id BIGSERIAL PRIMARY KEY,
  rate_date DATE NOT NULL,
  base_currency_code CHAR(3) NOT NULL CHECK (base_currency_code IN ('KZT','KGS')),
  quote_currency_code CHAR(3) NOT NULL CHECK (quote_currency_code IN ('KZT','KGS','USD')),
  rate NUMERIC(20,10) NOT NULL CHECK (rate > 0),
  source VARCHAR(50) NOT NULL,
  source_nominal INTEGER NOT NULL DEFAULT 1 CHECK (source_nominal > 0),
  source_rate NUMERIC(20,10) CHECK (source_rate > 0),
  loaded_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CHECK (base_currency_code <> quote_currency_code),
  UNIQUE (rate_date,base_currency_code,quote_currency_code)
);
CREATE INDEX IF NOT EXISTS idx_exchange_rates_pair_date
  ON exchange_rates(base_currency_code,quote_currency_code,rate_date DESC);

ALTER TABLE transactions ADD COLUMN IF NOT EXISTS currency_code CHAR(3);
ALTER TABLE transactions ADD COLUMN IF NOT EXISTS base_currency_code CHAR(3);
ALTER TABLE transactions ADD COLUMN IF NOT EXISTS exchange_rate NUMERIC(20,10);
ALTER TABLE transactions ADD COLUMN IF NOT EXISTS exchange_rate_date DATE;
ALTER TABLE transactions ADD COLUMN IF NOT EXISTS exchange_rate_id BIGINT REFERENCES exchange_rates(id) ON DELETE RESTRICT;
ALTER TABLE transactions ADD COLUMN IF NOT EXISTS amount_base NUMERIC(19,2);
ALTER TABLE transactions ADD COLUMN IF NOT EXISTS rate_source VARCHAR(50);

UPDATE transactions SET
  currency_code=COALESCE(currency_code,'KZT'),
  base_currency_code=COALESCE(base_currency_code,'KZT'),
  exchange_rate=COALESCE(exchange_rate,1),
  exchange_rate_date=COALESCE(exchange_rate_date,date),
  amount_base=COALESCE(amount_base,ROUND(amount,2)),
  rate_source=COALESCE(rate_source,'migration');

CREATE OR REPLACE FUNCTION set_transaction_currency_snapshot()
RETURNS TRIGGER AS $$
DECLARE company_base CHAR(3);
BEGIN
  SELECT c.base_currency_code INTO company_base
  FROM users u JOIN companies c ON c.id=u.company_id WHERE u.id=NEW.user_id;
  company_base := COALESCE(company_base,'KZT');
  NEW.base_currency_code := COALESCE(NEW.base_currency_code,company_base);
  NEW.currency_code := COALESCE(NEW.currency_code,company_base);
  IF NEW.base_currency_code <> company_base THEN
    RAISE EXCEPTION 'transaction base currency must match company base currency';
  END IF;
  IF NEW.currency_code=NEW.base_currency_code THEN
    NEW.exchange_rate := 1;
    NEW.exchange_rate_id := NULL;
    NEW.rate_source := CASE WHEN NEW.rate_source IS NULL OR NEW.rate_source='migration' THEN 'base' ELSE NEW.rate_source END;
  ELSIF NEW.exchange_rate IS NULL OR NEW.exchange_rate <= 0 THEN
    RAISE EXCEPTION 'positive exchange rate is required for foreign currency transaction';
  END IF;
  NEW.exchange_rate_date := COALESCE(NEW.exchange_rate_date,NEW.date);
  NEW.amount_base := ROUND(NEW.amount*NEW.exchange_rate,2);
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS transaction_currency_snapshot_trigger ON transactions;
CREATE TRIGGER transaction_currency_snapshot_trigger
BEFORE INSERT OR UPDATE OF amount,currency_code,base_currency_code,exchange_rate,date
ON transactions FOR EACH ROW EXECUTE FUNCTION set_transaction_currency_snapshot();

ALTER TABLE transactions ALTER COLUMN currency_code SET NOT NULL;
ALTER TABLE transactions ALTER COLUMN base_currency_code SET NOT NULL;
ALTER TABLE transactions ALTER COLUMN exchange_rate SET NOT NULL;
ALTER TABLE transactions ALTER COLUMN exchange_rate_date SET NOT NULL;
ALTER TABLE transactions ALTER COLUMN amount_base SET NOT NULL;
ALTER TABLE transactions ALTER COLUMN rate_source SET NOT NULL;

DO $constraints$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname='transactions_currency_code_check') THEN
    ALTER TABLE transactions ADD CONSTRAINT transactions_currency_code_check CHECK (currency_code IN ('KZT','KGS','USD'));
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname='transactions_base_currency_code_check') THEN
    ALTER TABLE transactions ADD CONSTRAINT transactions_base_currency_code_check CHECK (base_currency_code IN ('KZT','KGS'));
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname='transactions_exchange_rate_check') THEN
    ALTER TABLE transactions ADD CONSTRAINT transactions_exchange_rate_check
      CHECK (exchange_rate > 0 AND (currency_code <> base_currency_code OR exchange_rate=1));
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname='transactions_amount_base_check') THEN
    ALTER TABLE transactions ADD CONSTRAINT transactions_amount_base_check CHECK (amount_base > 0);
  END IF;
END $constraints$;

CREATE INDEX IF NOT EXISTS idx_transactions_user_currency_date
  ON transactions(user_id,currency_code,date DESC);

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

UPDATE salaries s SET
  pension_rate=0,pension_contribution=0,income_tax_rate=0,income_tax=0,
  medical_rate=0,medical_contribution=0,statutory_deductions=0,
  social_rate=0,social_contribution=0,net_salary=s.total_salary,employer_cost=s.total_salary,
  calculation_country_code='KG',currency_code='KGS',deduction_policy_version='KG-NOT-CONFIGURED'
FROM users u JOIN companies c ON c.id=u.company_id
WHERE s.user_id=u.id AND c.country_code='KG';
