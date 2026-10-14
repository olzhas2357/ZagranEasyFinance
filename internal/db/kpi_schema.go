package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EnsureKPISchema creates employee tasks (with deadlines and KPI bonuses)
// and manual director bonuses used to motivate staff.
func EnsureKPISchema(ctx context.Context, pool *pgxpool.Pool) error {
	const schema = `
CREATE TABLE IF NOT EXISTS employee_tasks (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    employee_id INT NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    deadline TIMESTAMPTZ NOT NULL,
    bonus_amount NUMERIC(14,2) NOT NULL DEFAULT 0 CHECK (bonus_amount >= 0),
    status VARCHAR(20) NOT NULL DEFAULT 'todo' CHECK (status IN ('todo','in_progress','review','done')),
    submitted_at TIMESTAMPTZ,
    accepted_at TIMESTAMPTZ,
    on_time BOOLEAN,
    bonus_awarded NUMERIC(14,2) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_employee_tasks_employee ON employee_tasks(user_id, employee_id, status);
CREATE INDEX IF NOT EXISTS idx_employee_tasks_deadline ON employee_tasks(user_id, deadline);

CREATE TABLE IF NOT EXISTS employee_bonuses (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    employee_id INT NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    month DATE NOT NULL,
    amount NUMERIC(14,2) NOT NULL CHECK (amount > 0),
    reason VARCHAR(300) NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_employee_bonuses_employee_month ON employee_bonuses(user_id, employee_id, month);
`
	_, err := pool.Exec(ctx, schema)
	return err
}
