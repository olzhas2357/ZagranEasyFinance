package plan

import "time"

// PlanType represents the type of plan (income or expense)
type PlanType string

const (
	TypeIncome  PlanType = "income"
	TypeExpense PlanType = "expense"
)

// Plan represents a budget plan for income or expense
type Plan struct {
	ID            int       `db:"id" json:"id"`
	UserID        int       `db:"user_id" json:"user_id"`
	Month         time.Time `db:"month" json:"month"`
	Type          PlanType  `db:"type" json:"type"`
	Category      string    `db:"category" json:"category"`
	PlannedAmount float64   `db:"planned_amount" json:"planned_amount"`
	ActualAmount  float64   `db:"actual_amount" json:"actual_amount"`
	Comments      string    `db:"comments" json:"comments"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}

// CreatePlanRequest is the request payload for creating a plan
type CreatePlanRequest struct {
	Month         time.Time `json:"month" validate:"required"`
	Type          PlanType  `json:"type" validate:"required"`
	Category      string    `json:"category" validate:"required"`
	PlannedAmount float64   `json:"planned_amount" validate:"required,gt=0"`
	Comments      string    `json:"comments"`
}

// UpdatePlanRequest is the request payload for updating a plan
type UpdatePlanRequest struct {
	Month         *time.Time `json:"month"`
	Type          *PlanType  `json:"type"`
	Category      *string    `json:"category"`
	PlannedAmount *float64   `json:"planned_amount"`
	ActualAmount  *float64   `json:"actual_amount"`
	Comments      *string    `json:"comments"`
}

// PlanResponse is the response payload for a plan
type PlanResponse struct {
	ID            int       `json:"id"`
	Month         time.Time `json:"month"`
	Type          PlanType  `json:"type"`
	Category      string    `json:"category"`
	PlannedAmount float64   `json:"planned_amount"`
	ActualAmount  float64   `json:"actual_amount"`
	Comments      string    `json:"comments"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// NewPlanResponse converts a Plan to PlanResponse
func NewPlanResponse(plan *Plan) *PlanResponse {
	return &PlanResponse{
		ID:            plan.ID,
		Month:         plan.Month,
		Type:          plan.Type,
		Category:      plan.Category,
		PlannedAmount: plan.PlannedAmount,
		ActualAmount:  plan.ActualAmount,
		Comments:      plan.Comments,
		CreatedAt:     plan.CreatedAt,
		UpdatedAt:     plan.UpdatedAt,
	}
}

// PlanFilter represents filter options for plans
type PlanFilter struct {
	Month    *time.Time
	Type     *PlanType
	Category *string
	Limit    int
	Offset   int
}

// PlanSummary represents aggregated plan data
type PlanSummary struct {
	Month              time.Time         `json:"month"`
	IncomeTotal        float64           `json:"income_total"`
	IncomeActual       float64           `json:"income_actual"`
	ExpenseTotal       float64           `json:"expense_total"`
	ExpenseActual      float64           `json:"expense_actual"`
	BalancePlanned     float64           `json:"balance_planned"`
	BalanceActual      float64           `json:"balance_actual"`
	UnreconciledCount  int               `json:"unreconciled_count"`
	UnreconciledAmount float64           `json:"unreconciled_amount"`
	IsClosed           bool              `json:"is_closed"`
	Categories         []CategorySummary `json:"categories"`
}

// CategorySummary represents summary by category
type CategorySummary struct {
	Category      string   `json:"category"`
	Type          PlanType `json:"type"`
	PlannedAmount float64  `json:"planned_amount"`
	ActualAmount  float64  `json:"actual_amount"`
	Variance      float64  `json:"variance"`
}
