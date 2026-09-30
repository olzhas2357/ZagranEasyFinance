package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EnsureClientReceiptSchema adds storage metadata for payment receipts and an
// idempotency link for the income operation created when a deal is completed.
func EnsureClientReceiptSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const schema = `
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

CREATE TABLE IF NOT EXISTS client_completion_incomes (
    client_id INT PRIMARY KEY REFERENCES clients(id) ON DELETE CASCADE,
    transaction_id INT NOT NULL UNIQUE REFERENCES transactions(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

UPDATE transactions t
SET amount=c.initial_deposit,
    type='income',
    category='Первоначальная оплата клиента',
    description='Первоначальная оплата от клиента ' || c.name,
    date=COALESCE(c.initial_deposit_date,c.created_at::date),
    client_id=c.id
FROM client_completion_incomes ci JOIN clients c ON c.id=ci.client_id
WHERE t.id=ci.transaction_id AND c.initial_deposit > 0;

WITH created AS (
  INSERT INTO transactions (user_id,amount,type,category,description,date,source,client_id)
  SELECT c.user_id,c.initial_deposit,'income','Первоначальная оплата клиента',
         'Первоначальная оплата от клиента ' || c.name,
         COALESCE(c.initial_deposit_date,c.created_at::date),'manual',c.id
  FROM clients c
  WHERE c.initial_deposit > 0
    AND NOT EXISTS (SELECT 1 FROM client_completion_incomes ci WHERE ci.client_id=c.id)
  RETURNING id,client_id
)
INSERT INTO client_completion_incomes (client_id,transaction_id)
SELECT client_id,id FROM created
ON CONFLICT (client_id) DO NOTHING;
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("ensure client receipt schema: %w", err)
	}
	return nil
}
