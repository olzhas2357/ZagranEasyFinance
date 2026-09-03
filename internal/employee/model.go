package employee

import (
	"time"
)

// EmployeeRole represents the role of an employee
type EmployeeRole string

const (
	RoleStaff   EmployeeRole = "staff"
	RoleManager EmployeeRole = "manager"
	RoleAdmin   EmployeeRole = "admin"
)

// EmployeeStatus represents the status of an employee
type EmployeeStatus string

const (
	StatusActive   EmployeeStatus = "active"
	StatusInactive EmployeeStatus = "inactive"
	StatusOnLeave  EmployeeStatus = "on_leave"
)

// Employee represents an employee entity
type Employee struct {
	ID            int            `db:"id" json:"id"`
	UserID        int            `db:"user_id" json:"user_id"`
	Name          string         `db:"name" json:"name"`
	Email         string         `db:"email" json:"email"`
	Position      string         `db:"position" json:"position"`
	Role          EmployeeRole   `db:"role" json:"role"`
	HireDate      *time.Time     `db:"hire_date" json:"hire_date"`
	DefaultSalary float64        `db:"default_salary" json:"default_salary"`
	Status        EmployeeStatus `db:"status" json:"status"`
	CreatedAt     time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time      `db:"updated_at" json:"updated_at"`
}

// CreateEmployeeRequest is the request DTO for creating an employee
type CreateEmployeeRequest struct {
	Name          string         `json:"name" validate:"required"`
	Email         string         `json:"email"`
	Position      string         `json:"position"`
	Role          EmployeeRole   `json:"role"`
	HireDate      *time.Time     `json:"hire_date"`
	DefaultSalary float64        `json:"default_salary"`
	Status        EmployeeStatus `json:"status"`
}

// UpdateEmployeeRequest is the request DTO for updating an employee
type UpdateEmployeeRequest struct {
	Name          *string         `json:"name"`
	Email         *string         `json:"email"`
	Position      *string         `json:"position"`
	Role          *EmployeeRole   `json:"role"`
	HireDate      *time.Time      `json:"hire_date"`
	DefaultSalary *float64        `json:"default_salary"`
	Status        *EmployeeStatus `json:"status"`
}

// EmployeeResponse is the response DTO for an employee
type EmployeeResponse struct {
	ID            int            `json:"id"`
	Name          string         `json:"name"`
	Email         string         `json:"email"`
	Position      string         `json:"position"`
	Role          EmployeeRole   `json:"role"`
	HireDate      *time.Time     `json:"hire_date"`
	DefaultSalary float64        `json:"default_salary"`
	Status        EmployeeStatus `json:"status"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// EmployeeFilter is used for filtering employees
type EmployeeFilter struct {
	Status EmployeeStatus `json:"status"`
	Role   EmployeeRole   `json:"role"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

// NewEmployeeResponse converts an Employee to EmployeeResponse
func NewEmployeeResponse(e *Employee) *EmployeeResponse {
	return &EmployeeResponse{
		ID:            e.ID,
		Name:          e.Name,
		Email:         e.Email,
		Position:      e.Position,
		Role:          e.Role,
		HireDate:      e.HireDate,
		DefaultSalary: e.DefaultSalary,
		Status:        e.Status,
		CreatedAt:     e.CreatedAt,
		UpdatedAt:     e.UpdatedAt,
	}
}
