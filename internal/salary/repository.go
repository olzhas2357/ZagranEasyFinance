package salary

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines the data access layer for salaries
type Repository interface {
	CreateSalary(ctx context.Context, userID int, s *Salary) (*Salary, error)
	GetSalaryByID(ctx context.Context, id int, userID int) (*Salary, error)
	GetSalaries(ctx context.Context, userID int, filter *SalaryFilter) ([]*Salary, error)
	DeleteSalary(ctx context.Context, id int, userID int) error
	GetSalariesByMonth(ctx context.Context, userID int, month time.Time) ([]*Salary, error)
	GetSalariesByStatus(ctx context.Context, userID int, status SalaryStatus) ([]*Salary, error)
	UpdateSalaryStatus(ctx context.Context, id int, userID int, status SalaryStatus) (*Salary, error)
	UpsertSalary(ctx context.Context, userID int, s *Salary) (*Salary, error)
}

// repository implements Repository
type repository struct {
	db *pgxpool.Pool
}

// NewRepository creates a new salary repository
func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

const salaryColumns = `id, user_id, employee_id, month, base_salary, client_payments,
	       bonus, deductions, total_salary, status, created_at, updated_at`

func scanSalary(row pgx.Row) (*Salary, error) {
	s := &Salary{}
	err := row.Scan(
		&s.ID, &s.UserID, &s.EmployeeID, &s.Month, &s.BaseSalary,
		&s.ClientPayments, &s.Bonus, &s.Deductions, &s.TotalSalary,
		&s.Status, &s.CreatedAt, &s.UpdatedAt,
	)
	return s, err
}

// CreateSalary creates a new salary record
func (r *repository) CreateSalary(ctx context.Context, userID int, s *Salary) (*Salary, error) {
	s.UserID = userID
	s.CreatedAt = time.Now()
	s.UpdatedAt = time.Now()

	query := `
		INSERT INTO salaries (user_id, employee_id, month, base_salary, client_payments,
		                      bonus, deductions, total_salary, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`

	err := r.db.QueryRow(ctx, query,
		s.UserID, s.EmployeeID, s.Month, s.BaseSalary, s.ClientPayments,
		s.Bonus, s.Deductions, s.TotalSalary, s.Status, s.CreatedAt, s.UpdatedAt,
	).Scan(&s.ID)

	if err != nil {
		return nil, fmt.Errorf("failed to create salary: %w", err)
	}

	return s, nil
}

// UpsertSalary creates or updates a salary record for (user_id, employee_id, month)
func (r *repository) UpsertSalary(ctx context.Context, userID int, s *Salary) (*Salary, error) {
	s.UserID = userID
	now := time.Now()
	s.UpdatedAt = now

	query := `
		INSERT INTO salaries (user_id, employee_id, month, base_salary, client_payments,
		                      bonus, deductions, total_salary, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10)
		ON CONFLICT (user_id, employee_id, month)
		DO UPDATE SET
			base_salary = EXCLUDED.base_salary,
			client_payments = EXCLUDED.client_payments,
			bonus = EXCLUDED.bonus,
			deductions = EXCLUDED.deductions,
			total_salary = EXCLUDED.total_salary,
			updated_at = EXCLUDED.updated_at
		RETURNING ` + salaryColumns

	row := r.db.QueryRow(ctx, query,
		s.UserID, s.EmployeeID, s.Month, s.BaseSalary, s.ClientPayments,
		s.Bonus, s.Deductions, s.TotalSalary, s.Status, now,
	)

	result, err := scanSalary(row)
	if err != nil {
		return nil, fmt.Errorf("failed to upsert salary: %w", err)
	}

	return result, nil
}

// GetSalaryByID retrieves a salary record by ID
func (r *repository) GetSalaryByID(ctx context.Context, id int, userID int) (*Salary, error) {
	query := `SELECT ` + salaryColumns + ` FROM salaries WHERE id = $1 AND user_id = $2`

	s, err := scanSalary(r.db.QueryRow(ctx, query, id, userID))
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("salary not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get salary: %w", err)
	}

	return s, nil
}

// GetSalaries retrieves salary records with filters
func (r *repository) GetSalaries(ctx context.Context, userID int, filter *SalaryFilter) ([]*Salary, error) {
	if filter == nil {
		filter = &SalaryFilter{Limit: 100, Offset: 0}
	}

	query := `SELECT ` + salaryColumns + ` FROM salaries WHERE user_id = $1`
	args := []interface{}{userID}
	argCount := 2

	if filter.Month != nil {
		query += fmt.Sprintf(" AND month = $%d", argCount)
		args = append(args, *filter.Month)
		argCount++
	}
	if filter.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, filter.Status)
		argCount++
	}
	if filter.EmployeeID != 0 {
		query += fmt.Sprintf(" AND employee_id = $%d", argCount)
		args = append(args, filter.EmployeeID)
		argCount++
	}

	query += fmt.Sprintf(" ORDER BY month DESC, created_at DESC LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get salaries: %w", err)
	}
	defer rows.Close()

	var salaries []*Salary
	for rows.Next() {
		s, err := scanSalary(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan salary: %w", err)
		}
		salaries = append(salaries, s)
	}

	return salaries, rows.Err()
}

// DeleteSalary deletes a salary record
func (r *repository) DeleteSalary(ctx context.Context, id int, userID int) error {
	result, err := r.db.Exec(ctx, "DELETE FROM salaries WHERE id = $1 AND user_id = $2", id, userID)
	if err != nil {
		return fmt.Errorf("failed to delete salary: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("salary not found")
	}

	return nil
}

// GetSalariesByMonth retrieves salary records for a given month
func (r *repository) GetSalariesByMonth(ctx context.Context, userID int, month time.Time) ([]*Salary, error) {
	query := `SELECT ` + salaryColumns + ` FROM salaries WHERE user_id = $1 AND month = $2 ORDER BY created_at DESC`

	rows, err := r.db.Query(ctx, query, userID, month)
	if err != nil {
		return nil, fmt.Errorf("failed to get salaries by month: %w", err)
	}
	defer rows.Close()

	var salaries []*Salary
	for rows.Next() {
		s, err := scanSalary(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan salary: %w", err)
		}
		salaries = append(salaries, s)
	}

	return salaries, rows.Err()
}

// GetSalariesByStatus retrieves salary records filtered by status
func (r *repository) GetSalariesByStatus(ctx context.Context, userID int, status SalaryStatus) ([]*Salary, error) {
	query := `SELECT ` + salaryColumns + ` FROM salaries WHERE user_id = $1 AND status = $2 ORDER BY month DESC, created_at DESC`

	rows, err := r.db.Query(ctx, query, userID, status)
	if err != nil {
		return nil, fmt.Errorf("failed to get salaries by status: %w", err)
	}
	defer rows.Close()

	var salaries []*Salary
	for rows.Next() {
		s, err := scanSalary(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan salary: %w", err)
		}
		salaries = append(salaries, s)
	}

	return salaries, rows.Err()
}

// UpdateSalaryStatus updates only the status of a salary record
func (r *repository) UpdateSalaryStatus(ctx context.Context, id int, userID int, status SalaryStatus) (*Salary, error) {
	query := `
		UPDATE salaries
		SET status = $3, updated_at = $4
		WHERE id = $1 AND user_id = $2
		RETURNING ` + salaryColumns

	s, err := scanSalary(r.db.QueryRow(ctx, query, id, userID, status, time.Now()))
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("salary not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to update salary status: %w", err)
	}

	return s, nil
}
