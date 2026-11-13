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
	GetMonthlyPlans(ctx context.Context, userID int, managerID *int, month time.Time) ([]*MonthlyPlan, error)
	UpsertMonthlyPlan(ctx context.Context, userID, managerID int, req *UpdateMonthlyPlanRequest) error
	GetDailyActivities(ctx context.Context, userID int, managerID *int, date time.Time) ([]*DailyActivity, error)
	UpsertDailyActivity(ctx context.Context, userID, managerID int, req *UpsertDailyActivityRequest) error
	GetKPIWeights(ctx context.Context, userID int) (*ManagerKPIWeights, error)
	UpdateKPIWeights(ctx context.Context, userID int, weights *ManagerKPIWeights) error
}

func (r *repository) GetMonthlyPlans(ctx context.Context, userID int, managerID *int, month time.Time) ([]*MonthlyPlan, error) {
	query := `SELECT m.id,m.name,to_char($2::date,'YYYY-MM'),
		COALESCE(p.planned_revenue,0),
		COALESCE((SELECT SUM(t.amount_base) FROM transactions t JOIN clients c ON c.id=t.client_id
		  WHERE c.responsible_manager_id=m.id AND t.user_id=m.user_id AND t.type='income'
		    AND t.date >= $2::date AND t.date < ($2::date+INTERVAL '1 month')),0),
		COALESCE(p.planned_clients,0),
		COALESCE((SELECT SUM(a.new_leads) FROM manager_daily_activity a
		  WHERE a.user_id=m.user_id AND a.manager_id=m.id
		    AND a.activity_date >= $2::date AND a.activity_date < ($2::date+INTERVAL '1 month')),0),
		COALESCE(p.planned_daily_new_leads,0),
		COALESCE(p.planned_sales,0),
		(SELECT COUNT(*) FROM (
		  SELECT DISTINCT h.client_id
		  FROM clients_stage_history h JOIN clients c ON c.id=h.client_id
		  WHERE c.responsible_manager_id=m.id AND c.user_id=m.user_id
		    AND h.to_funnel='support' AND h.to_stage=1
		    AND h.changed_at >= $2::date AND h.changed_at < ($2::date+INTERVAL '1 month')
		  UNION
		  SELECT c.id
		  FROM clients c
		  WHERE c.responsible_manager_id=m.id AND c.user_id=m.user_id
		    AND c.funnel='support'
		    AND c.created_at >= $2::date AND c.created_at < ($2::date+INTERVAL '1 month')
		) signed_deals),
		COALESCE(p.planned_daily_calls,0),
		COALESCE((SELECT SUM(a.calls) FROM manager_daily_activity a WHERE a.manager_id=m.id AND a.user_id=m.user_id AND a.activity_date >= $2::date AND a.activity_date < ($2::date+INTERVAL '1 month')),0),
		COALESCE(p.planned_daily_followups,0),
		COALESCE((SELECT SUM(a.followups) FROM manager_daily_activity a WHERE a.manager_id=m.id AND a.user_id=m.user_id AND a.activity_date >= $2::date AND a.activity_date < ($2::date+INTERVAL '1 month')),0),
		COALESCE(p.planned_daily_qualified_leads,0),
		COALESCE((SELECT SUM(a.qualified_leads) FROM manager_daily_activity a WHERE a.manager_id=m.id AND a.user_id=m.user_id AND a.activity_date >= $2::date AND a.activity_date < ($2::date+INTERVAL '1 month')),0),
		COALESCE(p.planned_daily_meetings,0),
		COALESCE((SELECT SUM(a.scheduled_meetings) FROM manager_daily_activity a WHERE a.manager_id=m.id AND a.user_id=m.user_id AND a.activity_date >= $2::date AND a.activity_date < ($2::date+INTERVAL '1 month')),0),
		COALESCE(p.planned_weekly_successful_meetings,0),
		COALESCE((SELECT SUM(a.successful_meetings) FROM manager_daily_activity a WHERE a.manager_id=m.id AND a.user_id=m.user_id AND a.activity_date >= $2::date AND a.activity_date < ($2::date+INTERVAL '1 month')),0),
		COALESCE(p.planned_daily_successful_meetings,0)
		FROM managers m LEFT JOIN manager_monthly_plans p
		  ON p.manager_id=m.id AND p.user_id=m.user_id AND p.month=$2::date
		WHERE m.user_id=$1 AND m.is_active=TRUE`
	args := []interface{}{userID, month}
	if managerID != nil {
		query += " AND m.id=$3"
		args = append(args, *managerID)
	}
	query += " ORDER BY m.name"
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get manager plans: %w", err)
	}
	defer rows.Close()
	result := make([]*MonthlyPlan, 0)
	for rows.Next() {
		item := &MonthlyPlan{}
		if err := rows.Scan(
			&item.ManagerID, &item.Name, &item.Month, &item.PlannedRevenue, &item.ActualRevenue,
			&item.PlannedClients, &item.ActualClients, &item.PlannedDailyNewLeads, &item.PlannedSales, &item.ActualSales,
			&item.PlannedDailyCalls, &item.ActualCalls, &item.PlannedDailyFollowups, &item.ActualFollowups,
			&item.PlannedDailyQualifiedLeads, &item.ActualQualifiedLeads,
			&item.PlannedDailyMeetings, &item.ActualMeetings,
			&item.PlannedWeeklySuccessfulMeetings, &item.ActualSuccessfulMeetings, &item.PlannedDailySuccessfulMeetings,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *repository) UpsertMonthlyPlan(ctx context.Context, userID, managerID int, req *UpdateMonthlyPlanRequest) error {
	month, err := time.Parse("2006-01", req.Month)
	if err != nil {
		return fmt.Errorf("month must be YYYY-MM")
	}
	result, err := r.db.Exec(ctx, `INSERT INTO manager_monthly_plans(
		user_id,manager_id,month,planned_revenue,planned_clients,planned_sales,
		planned_daily_calls,planned_daily_followups,
		planned_daily_qualified_leads,planned_daily_meetings,
		planned_weekly_successful_meetings,actual_successful_meetings,
		planned_daily_new_leads,planned_daily_successful_meetings)
		SELECT $1,m.id,$3,$4,$5,$6,COALESCE($7,0),COALESCE($8,0),COALESCE($9,0),COALESCE($10,0),
		  COALESCE($11,0),COALESCE($12,0),COALESCE($13,0),COALESCE($14,0)
		FROM managers m WHERE m.id=$2 AND m.user_id=$1
		ON CONFLICT(user_id,manager_id,month) DO UPDATE SET planned_revenue=EXCLUDED.planned_revenue,
		planned_clients=EXCLUDED.planned_clients,planned_sales=EXCLUDED.planned_sales,
		planned_daily_calls=CASE WHEN $7::int IS NULL THEN manager_monthly_plans.planned_daily_calls ELSE EXCLUDED.planned_daily_calls END,
		planned_daily_followups=CASE WHEN $8::int IS NULL THEN manager_monthly_plans.planned_daily_followups ELSE EXCLUDED.planned_daily_followups END,
		planned_daily_qualified_leads=CASE WHEN $9::int IS NULL THEN manager_monthly_plans.planned_daily_qualified_leads ELSE EXCLUDED.planned_daily_qualified_leads END,
		planned_daily_meetings=CASE WHEN $10::int IS NULL THEN manager_monthly_plans.planned_daily_meetings ELSE EXCLUDED.planned_daily_meetings END,
		planned_weekly_successful_meetings=CASE WHEN $11::int IS NULL THEN manager_monthly_plans.planned_weekly_successful_meetings ELSE EXCLUDED.planned_weekly_successful_meetings END,
		actual_successful_meetings=CASE WHEN $12::int IS NULL THEN manager_monthly_plans.actual_successful_meetings ELSE EXCLUDED.actual_successful_meetings END,
		planned_daily_new_leads=CASE WHEN $13::int IS NULL THEN manager_monthly_plans.planned_daily_new_leads ELSE EXCLUDED.planned_daily_new_leads END,
		planned_daily_successful_meetings=CASE WHEN $14::int IS NULL THEN manager_monthly_plans.planned_daily_successful_meetings ELSE EXCLUDED.planned_daily_successful_meetings END,
		updated_at=NOW()`,
		userID, managerID, month, req.PlannedRevenue, req.PlannedClients, req.PlannedSales,
		req.PlannedDailyCalls, req.PlannedDailyFollowups, req.PlannedDailyQualifiedLeads, req.PlannedDailyMeetings,
		req.PlannedWeeklySuccessfulMeetings, req.ActualSuccessfulMeetings, req.PlannedDailyNewLeads, req.PlannedDailySuccessfulMeetings)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("manager not found")
	}
	return nil
}

func (r *repository) GetDailyActivities(ctx context.Context, userID int, managerID *int, date time.Time) ([]*DailyActivity, error) {
	query := `WITH prepayment_activity AS (
		SELECT c.responsible_manager_id AS manager_id,COUNT(*) AS deals_with_prepayment,
			COALESCE(SUM(c.initial_deposit),0) AS prepayment_amount
		FROM clients c
		WHERE c.user_id=$1 AND c.responsible_manager_id IS NOT NULL AND c.initial_deposit>0
		  AND COALESCE(c.initial_deposit_date,c.created_at::date)=$2::date
		GROUP BY c.responsible_manager_id
	), payment_events AS (
		SELECT c.responsible_manager_id AS manager_id,c.id AS client_id,c.contract_amount,
			t.date AS payment_date,t.amount_base,
			SUM(t.amount_base) OVER (PARTITION BY c.id ORDER BY t.date,t.id) AS paid_to_date
		FROM clients c JOIN transactions t ON t.client_id=c.id AND t.user_id=c.user_id
		WHERE c.user_id=$1 AND c.responsible_manager_id IS NOT NULL
		  AND t.type='income' AND t.date <= $2::date
	), full_payment_activity AS (
		SELECT manager_id,COUNT(*) AS fully_paid_deals,COALESCE(SUM(amount_base),0) AS full_payment_amount
		FROM (
			SELECT manager_id,client_id,contract_amount,payment_date,amount_base,paid_to_date,
				paid_to_date-amount_base AS previously_paid
			FROM payment_events
		) payments
		WHERE payment_date=$2::date AND contract_amount>0
		  AND previously_paid<contract_amount AND paid_to_date>=contract_amount
		GROUP BY manager_id
		)
		SELECT m.id,m.name,to_char($2::date,'YYYY-MM-DD'),
			COALESCE(a.new_leads,0),COALESCE(a.processed_leads,0),COALESCE(a.unprocessed_leads,0),
			COALESCE(a.calls,0),COALESCE(a.followups,0),COALESCE(a.qualified_leads,0),
			COALESCE(a.scheduled_meetings,0),COALESCE(a.successful_meetings,0),
			COALESCE(prepayments.deals_with_prepayment,0),COALESCE(prepayments.prepayment_amount,0),
			COALESCE(full_payments.fully_paid_deals,0),COALESCE(full_payments.full_payment_amount,0)
		FROM managers m LEFT JOIN manager_daily_activity a
		  ON a.manager_id=m.id AND a.user_id=m.user_id AND a.activity_date=$2::date
		LEFT JOIN prepayment_activity prepayments ON prepayments.manager_id=m.id
		LEFT JOIN full_payment_activity full_payments ON full_payments.manager_id=m.id
		WHERE m.user_id=$1 AND m.is_active=TRUE`
	args := []interface{}{userID, date}
	if managerID != nil {
		query += " AND m.id=$3"
		args = append(args, *managerID)
	}
	query += " ORDER BY m.name"
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get manager daily activity: %w", err)
	}
	defer rows.Close()
	result := make([]*DailyActivity, 0)
	for rows.Next() {
		item := &DailyActivity{}
		if err := rows.Scan(
			&item.ManagerID, &item.Name, &item.Date, &item.NewLeads, &item.ProcessedLeads,
			&item.UnprocessedLeads, &item.Calls, &item.Followups, &item.QualifiedLeads,
			&item.ScheduledMeetings, &item.SuccessfulMeetings, &item.DealsWithPrepayment,
			&item.PrepaymentAmount, &item.FullyPaidDeals, &item.FullPaymentAmount,
		); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *repository) UpsertDailyActivity(ctx context.Context, userID, managerID int, req *UpsertDailyActivityRequest) error {
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return fmt.Errorf("date must be YYYY-MM-DD")
	}
	var newLeads interface{}
	if req.NewLeads != nil {
		newLeads = *req.NewLeads
	}
	result, err := r.db.Exec(ctx, `INSERT INTO manager_daily_activity(
		user_id,manager_id,activity_date,new_leads,processed_leads,unprocessed_leads,calls,followups,qualified_leads,scheduled_meetings,successful_meetings)
		SELECT $1,m.id,$3,COALESCE($4,0),$5,$6,$7,$8,$9,$10,$11 FROM managers m WHERE m.id=$2 AND m.user_id=$1
		ON CONFLICT(user_id,manager_id,activity_date) DO UPDATE SET
		new_leads=CASE WHEN $4::int IS NULL THEN manager_daily_activity.new_leads ELSE EXCLUDED.new_leads END,
		processed_leads=EXCLUDED.processed_leads,unprocessed_leads=EXCLUDED.unprocessed_leads,
		calls=EXCLUDED.calls,followups=EXCLUDED.followups,qualified_leads=EXCLUDED.qualified_leads,
		scheduled_meetings=EXCLUDED.scheduled_meetings,successful_meetings=EXCLUDED.successful_meetings,updated_at=NOW()`,
		userID, managerID, date, newLeads, req.ProcessedLeads, req.UnprocessedLeads,
		req.Calls, req.Followups, req.QualifiedLeads, req.ScheduledMeetings, req.SuccessfulMeetings)
	if err != nil {
		return fmt.Errorf("save manager daily activity: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("manager not found")
	}
	return nil
}

func (r *repository) GetKPIWeights(ctx context.Context, userID int) (*ManagerKPIWeights, error) {
	if _, err := r.db.Exec(ctx, `INSERT INTO manager_kpi_weights(user_id,metric_key,weight) VALUES
		($1,'revenue',12.5),($1,'new_leads',12.5),($1,'deals',12.5),($1,'calls',12.5),
		($1,'followups',12.5),($1,'qualified_leads',12.5),($1,'scheduled_meetings',12.5),($1,'successful_meetings',12.5)
		ON CONFLICT(user_id,metric_key) DO NOTHING`, userID); err != nil {
		return nil, fmt.Errorf("initialize manager KPI weights: %w", err)
	}

	weights := &ManagerKPIWeights{}
	rows, err := r.db.Query(ctx, `SELECT metric_key,weight FROM manager_kpi_weights WHERE user_id=$1`, userID)
	if err != nil {
		return nil, fmt.Errorf("get manager KPI weights: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var weight float64
		if err := rows.Scan(&key, &weight); err != nil {
			return nil, err
		}
		switch key {
		case "revenue":
			weights.Revenue = weight
		case "new_leads":
			weights.NewLeads = weight
		case "deals":
			weights.Deals = weight
		case "calls":
			weights.Calls = weight
		case "followups":
			weights.Followups = weight
		case "qualified_leads":
			weights.QualifiedLeads = weight
		case "scheduled_meetings":
			weights.ScheduledMeetings = weight
		case "successful_meetings":
			weights.SuccessfulMeetings = weight
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return weights, nil
}

func (r *repository) UpdateKPIWeights(ctx context.Context, userID int, weights *ManagerKPIWeights) error {
	values := []struct {
		key    string
		weight float64
	}{
		{"revenue", weights.Revenue},
		{"new_leads", weights.NewLeads},
		{"deals", weights.Deals},
		{"calls", weights.Calls},
		{"followups", weights.Followups},
		{"qualified_leads", weights.QualifiedLeads},
		{"scheduled_meetings", weights.ScheduledMeetings},
		{"successful_meetings", weights.SuccessfulMeetings},
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin manager KPI weights update: %w", err)
	}
	defer tx.Rollback(ctx)
	for _, value := range values {
		if _, err := tx.Exec(ctx, `INSERT INTO manager_kpi_weights(user_id,metric_key,weight) VALUES($1,$2,$3)
			ON CONFLICT(user_id,metric_key) DO UPDATE SET weight=EXCLUDED.weight,updated_at=NOW()`,
			userID, value.key, value.weight); err != nil {
			return fmt.Errorf("update manager KPI weight %s: %w", value.key, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit manager KPI weights: %w", err)
	}
	return nil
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

const columns = `id, user_id, name, COALESCE(email,''), COALESCE(phone,''), fixed_salary, commission_percent_default, is_active, created_at, updated_at`
const qualifiedColumns = `m.id, m.user_id, m.name, COALESCE(m.email,''), COALESCE(m.phone,''), m.fixed_salary, m.commission_percent_default, m.is_active, m.created_at, m.updated_at`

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
	// The employee record is the canonical source for shared profile fields.
	// The database trigger mirrors them back to the linked manager profile.
	if req.Name != nil || req.Email != nil || req.FixedSalary != nil {
		if _, err := r.db.Exec(ctx, `
			UPDATE employees e SET
				name=COALESCE($3,e.name),
				email=COALESCE($4,e.email),
				default_salary=COALESCE($5,e.default_salary),
				updated_at=NOW()
			FROM managers m
			WHERE m.id=$2 AND m.user_id=$1 AND m.employee_id=e.id`, userID, id, req.Name, req.Email, req.FixedSalary); err != nil {
			return nil, fmt.Errorf("update manager employee profile: %w", err)
		}
	}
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
		SELECT m.id, m.name, COALESCE(MAX(e.default_salary),m.fixed_salary), m.commission_percent_default,
		       COUNT(c.id) AS client_count,
		       COALESCE(SUM(COALESCE(c.initial_deposit,0) + COALESCE(cp.total,0)), 0) AS total_paid,
		       COALESCE(SUM((COALESCE(c.initial_deposit,0) + COALESCE(cp.total,0)) * COALESCE(c.commission_percent, m.commission_percent_default) / 100.0), 0) AS commission_amount
		FROM managers m
		LEFT JOIN employees e ON e.id=m.employee_id AND e.user_id=m.user_id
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
