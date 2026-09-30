-- Payment receipt attached to a client (one current receipt per client).
CREATE TABLE IF NOT EXISTS client_receipts (
  id SERIAL PRIMARY KEY,
  client_id INT NOT NULL UNIQUE REFERENCES clients(id) ON DELETE CASCADE,
  user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  file_name TEXT NOT NULL,
  file_path TEXT NOT NULL,
  file_size BIGINT NOT NULL CHECK (file_size > 0),
  mime_type VARCHAR(100) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_client_receipts_user ON client_receipts(user_id);

-- Guarantees that completing the same deal cannot create duplicate office income.
CREATE TABLE IF NOT EXISTS client_completion_incomes (
  client_id INT PRIMARY KEY REFERENCES clients(id) ON DELETE CASCADE,
  transaction_id INT NOT NULL UNIQUE REFERENCES transactions(id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
