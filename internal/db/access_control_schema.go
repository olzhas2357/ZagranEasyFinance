package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EnsureAccessControlSchema upgrades older single-user installations in place.
// Every existing user becomes the owner of their own company; users created later
// by an administrator share the owner's data scope.
func EnsureAccessControlSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const schema = `
CREATE TABLE IF NOT EXISTS companies (
    id SERIAL PRIMARY KEY,
    name VARCHAR(180) NOT NULL,
    owner_user_id INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE users ADD COLUMN IF NOT EXISTS company_id INT REFERENCES companies(id) ON DELETE RESTRICT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS role VARCHAR(40) NOT NULL DEFAULT 'owner';
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT TRUE;

DO $$
DECLARE
    account RECORD;
    new_company_id INT;
BEGIN
    FOR account IN SELECT id, first_name, last_name FROM users WHERE company_id IS NULL LOOP
        INSERT INTO companies (name, owner_user_id)
        VALUES (trim(account.first_name || ' ' || account.last_name), account.id)
        RETURNING id INTO new_company_id;

        UPDATE users
        SET company_id = new_company_id, role = 'owner', is_active = TRUE
        WHERE id = account.id;
    END LOOP;
END $$;

CREATE INDEX IF NOT EXISTS idx_users_company_id ON users(company_id);
CREATE INDEX IF NOT EXISTS idx_users_company_active ON users(company_id, is_active);
`
	_, err := pool.Exec(ctx, schema)
	return err
}
