package monthclosure

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines the interface for month closure data operations
type Repository interface {
	CreateMonthClosure(ctx context.Context, userID int, req *CreateMonthClosureRequest) (*MonthClosure, error)
	GetMonthClosureByID(ctx context.Context, id int, userID int) (*MonthClosure, error)
	GetMonthClosures(ctx context.Context, userID int, filter *MonthClosureFilter) ([]*MonthClosure, error)
	UpdateMonthClosure(ctx context.Context, id int, userID int, req *UpdateMonthClosureRequest) (*MonthClosure, error)
	DeleteMonthClosure(ctx context.Context, id int, userID int) error
	CloseMonth(ctx context.Context, id int, userID int, notes string, totalIncome, totalExpense float64) (*MonthClosure, error)
	GetClosedMonths(ctx context.Context, userID int, year *int) ([]*MonthClosure, error)
	IsMonthClosed(ctx context.Context, userID int, month time.Time) (bool, error)
	GetTransactionTotals(ctx context.Context, userID int, month time.Time) (float64, float64, error)
	GetPayrollReadiness(ctx context.Context, userID int, month time.Time) (int, int, error)
}

func (r *repository) GetTransactionTotals(ctx context.Context, userID int, month time.Time) (float64, float64, error) {
	var income, expense float64
	err := r.db.QueryRow(ctx, `SELECT
		COALESCE(SUM(amount) FILTER (WHERE type='income'),0),
		COALESCE(SUM(amount) FILTER (WHERE type='expense'),0)
		FROM transactions WHERE user_id=$1 AND date >= $2::date AND date < ($2::date + INTERVAL '1 month')`,
		userID, month).Scan(&income, &expense)
	return income, expense, err
}

// GetPayrollReadiness reports active employees without a salary and salaries
// that have not yet reached the paid status for the selected month.
func (r *repository) GetPayrollReadiness(ctx context.Context, userID int, month time.Time) (int, int, error) {
	var missing, unpaid int
	err := r.db.QueryRow(ctx, `SELECT
		COUNT(*) FILTER (WHERE s.id IS NULL),
		COUNT(*) FILTER (WHERE s.id IS NOT NULL AND s.status <> 'paid')
		FROM employees e
		LEFT JOIN salaries s ON s.employee_id=e.id AND s.user_id=e.user_id AND s.month=$2::date
		WHERE e.user_id=$1 AND e.status='active'
		  AND (e.hire_date IS NULL OR e.hire_date < ($2::date + INTERVAL '1 month'))`, userID, month).Scan(&missing, &unpaid)
	return missing, unpaid, err
}

// repository implements Repository
type repository struct {
	db *pgxpool.Pool
}

// NewRepository creates a new month closure repository
func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

// CreateMonthClosure creates a new month closure record
func (r *repository) CreateMonthClosure(ctx context.Context, userID int, req *CreateMonthClosureRequest) (*MonthClosure, error) {
	mc := &MonthClosure{
		UserID:   userID,
		Month:    req.Month,
		Year:     req.Year,
		Status:   string(StatusDraft),
		Notes:    req.Notes,
		ClosedBy: 0,
	}

	query := `
		INSERT INTO month_closures (user_id, month, year, status, total_income, total_expense, net_result, closed_by, closed_at, notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		mc.UserID, mc.Month, mc.Year, mc.Status, 0.0, 0.0, 0.0, nil, nil, mc.Notes,
	).Scan(&mc.ID, &mc.CreatedAt, &mc.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create month closure: %w", err)
	}

	return mc, nil
}

// GetMonthClosureByID retrieves a month closure by ID
func (r *repository) GetMonthClosureByID(ctx context.Context, id int, userID int) (*MonthClosure, error) {
	query := `
		SELECT id, user_id, month, year, status, total_income, total_expense, net_result, closed_by, closed_at, notes, created_at, updated_at
		FROM month_closures
		WHERE id = $1 AND user_id = $2
	`

	mc := &MonthClosure{}
	var closedBy sql.NullInt64
	var closedAt sql.NullTime

	err := r.db.QueryRow(ctx, query, id, userID).Scan(
		&mc.ID, &mc.UserID, &mc.Month, &mc.Year, &mc.Status,
		&mc.TotalIncome, &mc.TotalExpense, &mc.NetResult,
		&closedBy, &closedAt, &mc.Notes, &mc.CreatedAt, &mc.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("month closure not found")
		}
		return nil, fmt.Errorf("failed to get month closure: %w", err)
	}

	if closedBy.Valid {
		mc.ClosedBy = int(closedBy.Int64)
	}
	if closedAt.Valid {
		mc.ClosedAt = &closedAt.Time
	}

	return mc, nil
}

// GetMonthClosures retrieves month closures with optional filtering
func (r *repository) GetMonthClosures(ctx context.Context, userID int, filter *MonthClosureFilter) ([]*MonthClosure, error) {
	if filter == nil {
		filter = &MonthClosureFilter{Limit: 100, Offset: 0}
	}

	query := `
		SELECT id, user_id, month, year, status, total_income, total_expense, net_result, closed_by, closed_at, notes, created_at, updated_at
		FROM month_closures
		WHERE user_id = $1
	`
	args := []interface{}{userID}
	paramCount := 2

	if filter.Year != nil {
		query += fmt.Sprintf(` AND year = $%d`, paramCount)
		args = append(args, *filter.Year)
		paramCount++
	}

	if filter.Status != nil {
		query += fmt.Sprintf(` AND status = $%d`, paramCount)
		args = append(args, *filter.Status)
		paramCount++
	}

	query += ` ORDER BY year DESC, month DESC`
	query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, paramCount, paramCount+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query month closures: %w", err)
	}
	defer rows.Close()

	var closures []*MonthClosure = make([]*MonthClosure, 0)

	for rows.Next() {
		mc := &MonthClosure{}
		var closedBy sql.NullInt64
		var closedAt sql.NullTime

		err := rows.Scan(
			&mc.ID, &mc.UserID, &mc.Month, &mc.Year, &mc.Status,
			&mc.TotalIncome, &mc.TotalExpense, &mc.NetResult,
			&closedBy, &closedAt, &mc.Notes, &mc.CreatedAt, &mc.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan month closure: %w", err)
		}

		if closedBy.Valid {
			mc.ClosedBy = int(closedBy.Int64)
		}
		if closedAt.Valid {
			mc.ClosedAt = &closedAt.Time
		}

		closures = append(closures, mc)
	}

	return closures, rows.Err()
}

// UpdateMonthClosure updates an existing month closure
func (r *repository) UpdateMonthClosure(ctx context.Context, id int, userID int, req *UpdateMonthClosureRequest) (*MonthClosure, error) {
	query := `UPDATE month_closures SET `
	args := []interface{}{}
	paramCount := 1

	if req.Notes != nil {
		query += fmt.Sprintf(`notes = $%d, `, paramCount)
		args = append(args, *req.Notes)
		paramCount++
	}

	if req.Status != nil {
		query += fmt.Sprintf(`status = $%d, `, paramCount)
		args = append(args, *req.Status)
		paramCount++
	}

	query += `updated_at = NOW() `
	query += fmt.Sprintf(`WHERE id = $%d AND user_id = $%d `, paramCount, paramCount+1)
	query += `RETURNING id, user_id, month, year, status, total_income, total_expense, net_result, closed_by, closed_at, notes, created_at, updated_at`

	args = append(args, id, userID)

	mc := &MonthClosure{}
	var closedBy sql.NullInt64
	var closedAt sql.NullTime

	err := r.db.QueryRow(ctx, query, args...).Scan(
		&mc.ID, &mc.UserID, &mc.Month, &mc.Year, &mc.Status,
		&mc.TotalIncome, &mc.TotalExpense, &mc.NetResult,
		&closedBy, &closedAt, &mc.Notes, &mc.CreatedAt, &mc.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("month closure not found")
		}
		return nil, fmt.Errorf("failed to update month closure: %w", err)
	}

	if closedBy.Valid {
		mc.ClosedBy = int(closedBy.Int64)
	}
	if closedAt.Valid {
		mc.ClosedAt = &closedAt.Time
	}

	return mc, nil
}

// DeleteMonthClosure deletes a month closure (only in draft status)
func (r *repository) DeleteMonthClosure(ctx context.Context, id int, userID int) error {
	query := `DELETE FROM month_closures WHERE id = $1 AND user_id = $2 AND status = $3`
	result, err := r.db.Exec(ctx, query, id, userID, StatusDraft)
	if err != nil {
		return fmt.Errorf("failed to delete month closure: %w", err)
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("month closure not found or cannot be deleted in current status")
	}

	return nil
}

// CloseMonth closes a month, storing computed income/expense totals, and sets its status to closed
func (r *repository) CloseMonth(ctx context.Context, id int, userID int, notes string, totalIncome, totalExpense float64) (*MonthClosure, error) {
	closedAt := time.Now()
	netResult := totalIncome - totalExpense
	query := `
		UPDATE month_closures
		SET status = $1, closed_by = $2, closed_at = $3, notes = $4,
		    total_income = $5, total_expense = $6, net_result = $7, updated_at = NOW()
		WHERE id = $8 AND user_id = $9
		RETURNING id, user_id, month, year, status, total_income, total_expense, net_result, closed_by, closed_at, notes, created_at, updated_at
	`

	mc := &MonthClosure{}
	var closedByVal sql.NullInt64
	var closedAtVal sql.NullTime

	err := r.db.QueryRow(ctx, query, StatusClosed, userID, closedAt, notes, totalIncome, totalExpense, netResult, id, userID).Scan(
		&mc.ID, &mc.UserID, &mc.Month, &mc.Year, &mc.Status,
		&mc.TotalIncome, &mc.TotalExpense, &mc.NetResult,
		&closedByVal, &closedAtVal, &mc.Notes, &mc.CreatedAt, &mc.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("month closure not found")
		}
		return nil, fmt.Errorf("failed to close month: %w", err)
	}

	if closedByVal.Valid {
		mc.ClosedBy = int(closedByVal.Int64)
	}
	if closedAtVal.Valid {
		mc.ClosedAt = &closedAtVal.Time
	}

	return mc, nil
}

// GetClosedMonths retrieves closed months for a user, optionally filtered by year
// IsMonthClosed reports whether the given month is closed for the user
func (r *repository) IsMonthClosed(ctx context.Context, userID int, month time.Time) (bool, error) {
	monthStr := month.Format("2006-01")

	var status string
	err := r.db.QueryRow(ctx,
		`SELECT status FROM month_closures WHERE user_id = $1 AND month = $2`,
		userID, monthStr,
	).Scan(&status)

	if err == pgx.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to check month closure status: %w", err)
	}

	return status == string(StatusClosed), nil
}

func (r *repository) GetClosedMonths(ctx context.Context, userID int, year *int) ([]*MonthClosure, error) {
	query := `
		SELECT id, user_id, month, year, status, total_income, total_expense, net_result, closed_by, closed_at, notes, created_at, updated_at
		FROM month_closures
		WHERE user_id = $1 AND status = $2
	`
	args := []interface{}{userID, StatusClosed}

	if year != nil {
		query += ` AND year = $3`
		args = append(args, *year)
	}

	query += ` ORDER BY year DESC, month DESC`

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query closed months: %w", err)
	}
	defer rows.Close()

	var closures []*MonthClosure
	for rows.Next() {
		mc := &MonthClosure{}
		var closedBy sql.NullInt64
		var closedAt sql.NullTime

		err := rows.Scan(
			&mc.ID, &mc.UserID, &mc.Month, &mc.Year, &mc.Status,
			&mc.TotalIncome, &mc.TotalExpense, &mc.NetResult,
			&closedBy, &closedAt, &mc.Notes, &mc.CreatedAt, &mc.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan month closure: %w", err)
		}

		if closedBy.Valid {
			mc.ClosedBy = int(closedBy.Int64)
		}
		if closedAt.Valid {
			mc.ClosedAt = &closedAt.Time
		}

		closures = append(closures, mc)
	}

	return closures, rows.Err()
}
