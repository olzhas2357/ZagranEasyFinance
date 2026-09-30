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
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("ensure client receipt schema: %w", err)
	}
	return nil
}
