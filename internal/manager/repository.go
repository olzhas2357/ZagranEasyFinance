package manager

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	Create(ctx context.Context, userID int, req *CreateManagerRequest) (*Manager, error)
	List(ctx context.Context, userID int, activeOnly bool) ([]*Manager, error)
	Get(ctx context.Context, userID, id int) (*Manager, error)
	Update(ctx context.Context, userID, id int, req *UpdateManagerRequest) (*Manager, error)
	GetSalaryReport(ctx context.Context, userID int, managerID *int) ([]*ManagerSalaryReport, error)
}

type repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) Repository { return &repository{db: db} }

const columns = `id, user_id, name, email, phone, fixed_salary, commission_percent_default, is_active, created_at, updated_at`

func scan(row pgx.Row) (*Manager, error) {
	m := &Manager{}
	err := row.Scan(&m.ID, &m.UserID, &m.Name, &m.Email, &m.Phone, &m.FixedSalary, &m.CommissionPercentDefault, &m.IsActive, &m.CreatedAt, &m.UpdatedAt)
	return m, err
}

func (r *repository) Create(ctx context.Context, userID int, req *CreateManagerRequest) (*Manager, error) {
	return scan(r.db.QueryRow(ctx, `INSERT INTO managers (user_id, name, email, phone, fixed_salary, commission_percent_default) VALUES ($1,$2,$3,$4,$5,$6) RETURNING `+columns, userID, req.Name, req.Email, req.Phone, req.FixedSalary, req.CommissionPercentDefault))
}

func (r *repository) List(ctx context.Context, userID int, activeOnly bool) ([]*Manager, error) {
	query := `SELECT ` + columns + ` FROM managers WHERE user_id = $1`
	args := []interface{}{userID}
	if activeOnly {
		query += " AND is_active = TRUE"
	}
	query += " ORDER BY name"
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list managers: %w", err)
	}
	defer rows.Close()
	result := make([]*Manager, 0)
	for rows.Next() {
		m, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("scan manager: %w", err)
		}
		result = append(result, m)
	}
	return result, rows.Err()
}

func (r *repository) Get(ctx context.Context, userID, id int) (*Manager, error) {
	m, err := scan(r.db.QueryRow(ctx, `SELECT `+columns+` FROM managers WHERE user_id = $1 AND id = $2`, userID, id))
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("manager not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get manager: %w", err)
	}
	return m, nil
}

func (r *repository) Update(ctx context.Context, userID, id int, req *UpdateManagerRequest) (*Manager, error) {
	updates := make([]string, 0)
	args := []interface{}{userID, id}
	placeholder := 3
	if req.Name != nil {
		updates = append(updates, fmt.Sprintf("name = $%d", placeholder))
		args = append(args, *req.Name)
		placeholder++
	}
	if req.Email != nil {
		updates = append(updates, fmt.Sprintf("email = $%d", placeholder))
		args = append(args, *req.Email)
		placeholder++
	}
	if req.Phone != nil {
		updates = append(updates, fmt.Sprintf("phone = $%d", placeholder))
		args = append(args, *req.Phone)
		placeholder++
	}
	if req.FixedSalary != nil {
		updates = append(updates, fmt.Sprintf("fixed_salary = $%d", placeholder))
		args = append(args, *req.FixedSalary)
		placeholder++
	}
	if req.CommissionPercentDefault != nil {
		updates = append(updates, fmt.Sprintf("commission_percent_default = $%d", placeholder))
		args = append(args, *req.CommissionPercentDefault)
		placeholder++
	}
	if req.IsActive != nil {
		updates = append(updates, fmt.Sprintf("is_active = $%d", placeholder))
		args = append(args, *req.IsActive)
		placeholder++
	}
	if len(updates) == 0 {
		return r.Get(ctx, userID, id)
	}
	updates = append(updates, "updated_at = $"+fmt.Sprint(placeholder))
	args = append(args, time.Now())
	m, err := scan(r.db.QueryRow(ctx, `UPDATE managers SET `+strings.Join(updates, ", ")+` WHERE user_id = $1 AND id = $2 RETURNING `+columns, args...))
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("manager not found")
	}
	if err != nil {
		return nil, fmt.Errorf("update manager: %w", err)
	}
	return m, nil
}

// GetSalaryReport aggregates, per manager, the fixed salary, number of assigned clients,
// the total amount actually paid by those clients (initial_deposit > 0 only, i.e. confirmed
// payments), and the resulting commission and total salary. Commission is computed per client
// using the client's own commission_percent override when set, falling back to the manager's
// default, so re-assigning a client to another manager immediately moves the commission with it.
func (r *repository) GetSalaryReport(ctx context.Context, userID int, managerID *int) ([]*ManagerSalaryReport, error) {
	query := `
		SELECT m.id, m.name, m.fixed_salary, m.commission_percent_default,
		       COUNT(c.id) AS client_count,
		       COALESCE(SUM(c.initial_deposit) FILTER (WHERE c.initial_deposit > 0), 0) AS total_paid,
		       COALESCE(SUM(c.initial_deposit * COALESCE(c.commission_percent, m.commission_percent_default) / 100.0)
		                FILTER (WHERE c.initial_deposit > 0), 0) AS commission_amount
		FROM managers m
		LEFT JOIN clients c ON c.responsible_manager_id = m.id AND c.user_id = m.user_id
		WHERE m.user_id = $1`
	args := []interface{}{userID}
	if managerID != nil {
		query += " AND m.id = $2"
		args = append(args, *managerID)
	}
	query += " GROUP BY m.id ORDER BY m.name"

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get manager salary report: %w", err)
	}
	defer rows.Close()

	result := make([]*ManagerSalaryReport, 0)
	for rows.Next() {
		item := &ManagerSalaryReport{}
		if err := rows.Scan(&item.ManagerID, &item.Name, &item.FixedSalary, &item.CommissionPercent,
			&item.ClientCount, &item.TotalPaid, &item.CommissionAmount); err != nil {
			return nil, fmt.Errorf("scan manager salary report: %w", err)
		}
		item.TotalSalary = item.FixedSalary + item.CommissionAmount
		result = append(result, item)
	}
	return result, rows.Err()
}
