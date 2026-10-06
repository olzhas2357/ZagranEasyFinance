package monthclosure

import "time"

// MonthClosureStatus represents the status of a month closure
type MonthClosureStatus string

const (
	StatusDraft   MonthClosureStatus = "draft"
	StatusPending MonthClosureStatus = "pending"
	StatusClosed  MonthClosureStatus = "closed"
)

// MonthClosure represents a closed financial month
type MonthClosure struct {
	ID           int        `db:"id" json:"id"`
	UserID       int        `db:"user_id" json:"user_id"`
	Month        string     `db:"month" json:"month"` // Format: YYYY-MM
	Year         int        `db:"year" json:"year"`
	Status       string     `db:"status" json:"status"`
	TotalIncome  float64    `db:"total_income" json:"total_income"`
	TotalExpense float64    `db:"total_expense" json:"total_expense"`
	NetResult    float64    `db:"net_result" json:"net_result"`
	ClosedBy     int        `db:"closed_by" json:"closed_by"`
	ClosedAt     *time.Time `db:"closed_at" json:"closed_at"`
	Notes        string     `db:"notes" json:"notes"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`
}

// CreateMonthClosureRequest is the request payload for creating a month closure
type CreateMonthClosureRequest struct {
	Month string `json:"month" validate:"required"`
	Year  int    `json:"year" validate:"required"`
	Notes string `json:"notes"`
}

// CloseMonthRequest is the request payload for closing a month
type CloseMonthRequest struct {
	Notes string `json:"notes"`
}

// ClosePeriodRequest closes a selected month directly from Plan & Control.
type ClosePeriodRequest struct {
	Month        string `json:"month"`
	Notes        string `json:"notes"`
	CarryForward bool   `json:"carry_forward"`
}

// MonthReadiness describes everything that must be resolved before closing a period.
type MonthReadiness struct {
	Month              string  `json:"month"`
	MissingSalaries    int     `json:"missing_salaries"`
	UnpaidSalaries     int     `json:"unpaid_salaries"`
	UnreconciledCount  int     `json:"unreconciled_count"`
	UnreconciledAmount float64 `json:"unreconciled_amount"`
	PendingDocuments   int     `json:"pending_documents"`
	TransactionCount   int     `json:"transaction_count"`
	PlanCount          int     `json:"plan_count"`
	IsClosed           bool    `json:"is_closed"`
	CanClose           bool    `json:"can_close"`
}

// UpdateMonthClosureRequest is the request payload for updating a month closure
type UpdateMonthClosureRequest struct {
	Notes  *string `json:"notes"`
	Status *string `json:"status"`
}

// MonthClosureResponse is the response payload for a month closure
type MonthClosureResponse struct {
	ID           int        `json:"id"`
	Month        string     `json:"month"`
	Year         int        `json:"year"`
	Status       string     `json:"status"`
	TotalIncome  float64    `json:"total_income"`
	TotalExpense float64    `json:"total_expense"`
	NetResult    float64    `json:"net_result"`
	ClosedBy     int        `json:"closed_by"`
	ClosedAt     *time.Time `json:"closed_at"`
	Notes        string     `json:"notes"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// NewMonthClosureResponse converts a MonthClosure to MonthClosureResponse
func NewMonthClosureResponse(mc *MonthClosure) *MonthClosureResponse {
	return &MonthClosureResponse{
		ID:           mc.ID,
		Month:        mc.Month,
		Year:         mc.Year,
		Status:       mc.Status,
		TotalIncome:  mc.TotalIncome,
		TotalExpense: mc.TotalExpense,
		NetResult:    mc.NetResult,
		ClosedBy:     mc.ClosedBy,
		ClosedAt:     mc.ClosedAt,
		Notes:        mc.Notes,
		CreatedAt:    mc.CreatedAt,
		UpdatedAt:    mc.UpdatedAt,
	}
}

// MonthClosureFilter represents filter options for month closures
type MonthClosureFilter struct {
	Year   *int
	Status *string
	Limit  int
	Offset int
}
