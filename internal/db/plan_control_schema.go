package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EnsurePlanControlSchema creates the tables required by the plan-control API.
// The statements are idempotent so a restart does not damage existing data.
func EnsurePlanControlSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const schema = `
CREATE TABLE IF NOT EXISTS plans (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    month DATE NOT NULL,
    type VARCHAR(20) NOT NULL CHECK (type IN ('income', 'expense')),
    category VARCHAR(255) NOT NULL,
    planned_amount NUMERIC(12, 2) NOT NULL CHECK (planned_amount > 0),
    actual_amount NUMERIC(12, 2) NOT NULL DEFAULT 0 CHECK (actual_amount >= 0),
    comments TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX IF NOT EXISTS idx_plans_user_month ON plans(user_id, month);
CREATE INDEX IF NOT EXISTS idx_plans_user_type ON plans(user_id, type);

CREATE TABLE IF NOT EXISTS month_closures (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    month CHAR(7) NOT NULL CHECK (month ~ '^[0-9]{4}-(0[1-9]|1[0-2])$'),
    year INTEGER NOT NULL CHECK (year BETWEEN 2000 AND 2200),
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'pending', 'closed')),
    total_income NUMERIC(15, 2) NOT NULL DEFAULT 0,
    total_expense NUMERIC(15, 2) NOT NULL DEFAULT 0,
    net_result NUMERIC(15, 2) NOT NULL DEFAULT 0,
    closed_by INTEGER REFERENCES users(id) ON DELETE SET NULL,
    closed_at TIMESTAMPTZ,
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, month)
);
CREATE INDEX IF NOT EXISTS idx_month_closures_user_year ON month_closures(user_id, year);
CREATE INDEX IF NOT EXISTS idx_month_closures_user_status ON month_closures(user_id, status);
`

	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("ensure plan-control schema: %w", err)
	}
	return nil
}
