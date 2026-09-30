package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func EnsureManagerNotificationSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const schema = `
ALTER TABLE managers ADD COLUMN IF NOT EXISTS login_user_id INT REFERENCES users(id) ON DELETE SET NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_managers_login_user ON managers(login_user_id) WHERE login_user_id IS NOT NULL;

UPDATE managers m
SET login_user_id = u.id
FROM users u, companies c
WHERE c.owner_user_id = m.user_id
  AND u.company_id = c.id
  AND u.role = 'manager'
  AND u.email IS NOT NULL AND m.email IS NOT NULL
  AND lower(u.email) = lower(m.email)
  AND m.login_user_id IS NULL;

CREATE TABLE IF NOT EXISTS manager_notifications (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    manager_id INT NOT NULL REFERENCES managers(id) ON DELETE CASCADE,
    client_id INT NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    payment_id INT REFERENCES client_payments(id) ON DELETE CASCADE,
    kind VARCHAR(30) NOT NULL CHECK (kind IN ('initial_deposit','installment_payment')),
    event_key VARCHAR(80) NOT NULL,
    amount NUMERIC(15,2) NOT NULL CHECK (amount > 0),
    occurred_at DATE NOT NULL,
    read_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(manager_id, client_id, kind, event_key)
);
CREATE INDEX IF NOT EXISTS idx_manager_notifications_manager ON manager_notifications(user_id, manager_id, created_at DESC);

DO $backfill$
BEGIN
  INSERT INTO manager_notifications (user_id, manager_id, client_id, kind, event_key, amount, occurred_at)
  SELECT c.user_id, c.responsible_manager_id, c.id, 'initial_deposit', 'initial', c.initial_deposit,
         COALESCE(c.initial_deposit_date, c.created_at::date)
  FROM clients c
  WHERE c.responsible_manager_id IS NOT NULL AND c.initial_deposit > 0
  ON CONFLICT (manager_id, client_id, kind, event_key) DO UPDATE SET
    amount=EXCLUDED.amount, occurred_at=EXCLUDED.occurred_at;
END
$backfill$;
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("ensure manager notification schema: %w", err)
	}
	return nil
}
