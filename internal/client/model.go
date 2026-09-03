package client

import (
	"time"
)

// ClientStatus represents the status of a client
type ClientStatus string

const (
	StatusLead       ClientStatus = "lead"
	StatusInProgress ClientStatus = "in_progress"
	StatusCompleted  ClientStatus = "completed"
)

// Client represents a client entity
type Client struct {
	ID                 int          `db:"id" json:"id"`
	UserID             int          `db:"user_id" json:"user_id"`
	Name               string       `db:"name" json:"name"`
	Phone              string       `db:"phone" json:"phone"`
	Email              string       `db:"email" json:"email"`
	Service            string       `db:"service" json:"service"`
	ContractAmount     float64      `db:"contract_amount" json:"contract_amount"`
	InitialDeposit     float64      `db:"initial_deposit" json:"initial_deposit"`
	InitialDepositDate *time.Time   `db:"initial_deposit_date" json:"initial_deposit_date"`
	NextPaymentDate    *time.Time   `db:"next_payment_date" json:"next_payment_date"`
	Partner            string       `db:"partner" json:"partner"`
	PartnerCommission  float64      `db:"partner_commission" json:"partner_commission"`
	ManagerID          *int         `db:"manager_id" json:"manager_id"`
	Status             ClientStatus `db:"status" json:"status"`
	CreatedAt          time.Time    `db:"created_at" json:"created_at"`
	UpdatedAt          time.Time    `db:"updated_at" json:"updated_at"`
}

// CreateClientRequest is the request DTO for creating a client
type CreateClientRequest struct {
	Name               string       `json:"name" validate:"required"`
	Phone              string       `json:"phone"`
	Email              string       `json:"email"`
	Service            string       `json:"service"`
	ContractAmount     float64      `json:"contract_amount"`
	InitialDeposit     float64      `json:"initial_deposit"`
	InitialDepositDate *time.Time   `json:"initial_deposit_date"`
	NextPaymentDate    *time.Time   `json:"next_payment_date"`
	Partner            string       `json:"partner"`
	PartnerCommission  float64      `json:"partner_commission"`
	ManagerID          *int         `json:"manager_id"`
	Status             ClientStatus `json:"status"`
}

// UpdateClientRequest is the request DTO for updating a client
type UpdateClientRequest struct {
	Name               *string       `json:"name"`
	Phone              *string       `json:"phone"`
	Email              *string       `json:"email"`
	Service            *string       `json:"service"`
	ContractAmount     *float64      `json:"contract_amount"`
	InitialDeposit     *float64      `json:"initial_deposit"`
	InitialDepositDate *time.Time    `json:"initial_deposit_date"`
	NextPaymentDate    *time.Time    `json:"next_payment_date"`
	Partner            *string       `json:"partner"`
	PartnerCommission  *float64      `json:"partner_commission"`
	ManagerID          *int          `json:"manager_id"`
	Status             *ClientStatus `json:"status"`
}

// ClientResponse is the response DTO for a client
type ClientResponse struct {
	ID                 int          `json:"id"`
	Name               string       `json:"name"`
	Phone              string       `json:"phone"`
	Email              string       `json:"email"`
	Service            string       `json:"service"`
	ContractAmount     float64      `json:"contract_amount"`
	InitialDeposit     float64      `json:"initial_deposit"`
	InitialDepositDate *time.Time   `json:"initial_deposit_date"`
	NextPaymentDate    *time.Time   `json:"next_payment_date"`
	Partner            string       `json:"partner"`
	PartnerCommission  float64      `json:"partner_commission"`
	Status             ClientStatus `json:"status"`
	CreatedAt          time.Time    `json:"created_at"`
	UpdatedAt          time.Time    `json:"updated_at"`
}

// ClientFilter is used for filtering clients
type ClientFilter struct {
	Status ClientStatus `json:"status"`
	Limit  int          `json:"limit"`
	Offset int          `json:"offset"`
}

// KanbanBoard represents clients grouped by status for kanban view
type KanbanBoard struct {
	Leads      []ClientResponse `json:"leads"`
	InProgress []ClientResponse `json:"in_progress"`
	Completed  []ClientResponse `json:"completed"`
}

// NewClientResponse converts a Client to ClientResponse
func NewClientResponse(c *Client) *ClientResponse {
	return &ClientResponse{
		ID:                 c.ID,
		Name:               c.Name,
		Phone:              c.Phone,
		Email:              c.Email,
		Service:            c.Service,
		ContractAmount:     c.ContractAmount,
		InitialDeposit:     c.InitialDeposit,
		InitialDepositDate: c.InitialDepositDate,
		NextPaymentDate:    c.NextPaymentDate,
		Partner:            c.Partner,
		PartnerCommission:  c.PartnerCommission,
		Status:             c.Status,
		CreatedAt:          c.CreatedAt,
		UpdatedAt:          c.UpdatedAt,
	}
}
