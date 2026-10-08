package plan

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines the interface for plan data operations
type Repository interface {
	CreatePlan(ctx context.Context, userID int, req *CreatePlanRequest) (*Plan, error)
	GetPlanByID(ctx context.Context, id int, userID int) (*Plan, error)
	GetPlans(ctx context.Context, userID int, filter *PlanFilter) ([]*Plan, error)
	UpdatePlan(ctx context.Context, id int, userID int, req *UpdatePlanRequest) (*Plan, error)
	DeletePlan(ctx context.Context, id int, userID int) error
	GetPlansByMonth(ctx context.Context, userID int, month time.Time) ([]*Plan, error)
	GetPlansByType(ctx context.Context, userID int, planType PlanType) ([]*Plan, error)
	GetPlanSummary(ctx context.Context, userID int, month time.Time) (*PlanSummary, error)
}

// repository implements Repository
type repository struct {
	db *pgxpool.Pool
}

// NewRepository creates a new plan repository
func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

// CreatePlan creates a new plan
func (r *repository) CreatePlan(ctx context.Context, userID int, req *CreatePlanRequest) (*Plan, error) {
	plan := &Plan{
		UserID:        userID,
		Month:         req.Month,
		Type:          req.Type,
		Category:      req.Category,
		PlannedAmount: req.PlannedAmount,
		ActualAmount:  0,
		Comments:      req.Comments,
	}

	query := `
		INSERT INTO plans (user_id, month, type, category, planned_amount, actual_amount, comments)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	err := r.db.QueryRow(ctx, query,
		plan.UserID, plan.Month, plan.Type, plan.Category,
		plan.PlannedAmount, plan.ActualAmount, plan.Comments,
	).Scan(&plan.ID, &plan.CreatedAt, &plan.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create plan: %w", err)
	}

	return plan, nil
}

// GetPlanByID retrieves a plan by ID
func (r *repository) GetPlanByID(ctx context.Context, id int, userID int) (*Plan, error) {
	query := `
		SELECT p.id, p.user_id, p.month, p.type, p.category, p.planned_amount,
		       COALESCE((SELECT SUM(t.amount_base) FROM transactions t
		         WHERE t.user_id=p.user_id AND t.type=p.type
		           AND LOWER(TRIM(t.category))=LOWER(TRIM(p.category))
		           AND t.date >= DATE_TRUNC('month',p.month)
		           AND t.date < DATE_TRUNC('month',p.month)+INTERVAL '1 month'),0),
		       p.comments, p.created_at, p.updated_at
		FROM plans p
		WHERE p.id = $1 AND p.user_id = $2
	`

	plan := &Plan{}
	err := r.db.QueryRow(ctx, query, id, userID).Scan(
		&plan.ID, &plan.UserID, &plan.Month, &plan.Type, &plan.Category,
		&plan.PlannedAmount, &plan.ActualAmount, &plan.Comments, &plan.CreatedAt, &plan.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, validationErrorf("plan not found")
		}
		return nil, fmt.Errorf("failed to get plan: %w", err)
	}

	return plan, nil
}

// GetPlans retrieves plans with optional filtering
func (r *repository) GetPlans(ctx context.Context, userID int, filter *PlanFilter) ([]*Plan, error) {
	if filter == nil {
		filter = &PlanFilter{Limit: 100, Offset: 0}
	}

	query := `
		SELECT p.id, p.user_id, p.month, p.type, p.category, p.planned_amount,
		       COALESCE((SELECT SUM(t.amount_base) FROM transactions t
		         WHERE t.user_id=p.user_id AND t.type=p.type
		           AND LOWER(TRIM(t.category))=LOWER(TRIM(p.category))
		           AND t.date >= DATE_TRUNC('month',p.month)
		           AND t.date < DATE_TRUNC('month',p.month)+INTERVAL '1 month'),0),
		       p.comments, p.created_at, p.updated_at
		FROM plans p
		WHERE p.user_id = $1
	`
	args := []interface{}{userID}
	paramCount := 2

	if filter.Month != nil {
		query += fmt.Sprintf(` AND DATE_TRUNC('month', p.month) = DATE_TRUNC('month', $%d::date)`, paramCount)
		args = append(args, *filter.Month)
		paramCount++
	}

	if filter.Type != nil {
		query += fmt.Sprintf(` AND p.type = $%d`, paramCount)
		args = append(args, *filter.Type)
		paramCount++
	}

	if filter.Category != nil {
		query += fmt.Sprintf(` AND p.category = $%d`, paramCount)
		args = append(args, *filter.Category)
		paramCount++
	}

	query += ` ORDER BY p.month DESC, p.created_at DESC`
	query += fmt.Sprintf(` LIMIT $%d OFFSET $%d`, paramCount, paramCount+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query plans: %w", err)
	}
	defer rows.Close()

	var plans []*Plan
	for rows.Next() {
		plan := &Plan{}
		err := rows.Scan(
			&plan.ID, &plan.UserID, &plan.Month, &plan.Type, &plan.Category,
			&plan.PlannedAmount, &plan.ActualAmount, &plan.Comments, &plan.CreatedAt, &plan.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan plan: %w", err)
		}
		plans = append(plans, plan)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating plans: %w", err)
	}

	return plans, nil
}

// UpdatePlan updates an existing plan
func (r *repository) UpdatePlan(ctx context.Context, id int, userID int, req *UpdatePlanRequest) (*Plan, error) {
	// Build dynamic update query
	query := `UPDATE plans SET `
	args := []interface{}{}
	paramCount := 1

	if req.Month != nil {
		query += fmt.Sprintf(`month = $%d, `, paramCount)
		args = append(args, *req.Month)
		paramCount++
	}

	if req.Type != nil {
		query += fmt.Sprintf(`type = $%d, `, paramCount)
		args = append(args, *req.Type)
		paramCount++
	}

	if req.Category != nil {
		query += fmt.Sprintf(`category = $%d, `, paramCount)
		args = append(args, *req.Category)
		paramCount++
	}

	if req.PlannedAmount != nil {
		query += fmt.Sprintf(`planned_amount = $%d, `, paramCount)
		args = append(args, *req.PlannedAmount)
		paramCount++
	}

	if req.ActualAmount != nil {
		query += fmt.Sprintf(`actual_amount = $%d, `, paramCount)
		args = append(args, *req.ActualAmount)
		paramCount++
	}

	if req.Comments != nil {
		query += fmt.Sprintf(`comments = $%d, `, paramCount)
		args = append(args, *req.Comments)
		paramCount++
	}

	// Always update updated_at
	query += `updated_at = NOW() `
	query += fmt.Sprintf(`WHERE id = $%d AND user_id = $%d `, paramCount, paramCount+1)
	query += `RETURNING id, user_id, month, type, category, planned_amount, actual_amount, comments, created_at, updated_at`

	args = append(args, id, userID)

	plan := &Plan{}
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&plan.ID, &plan.UserID, &plan.Month, &plan.Type, &plan.Category,
		&plan.PlannedAmount, &plan.ActualAmount, &plan.Comments, &plan.CreatedAt, &plan.UpdatedAt,
	)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, validationErrorf("plan not found")
		}
		return nil, fmt.Errorf("failed to update plan: %w", err)
	}

	return plan, nil
}

// DeletePlan deletes a plan
func (r *repository) DeletePlan(ctx context.Context, id int, userID int) error {
	query := `DELETE FROM plans WHERE id = $1 AND user_id = $2`
	result, err := r.db.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("failed to delete plan: %w", err)
	}

	if result.RowsAffected() == 0 {
		return validationErrorf("plan not found")
	}

	return nil
}

// GetPlansByMonth retrieves all plans for a specific month
func (r *repository) GetPlansByMonth(ctx context.Context, userID int, month time.Time) ([]*Plan, error) {
	query := `
		SELECT p.id, p.user_id, p.month, p.type, p.category, p.planned_amount,
		       COALESCE((SELECT SUM(t.amount_base) FROM transactions t
		         WHERE t.user_id=p.user_id AND t.type=p.type
		           AND LOWER(TRIM(t.category))=LOWER(TRIM(p.category))
		           AND t.date >= DATE_TRUNC('month',p.month)
		           AND t.date < DATE_TRUNC('month',p.month)+INTERVAL '1 month'),0),
		       p.comments, p.created_at, p.updated_at
		FROM plans p
		WHERE p.user_id = $1 AND DATE_TRUNC('month', p.month) = DATE_TRUNC('month', $2::date)
		ORDER BY p.type, p.category
	`

	rows, err := r.db.Query(ctx, query, userID, month)
	if err != nil {
		return nil, fmt.Errorf("failed to query plans: %w", err)
	}
	defer rows.Close()

	var plans []*Plan = make([]*Plan, 0)
	for rows.Next() {
		plan := &Plan{}
		err := rows.Scan(
			&plan.ID, &plan.UserID, &plan.Month, &plan.Type, &plan.Category,
			&plan.PlannedAmount, &plan.ActualAmount, &plan.Comments, &plan.CreatedAt, &plan.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan plan: %w", err)
		}
		plans = append(plans, plan)
	}

	return plans, rows.Err()
}

// GetPlansByType retrieves all plans of a specific type
func (r *repository) GetPlansByType(ctx context.Context, userID int, planType PlanType) ([]*Plan, error) {
	query := `
		SELECT p.id, p.user_id, p.month, p.type, p.category, p.planned_amount,
		       COALESCE((SELECT SUM(t.amount_base) FROM transactions t
		         WHERE t.user_id=p.user_id AND t.type=p.type
		           AND LOWER(TRIM(t.category))=LOWER(TRIM(p.category))
		           AND t.date >= DATE_TRUNC('month',p.month)
		           AND t.date < DATE_TRUNC('month',p.month)+INTERVAL '1 month'),0),
		       p.comments, p.created_at, p.updated_at
		FROM plans p
		WHERE p.user_id = $1 AND p.type = $2
		ORDER BY p.month DESC
	`

	rows, err := r.db.Query(ctx, query, userID, planType)
	if err != nil {
		return nil, fmt.Errorf("failed to query plans: %w", err)
	}
	defer rows.Close()

	var plans []*Plan
	for rows.Next() {
		plan := &Plan{}
		err := rows.Scan(
			&plan.ID, &plan.UserID, &plan.Month, &plan.Type, &plan.Category,
			&plan.PlannedAmount, &plan.ActualAmount, &plan.Comments, &plan.CreatedAt, &plan.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan plan: %w", err)
		}
		plans = append(plans, plan)
	}

	return plans, rows.Err()
}

// GetPlanSummary retrieves aggregated plan data for a month
func (r *repository) GetPlanSummary(ctx context.Context, userID int, month time.Time) (*PlanSummary, error) {
	query := `
		WITH plan_totals AS (
			SELECT
				COALESCE(SUM(planned_amount) FILTER (WHERE type='income'),0) income_planned,
				COALESCE(SUM(planned_amount) FILTER (WHERE type='expense'),0) expense_planned
			FROM plans
			WHERE user_id=$1 AND DATE_TRUNC('month',month)=DATE_TRUNC('month',$2::date)
		), transaction_totals AS (
			SELECT
				COALESCE(SUM(amount_base) FILTER (WHERE type='income'),0) income_actual,
				COALESCE(SUM(amount_base) FILTER (WHERE type='expense'),0) expense_actual
			FROM transactions
			WHERE user_id=$1 AND date>=DATE_TRUNC('month',$2::date)
			  AND date<DATE_TRUNC('month',$2::date)+INTERVAL '1 month'
		), unreconciled AS (
			SELECT COUNT(*) count, COALESCE(SUM(t.amount_base),0) amount
			FROM transactions t
			WHERE t.user_id=$1 AND t.date>=DATE_TRUNC('month',$2::date)
			  AND t.date<DATE_TRUNC('month',$2::date)+INTERVAL '1 month'
			  AND NOT EXISTS (
				SELECT 1 FROM plans p WHERE p.user_id=t.user_id AND p.type=t.type
				  AND DATE_TRUNC('month',p.month)=DATE_TRUNC('month',$2::date)
				  AND LOWER(TRIM(p.category))=LOWER(TRIM(t.category))
			  )
		)
		SELECT p.income_planned,t.income_actual,p.expense_planned,t.expense_actual,
		       u.count,u.amount,EXISTS(
		         SELECT 1 FROM month_closures mc
		         WHERE mc.user_id=$1 AND mc.month=TO_CHAR($2::date,'YYYY-MM') AND mc.status='closed'
		       )
		FROM plan_totals p CROSS JOIN transaction_totals t CROSS JOIN unreconciled u
	`

	summary := &PlanSummary{Month: month}
	var incomePlanned, incomeActual, expensePlanned, expenseActual float64

	err := r.db.QueryRow(ctx, query, userID, month).Scan(
		&incomePlanned, &incomeActual, &expensePlanned, &expenseActual,
		&summary.UnreconciledCount, &summary.UnreconciledAmount, &summary.IsClosed,
	)

	if err != nil && err != pgx.ErrNoRows {
		return nil, fmt.Errorf("failed to get summary: %w", err)
	}

	summary.IncomeTotal = incomePlanned
	summary.IncomeActual = incomeActual
	summary.ExpenseTotal = expensePlanned
	summary.ExpenseActual = expenseActual
	summary.BalancePlanned = incomePlanned - expensePlanned
	summary.BalanceActual = incomeActual - expenseActual

	// Get by category
	catQuery := `
		WITH plan_categories AS (
			SELECT MIN(category) category,type,LOWER(TRIM(category)) category_key,SUM(planned_amount) planned_amount
			FROM plans
			WHERE user_id=$1 AND DATE_TRUNC('month',month)=DATE_TRUNC('month',$2::date)
			GROUP BY type,LOWER(TRIM(category))
		), transaction_categories AS (
				SELECT type,LOWER(TRIM(category)) category_key,SUM(amount_base) actual_amount
			FROM transactions
			WHERE user_id=$1 AND date>=DATE_TRUNC('month',$2::date)
			  AND date<DATE_TRUNC('month',$2::date)+INTERVAL '1 month'
			GROUP BY type,LOWER(TRIM(category))
		)
		SELECT p.category,p.type,p.planned_amount,COALESCE(t.actual_amount,0)
		FROM plan_categories p
		LEFT JOIN transaction_categories t ON t.type=p.type AND t.category_key=p.category_key
		ORDER BY p.type,p.category
	`

	rows, err := r.db.Query(ctx, catQuery, userID, month)
	if err != nil {
		return nil, fmt.Errorf("failed to query categories: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var cat CategorySummary
		err := rows.Scan(&cat.Category, &cat.Type, &cat.PlannedAmount, &cat.ActualAmount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}
		cat.Variance = cat.ActualAmount - cat.PlannedAmount
		summary.Categories = append(summary.Categories, cat)
	}

	return summary, rows.Err()
}
