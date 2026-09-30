package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func EnsurePaymentScheduleSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const schema = `
CREATE TABLE IF NOT EXISTS payment_installments (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    client_id INT NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    amount NUMERIC(15,2) NOT NULL CHECK (amount > 0),
    paid_amount NUMERIC(15,2) NOT NULL DEFAULT 0 CHECK (paid_amount >= 0),
    due_date DATE NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'planned' CHECK (status IN ('planned', 'partial', 'paid', 'cancelled')),
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_payment_installments_user_due ON payment_installments(user_id, due_date);
CREATE INDEX IF NOT EXISTS idx_payment_installments_client ON payment_installments(client_id, due_date);

CREATE TABLE IF NOT EXISTS client_payments (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    client_id INT NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    installment_id INT NOT NULL REFERENCES payment_installments(id) ON DELETE RESTRICT,
    transaction_id INT NOT NULL UNIQUE REFERENCES transactions(id) ON DELETE RESTRICT,
    amount NUMERIC(15,2) NOT NULL CHECK (amount > 0),
    paid_at DATE NOT NULL,
    receipt_file_name TEXT NOT NULL,
    receipt_file_path TEXT NOT NULL,
    receipt_file_size BIGINT NOT NULL CHECK (receipt_file_size > 0),
    receipt_mime_type VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_client_payments_installment ON client_payments(installment_id, paid_at);
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("ensure payment schedule schema: %w", err)
	}
	return nil
}
