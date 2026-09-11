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
