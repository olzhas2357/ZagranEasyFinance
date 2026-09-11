package manager

import "time"

type Manager struct {
	ID                       int       `json:"id"`
	UserID                   int       `json:"user_id"`
	Name                     string    `json:"name"`
	Email                    string    `json:"email"`
	Phone                    string    `json:"phone"`
	CommissionPercentDefault float64   `json:"commission_percent_default"`
	IsActive                 bool      `json:"is_active"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

type CreateManagerRequest struct {
	Name                     string  `json:"name"`
	Email                    string  `json:"email"`
	Phone                    string  `json:"phone"`
	CommissionPercentDefault float64 `json:"commission_percent_default"`
}

type UpdateManagerRequest struct {
	Name                     *string  `json:"name"`
	Email                    *string  `json:"email"`
	Phone                    *string  `json:"phone"`
	CommissionPercentDefault *float64 `json:"commission_percent_default"`
	IsActive                 *bool    `json:"is_active"`
}
