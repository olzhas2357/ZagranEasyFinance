package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EnsureTransactionClientSchema links income operations to a client without
// changing or deleting existing transactions. The runtime upgrade deliberately
// avoids adding the foreign key here: some older production databases were
// created before the clients migration, and a missing/restricted clients table
// must not prevent the entire API from starting. Company ownership is enforced
// by the transaction service before every write.
func EnsureTransactionClientSchema(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `
		ALTER TABLE transactions
		ADD COLUMN IF NOT EXISTS client_id INT;
		CREATE INDEX IF NOT EXISTS idx_transactions_user_client
		ON transactions(user_id, client_id) WHERE client_id IS NOT NULL;
	`)
	return err
}
