package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EnsureTransactionClientSchema links income operations to a client without
// changing or deleting existing transactions.
func EnsureTransactionClientSchema(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		ALTER TABLE transactions
		ADD COLUMN IF NOT EXISTS client_id INT REFERENCES clients(id) ON DELETE SET NULL;
		CREATE INDEX IF NOT EXISTS idx_transactions_user_client
		ON transactions(user_id, client_id) WHERE client_id IS NOT NULL;
	`)
	return err
}
