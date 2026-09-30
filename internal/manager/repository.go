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
	GetPaymentSummary(ctx context.Context, userID int, managerID *int) ([]*PaymentSummary, error)
	GetNotifications(ctx context.Context, userID int, managerID *int) ([]*Notification, error)
	MarkNotificationRead(ctx context.Context, userID, id int) error
	ResolveByLoginUser(ctx context.Context, userID, loginUserID int) (*Manager, error)
}

func (r *repository) GetPaymentSummary(ctx context.Context, userID int, managerID *int) ([]*PaymentSummary, error) {
	query := `
		SELECT m.id, m.name, COUNT(c.id),
		       COALESCE(SUM(COALESCE(c.contract_amount,0)),0),
		       COALESCE(SUM(COALESCE(c.initial_deposit,0)),0),
		       COALESCE(SUM(COALESCE(cp.total,0)),0),
		       COALESCE(SUM(COALESCE(c.initial_deposit,0) + COALESCE(cp.total,0)),0),
		       COALESCE(SUM(GREATEST(COALESCE(c.contract_amount,0)-COALESCE(c.initial_deposit,0)-COALESCE(cp.total,0),0)),0)
		FROM managers m
		LEFT JOIN clients c ON c.responsible_manager_id=m.id AND c.user_id=m.user_id
		LEFT JOIN LATERAL (SELECT SUM(amount) AS total FROM client_payments WHERE client_id=c.id AND user_id=m.user_id) cp ON TRUE
		WHERE m.user_id=$1`
	args := []interface{}{userID}
	if managerID != nil {
		query += " AND m.id=$2"
		args = append(args, *managerID)
	}
	query += " GROUP BY m.id, m.name ORDER BY m.name"
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get manager payment summary: %w", err)
	}
	defer rows.Close()
	result := make([]*PaymentSummary, 0)
	for rows.Next() {
		item := &PaymentSummary{}
		if err := rows.Scan(&item.ManagerID, &item.Name, &item.ClientCount, &item.ContractAmount, &item.InitialDeposits, &item.InstallmentPayments, &item.TotalPaid, &item.Remaining); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *repository) GetNotifications(ctx context.Context, userID int, managerID *int) ([]*Notification, error) {
	query := `SELECT n.id,n.manager_id,m.name,n.client_id,c.name,n.kind,n.amount,n.occurred_at,n.read_at,n.created_at
		FROM manager_notifications n JOIN managers m ON m.id=n.manager_id JOIN clients c ON c.id=n.client_id
		WHERE n.user_id=$1`
	args := []interface{}{userID}
	if managerID != nil {
		query += " AND n.manager_id=$2"
		args = append(args, *managerID)
	}
	query += " ORDER BY n.created_at DESC LIMIT 100"
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get manager notifications: %w", err)
	}
	defer rows.Close()
	result := make([]*Notification, 0)
	for rows.Next() {
		item := &Notification{}
		if err := rows.Scan(&item.ID, &item.ManagerID, &item.ManagerName, &item.ClientID, &item.ClientName, &item.Kind, &item.Amount, &item.OccurredAt, &item.ReadAt, &item.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *repository) MarkNotificationRead(ctx context.Context, userID, id int) error {
	result, err := r.db.Exec(ctx, `UPDATE manager_notifications SET read_at=COALESCE(read_at,NOW()) WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("notification not found")
	}
	return nil
}

type repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) Repository { return &repository{db: db} }

const columns = `id, user_id, name, email, phone, fixed_salary, commission_percent_default, is_active, created_at, updated_at`
const qualifiedColumns = `m.id, m.user_id, m.name, m.email, m.phone, m.fixed_salary, m.commission_percent_default, m.is_active, m.created_at, m.updated_at`

func scan(row pgx.Row) (*Manager, error) {
	m := &Manager{}
	err := row.Scan(&m.ID, &m.UserID, &m.Name, &m.Email, &m.Phone, &m.FixedSalary, &m.CommissionPercentDefault, &m.IsActive, &m.CreatedAt, &m.UpdatedAt)
	return m, err
}

func (r *repository) ResolveByLoginUser(ctx context.Context, userID, loginUserID int) (*Manager, error) {
	m, err := scan(r.db.QueryRow(ctx, `SELECT `+columns+` FROM managers m
		WHERE m.user_id=$1 AND (m.login_user_id=$2 OR EXISTS (
			SELECT 1 FROM users u WHERE u.id=$2 AND u.email IS NOT NULL AND m.email IS NOT NULL AND lower(u.email)=lower(m.email)
		))`, userID, loginUserID))
	if err == pgx.ErrNoRows {
		m, err = scan(r.db.QueryRow(ctx, `
			WITH matches AS (
				SELECT m.id
				FROM managers m CROSS JOIN users u
				WHERE m.user_id=$1 AND u.id=$2 AND m.login_user_id IS NULL
				  AND lower(regexp_replace(trim(m.name), '\s+', ' ', 'g')) =
				      lower(regexp_replace(trim(u.first_name || ' ' || u.last_name), '\s+', ' ', 'g'))
			), single_match AS (
				SELECT MIN(id) AS id FROM matches HAVING COUNT(*)=1
			)
			UPDATE managers m SET login_user_id=$2
			FROM single_match s WHERE m.id=s.id
			RETURNING `+qualifiedColumns, userID, loginUserID))
	}
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("аккаунт менеджера не связан с профилем: email или ФИО должны совпадать")
	}
	return m, err
}

func (r *repository) Create(ctx context.Context, userID int, req *CreateManagerRequest) (*Manager, error) {
	return scan(r.db.QueryRow(ctx, `
		INSERT INTO managers (user_id, name, email, phone, fixed_salary, commission_percent_default, login_user_id)
		VALUES ($1,$2,$3,$4,$5,$6,(
			SELECT u.id FROM users u JOIN companies c ON c.id=u.company_id
			WHERE c.owner_user_id=$1 AND u.role='manager' AND u.email IS NOT NULL AND $3::text <> '' AND lower(u.email)=lower($3::text)
			LIMIT 1
		)) RETURNING `+columns, userID, req.Name, req.Email, req.Phone, req.FixedSalary, req.CommissionPercentDefault))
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
		       COALESCE(SUM(COALESCE(c.initial_deposit,0) + COALESCE(cp.total,0)), 0) AS total_paid,
		       COALESCE(SUM((COALESCE(c.initial_deposit,0) + COALESCE(cp.total,0)) * COALESCE(c.commission_percent, m.commission_percent_default) / 100.0), 0) AS commission_amount
		FROM managers m
		LEFT JOIN clients c ON c.responsible_manager_id = m.id AND c.user_id = m.user_id
		LEFT JOIN LATERAL (SELECT SUM(amount) AS total FROM client_payments WHERE client_id=c.id AND user_id=m.user_id) cp ON TRUE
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
