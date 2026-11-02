package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EnsureWorkNormSchema stores the monthly working-hour plan. The plan is entered
// manually per month, so no values are seeded.
func EnsureWorkNormSchema(ctx context.Context, pool *pgxpool.Pool) error {
	const schema = `
CREATE TABLE IF NOT EXISTS work_norm_months(
  year SMALLINT NOT NULL,
  month SMALLINT NOT NULL CHECK(month BETWEEN 1 AND 12),
  working_days SMALLINT NOT NULL CHECK(working_days >= 0),
  norm_hours NUMERIC(8,2) NOT NULL CHECK(norm_hours >= 0),
  PRIMARY KEY(year,month)
);
`
	if _, err := pool.Exec(ctx, schema); err != nil {
		return fmt.Errorf("ensure work norm schema: %w", err)
	}
	return nil
}
