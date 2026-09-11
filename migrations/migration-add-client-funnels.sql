-- Adds two independent client funnels while preserving the legacy status field.
ALTER TABLE clients ADD COLUMN IF NOT EXISTS funnel VARCHAR(20) NOT NULL DEFAULT 'sales';
ALTER TABLE clients ADD COLUMN IF NOT EXISTS stage_id INTEGER NOT NULL DEFAULT 1;

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'clients_funnel_check') THEN
    ALTER TABLE clients ADD CONSTRAINT clients_funnel_check CHECK (funnel IN ('sales', 'support'));
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'clients_stage_id_check') THEN
    ALTER TABLE clients ADD CONSTRAINT clients_stage_id_check CHECK (stage_id BETWEEN 1 AND 6);
  END IF;
END $$;

UPDATE clients
SET stage_id = CASE status
  WHEN 'lead' THEN 1
  WHEN 'in_progress' THEN 3
  WHEN 'completed' THEN 5
  ELSE 1
END
WHERE funnel = 'sales';

CREATE INDEX IF NOT EXISTS idx_clients_user_funnel_stage ON clients(user_id, funnel, stage_id);

CREATE TABLE IF NOT EXISTS clients_stage_history (
  id SERIAL PRIMARY KEY,
  client_id INT NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
  from_funnel VARCHAR(20),
  from_stage INTEGER,
  to_funnel VARCHAR(20) NOT NULL,
  to_stage INTEGER NOT NULL,
  changed_by INT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  changed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_clients_stage_history_client ON clients_stage_history(client_id, changed_at DESC);
