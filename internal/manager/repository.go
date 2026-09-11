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
}

type repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) Repository { return &repository{db: db} }

const columns = `id, user_id, name, email, phone, commission_percent_default, is_active, created_at, updated_at`

func scan(row pgx.Row) (*Manager, error) {
	m := &Manager{}
	err := row.Scan(&m.ID, &m.UserID, &m.Name, &m.Email, &m.Phone, &m.CommissionPercentDefault, &m.IsActive, &m.CreatedAt, &m.UpdatedAt)
	return m, err
}

func (r *repository) Create(ctx context.Context, userID int, req *CreateManagerRequest) (*Manager, error) {
	return scan(r.db.QueryRow(ctx, `INSERT INTO managers (user_id, name, email, phone, commission_percent_default) VALUES ($1,$2,$3,$4,$5) RETURNING `+columns, userID, req.Name, req.Email, req.Phone, req.CommissionPercentDefault))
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
