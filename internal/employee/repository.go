package employee

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines the data access layer for employees
type Repository interface {
	CreateEmployee(ctx context.Context, userID int, req *CreateEmployeeRequest) (*Employee, error)
	GetEmployeeByID(ctx context.Context, id int, userID int) (*Employee, error)
	GetEmployees(ctx context.Context, userID int, filter *EmployeeFilter) ([]*Employee, error)
	UpdateEmployee(ctx context.Context, id int, userID int, req *UpdateEmployeeRequest) (*Employee, error)
	DeleteEmployee(ctx context.Context, id int, userID int) error
	GetEmployeesByRole(ctx context.Context, userID int, role EmployeeRole) ([]*Employee, error)
	GetEmployeesByStatus(ctx context.Context, userID int, status EmployeeStatus) ([]*Employee, error)
}

// repository implements Repository
type repository struct {
	db *pgxpool.Pool
}

// NewRepository creates a new employee repository
func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

// CreateEmployee creates a new employee
func (r *repository) CreateEmployee(ctx context.Context, userID int, req *CreateEmployeeRequest) (*Employee, error) {
	employee := &Employee{
		UserID:        userID,
		Name:          req.Name,
		Email:         req.Email,
		Position:      req.Position,
		Role:          req.Role,
		HireDate:      req.HireDate,
		DefaultSalary: req.DefaultSalary,
		Status:        req.Status,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	query := `
		INSERT INTO employees (user_id, name, email, position, role, hire_date,
		                       default_salary, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id
	`

	err := r.db.QueryRow(ctx, query,
		employee.UserID, employee.Name, employee.Email, employee.Position,
		employee.Role, employee.HireDate, employee.DefaultSalary, employee.Status,
		employee.CreatedAt, employee.UpdatedAt,
	).Scan(&employee.ID)

	if err != nil {
		return nil, fmt.Errorf("failed to create employee: %w", err)
	}

	return employee, nil
}

// GetEmployeeByID retrieves an employee by ID
func (r *repository) GetEmployeeByID(ctx context.Context, id int, userID int) (*Employee, error) {
	employee := &Employee{}

	query := `
		SELECT id, user_id, name, email, position, role, hire_date,
		       default_salary, status, created_at, updated_at
		FROM employees
		WHERE id = $1 AND user_id = $2
	`

	err := r.db.QueryRow(ctx, query, id, userID).Scan(
		&employee.ID, &employee.UserID, &employee.Name, &employee.Email,
		&employee.Position, &employee.Role, &employee.HireDate,
		&employee.DefaultSalary, &employee.Status,
		&employee.CreatedAt, &employee.UpdatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("employee not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get employee: %w", err)
	}

	return employee, nil
}

// GetEmployees retrieves employees with filters
func (r *repository) GetEmployees(ctx context.Context, userID int, filter *EmployeeFilter) ([]*Employee, error) {
	if filter == nil {
		filter = &EmployeeFilter{Limit: 100, Offset: 0}
	}

	query := `
		SELECT id, user_id, name, email, position, role, hire_date,
		       default_salary, status, created_at, updated_at
		FROM employees
		WHERE user_id = $1
	`

	args := []interface{}{userID}
	argCount := 2

	if filter.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, filter.Status)
		argCount++
	}

	if filter.Role != "" {
		query += fmt.Sprintf(" AND role = $%d", argCount)
		args = append(args, filter.Role)
		argCount++
	}

	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get employees: %w", err)
	}
	defer rows.Close()

	var employees []*Employee
	for rows.Next() {
		employee := &Employee{}
		err := rows.Scan(
			&employee.ID, &employee.UserID, &employee.Name, &employee.Email,
			&employee.Position, &employee.Role, &employee.HireDate,
			&employee.DefaultSalary, &employee.Status,
			&employee.CreatedAt, &employee.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan employee: %w", err)
		}
		employees = append(employees, employee)
	}

	return employees, rows.Err()
}

// UpdateEmployee updates an existing employee
func (r *repository) UpdateEmployee(ctx context.Context, id int, userID int, req *UpdateEmployeeRequest) (*Employee, error) {
	updates := []string{}
	args := []interface{}{userID, id}
	argCount := 3

	if req.Name != nil {
		updates = append(updates, fmt.Sprintf("name = $%d", argCount))
		args = append(args, *req.Name)
		argCount++
	}
	if req.Email != nil {
		updates = append(updates, fmt.Sprintf("email = $%d", argCount))
		args = append(args, *req.Email)
		argCount++
	}
	if req.Position != nil {
		updates = append(updates, fmt.Sprintf("position = $%d", argCount))
		args = append(args, *req.Position)
		argCount++
	}
	if req.Role != nil {
		updates = append(updates, fmt.Sprintf("role = $%d", argCount))
		args = append(args, *req.Role)
		argCount++
	}
	if req.HireDate != nil {
		updates = append(updates, fmt.Sprintf("hire_date = $%d", argCount))
		args = append(args, req.HireDate)
		argCount++
	}
	if req.DefaultSalary != nil {
		updates = append(updates, fmt.Sprintf("default_salary = $%d", argCount))
		args = append(args, *req.DefaultSalary)
		argCount++
	}
	if req.Status != nil {
		updates = append(updates, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *req.Status)
		argCount++
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argCount))
	args = append(args, time.Now())

	query := fmt.Sprintf(`
		UPDATE employees
		SET %s
		WHERE id = $2 AND user_id = $1
		RETURNING id, user_id, name, email, position, role, hire_date,
		          default_salary, status, created_at, updated_at
	`, strings.Join(updates, ", "))

	employee := &Employee{}
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&employee.ID, &employee.UserID, &employee.Name, &employee.Email,
		&employee.Position, &employee.Role, &employee.HireDate,
		&employee.DefaultSalary, &employee.Status,
		&employee.CreatedAt, &employee.UpdatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("employee not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to update employee: %w", err)
	}

	return employee, nil
}

// DeleteEmployee deletes an employee
func (r *repository) DeleteEmployee(ctx context.Context, id int, userID int) error {
	query := "DELETE FROM employees WHERE id = $1 AND user_id = $2"

	result, err := r.db.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("failed to delete employee: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("employee not found")
	}

	return nil
}

// GetEmployeesByRole retrieves employees filtered by role
func (r *repository) GetEmployeesByRole(ctx context.Context, userID int, role EmployeeRole) ([]*Employee, error) {
	query := `
		SELECT id, user_id, name, email, position, role, hire_date,
		       default_salary, status, created_at, updated_at
		FROM employees
		WHERE user_id = $1 AND role = $2
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID, role)
	if err != nil {
		return nil, fmt.Errorf("failed to get employees by role: %w", err)
	}
	defer rows.Close()

	var employees []*Employee
	for rows.Next() {
		employee := &Employee{}
		err := rows.Scan(
			&employee.ID, &employee.UserID, &employee.Name, &employee.Email,
			&employee.Position, &employee.Role, &employee.HireDate,
			&employee.DefaultSalary, &employee.Status,
			&employee.CreatedAt, &employee.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan employee: %w", err)
		}
		employees = append(employees, employee)
	}

	return employees, rows.Err()
}

// GetEmployeesByStatus retrieves employees filtered by status
func (r *repository) GetEmployeesByStatus(ctx context.Context, userID int, status EmployeeStatus) ([]*Employee, error) {
	query := `
		SELECT id, user_id, name, email, position, role, hire_date,
		       default_salary, status, created_at, updated_at
		FROM employees
		WHERE user_id = $1 AND status = $2
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID, status)
	if err != nil {
		return nil, fmt.Errorf("failed to get employees by status: %w", err)
	}
	defer rows.Close()

	var employees []*Employee
	for rows.Next() {
		employee := &Employee{}
		err := rows.Scan(
			&employee.ID, &employee.UserID, &employee.Name, &employee.Email,
			&employee.Position, &employee.Role, &employee.HireDate,
			&employee.DefaultSalary, &employee.Status,
			&employee.CreatedAt, &employee.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan employee: %w", err)
		}
		employees = append(employees, employee)
	}

	return employees, rows.Err()
}
