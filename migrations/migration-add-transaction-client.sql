-- Links an income transaction to the client who made the payment.
-- Existing transactions remain valid because client_id is optional.
ALTER TABLE transactions
ADD COLUMN IF NOT EXISTS client_id INT REFERENCES clients(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_transactions_user_client
ON transactions(user_id, client_id) WHERE client_id IS NOT NULL;
