-- Manager accounts and immutable commission accrual history.
-- Apply after the clients and transactions migrations.

CREATE TABLE IF NOT EXISTS managers (
  id SERIAL PRIMARY KEY,
  user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name VARCHAR(255) NOT NULL,
  email VARCHAR(255),
  phone VARCHAR(50),
  commission_percent_default NUMERIC(5,2) NOT NULL DEFAULT 0
    CHECK (commission_percent_default >= 0 AND commission_percent_default <= 100),
  is_active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  UNIQUE (user_id, email)
);

ALTER TABLE clients
  ADD COLUMN IF NOT EXISTS responsible_manager_id INT,
  ADD COLUMN IF NOT EXISTS commission_percent NUMERIC(5,2)
    CHECK (commission_percent IS NULL OR (commission_percent >= 0 AND commission_percent <= 100));

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'clients_responsible_manager_fk') THEN
    ALTER TABLE clients
      ADD CONSTRAINT clients_responsible_manager_fk
      FOREIGN KEY (responsible_manager_id) REFERENCES managers(id) ON DELETE SET NULL;
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_clients_responsible_manager
  ON clients(responsible_manager_id);

CREATE TABLE IF NOT EXISTS manager_commissions (
  id SERIAL PRIMARY KEY,
  client_id INT NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  manager_id INT NOT NULL REFERENCES managers(id) ON DELETE RESTRICT,
  payment_id INT REFERENCES transactions(id) ON DELETE SET NULL,
  amount NUMERIC(12,2) NOT NULL CHECK (amount >= 0),
  commission_percent NUMERIC(5,2) NOT NULL
    CHECK (commission_percent >= 0 AND commission_percent <= 100),
  commission_amount NUMERIC(12,2) NOT NULL CHECK (commission_amount >= 0),
  status VARCHAR(20) NOT NULL DEFAULT 'pending'
    CHECK (status IN ('pending', 'paid')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  paid_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_manager_commissions_manager
  ON manager_commissions(manager_id);
CREATE INDEX IF NOT EXISTS idx_manager_commissions_client
  ON manager_commissions(client_id);
CREATE INDEX IF NOT EXISTS idx_manager_commissions_payment
  ON manager_commissions(payment_id);