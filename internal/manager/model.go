package manager

import "time"

type Manager struct {
	ID                       int       `json:"id"`
	UserID                   int       `json:"user_id"`
	Name                     string    `json:"name"`
	Email                    string    `json:"email"`
	Phone                    string    `json:"phone"`
	FixedSalary              float64   `json:"fixed_salary"`
	CommissionPercentDefault float64   `json:"commission_percent_default"`
	IsActive                 bool      `json:"is_active"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

type CreateManagerRequest struct {
	Name                     string  `json:"name"`
	Email                    string  `json:"email"`
	Phone                    string  `json:"phone"`
	FixedSalary              float64 `json:"fixed_salary"`
	CommissionPercentDefault float64 `json:"commission_percent_default"`
}

type UpdateManagerRequest struct {
	Name                     *string  `json:"name"`
	Email                    *string  `json:"email"`
	Phone                    *string  `json:"phone"`
	FixedSalary              *float64 `json:"fixed_salary"`
	CommissionPercentDefault *float64 `json:"commission_percent_default"`
	IsActive                 *bool    `json:"is_active"`
}

// ManagerSalaryReport summarizes a manager's earnings: a fixed base salary plus
// a commission percentage applied to the total amount actually paid by their clients.
type ManagerSalaryReport struct {
	ManagerID         int     `json:"manager_id"`
	Name              string  `json:"name"`
	FixedSalary       float64 `json:"fixed_salary"`
	ClientCount       int     `json:"client_count"`
	TotalPaid         float64 `json:"total_paid"`
	CommissionPercent float64 `json:"commission_percent"`
	CommissionAmount  float64 `json:"commission_amount"`
	TotalSalary       float64 `json:"total_salary"`
}

type PaymentSummary struct {
	ManagerID           int     `json:"manager_id"`
	Name                string  `json:"name"`
	ClientCount         int     `json:"client_count"`
	ContractAmount      float64 `json:"contract_amount"`
	InitialDeposits     float64 `json:"initial_deposits"`
	InstallmentPayments float64 `json:"installment_payments"`
	TotalPaid           float64 `json:"total_paid"`
	Remaining           float64 `json:"remaining"`
}

type Notification struct {
	ID          int        `json:"id"`
	ManagerID   int        `json:"manager_id"`
	ManagerName string     `json:"manager_name"`
	ClientID    int        `json:"client_id"`
	ClientName  string     `json:"client_name"`
	Kind        string     `json:"kind"`
	Amount      float64    `json:"amount"`
	OccurredAt  time.Time  `json:"occurred_at"`
	ReadAt      *time.Time `json:"read_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type MonthlyPlan struct {
	ManagerID      int     `json:"manager_id"`
	Name           string  `json:"name"`
	Month          string  `json:"month"`
	PlannedRevenue float64 `json:"planned_revenue"`
	ActualRevenue  float64 `json:"actual_revenue"`
	PlannedClients int     `json:"planned_clients"`
	ActualClients  int     `json:"actual_clients"`
	PlannedSales   int     `json:"planned_sales"`
	ActualSales    int     `json:"actual_sales"`
}

type UpdateMonthlyPlanRequest struct {
	Month          string  `json:"month"`
	PlannedRevenue float64 `json:"planned_revenue"`
	PlannedClients int     `json:"planned_clients"`
	PlannedSales   int     `json:"planned_sales"`
}
