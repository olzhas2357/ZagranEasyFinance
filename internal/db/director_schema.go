package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EnsureDirectorSchema marks one managers row per account as the director's portfolio.
// Clients of dismissed managers are reassigned to it.
func EnsureDirectorSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const schema = `
ALTER TABLE managers ADD COLUMN IF NOT EXISTS is_director BOOLEAN NOT NULL DEFAULT FALSE;
CREATE UNIQUE INDEX IF NOT EXISTS managers_one_director_per_account ON managers(user_id) WHERE is_director;
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("ensure director schema: %w", err)
	}
	return nil
}
