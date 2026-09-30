package client

import (
	"time"
)

const MaxReceiptFileSize = 10 << 20

var AllowedReceiptMimeTypes = map[string]bool{
	"application/pdf": true,
	"image/jpeg":      true,
	"image/png":       true,
	"image/webp":      true,
}

// ClientStatus represents the status of a client
type ClientStatus string
type Funnel string

const (
	FunnelSales   Funnel = "sales"
	FunnelSupport Funnel = "support"
)

var funnelStageCounts = map[Funnel]int{FunnelSales: 5, FunnelSupport: 6}

func IsValidStage(funnel Funnel, stageID int) bool {
	return stageID >= 1 && stageID <= funnelStageCounts[funnel]
}

const (
	StatusLead       ClientStatus = "lead"
	StatusInProgress ClientStatus = "in_progress"
	StatusCompleted  ClientStatus = "completed"
)

// Client represents a client entity
type Client struct {
	ID                   int          `db:"id" json:"id"`
	UserID               int          `db:"user_id" json:"user_id"`
	Name                 string       `db:"name" json:"name"`
	Phone                string       `db:"phone" json:"phone"`
	Email                string       `db:"email" json:"email"`
	Service              string       `db:"service" json:"service"`
	ContractAmount       float64      `db:"contract_amount" json:"contract_amount"`
	InitialDeposit       float64      `db:"initial_deposit" json:"initial_deposit"`
	InitialDepositDate   *time.Time   `db:"initial_deposit_date" json:"initial_deposit_date"`
	NextPaymentDate      *time.Time   `db:"next_payment_date" json:"next_payment_date"`
	Partner              string       `db:"partner" json:"partner"`
	PartnerCommission    float64      `db:"partner_commission" json:"partner_commission"`
	ManagerID            *int         `db:"manager_id" json:"manager_id"`
	ResponsibleManagerID *int         `db:"responsible_manager_id" json:"responsible_manager_id"`
	CommissionPercent    *float64     `db:"commission_percent" json:"commission_percent"`
	Funnel               Funnel       `db:"funnel" json:"funnel"`
	StageID              int          `db:"stage_id" json:"stage_id"`
	Status               ClientStatus `db:"status" json:"status"`
	CreatedAt            time.Time    `db:"created_at" json:"created_at"`
	UpdatedAt            time.Time    `db:"updated_at" json:"updated_at"`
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
	Funnel             Funnel       `json:"funnel"`
	StageID            int          `json:"stage_id"`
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

type UpdateClientStageRequest struct {
	Funnel  Funnel `json:"funnel"`
	StageID int    `json:"stage_id"`
}

type AssignClientManagerRequest struct {
	ManagerID         *int     `json:"manager_id"`
	CommissionPercent *float64 `json:"commission_percent"`
}

type ClientReceipt struct {
	ID        int
	ClientID  int
	UserID    int
	FileName  string
	FilePath  string
	FileSize  int64
	MimeType  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ClientReceiptResponse struct {
	ClientID int    `json:"client_id"`
	FileName string `json:"file_name"`
}

// ClientResponse is the response DTO for a client
type ClientResponse struct {
	ID                   int          `json:"id"`
	Name                 string       `json:"name"`
	Phone                string       `json:"phone"`
	Email                string       `json:"email"`
	Service              string       `json:"service"`
	ContractAmount       float64      `json:"contract_amount"`
	InitialDeposit       float64      `json:"initial_deposit"`
	InitialDepositDate   *time.Time   `json:"initial_deposit_date"`
	NextPaymentDate      *time.Time   `json:"next_payment_date"`
	Partner              string       `json:"partner"`
	PartnerCommission    float64      `json:"partner_commission"`
	ResponsibleManagerID *int         `json:"responsible_manager_id,omitempty"`
	CommissionPercent    *float64     `json:"commission_percent,omitempty"`
	Funnel               Funnel       `json:"funnel"`
	StageID              int          `json:"stage_id"`
	Status               ClientStatus `json:"status"`
	CreatedAt            time.Time    `json:"created_at"`
	UpdatedAt            time.Time    `json:"updated_at"`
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
		ID:                   c.ID,
		Name:                 c.Name,
		Phone:                c.Phone,
		Email:                c.Email,
		Service:              c.Service,
		ContractAmount:       c.ContractAmount,
		InitialDeposit:       c.InitialDeposit,
		InitialDepositDate:   c.InitialDepositDate,
		NextPaymentDate:      c.NextPaymentDate,
		Partner:              c.Partner,
		PartnerCommission:    c.PartnerCommission,
		ResponsibleManagerID: c.ResponsibleManagerID,
		CommissionPercent:    c.CommissionPercent,
		Funnel:               c.Funnel,
		StageID:              c.StageID,
		Status:               c.Status,
		CreatedAt:            c.CreatedAt,
		UpdatedAt:            c.UpdatedAt,
	}
}
