package client

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines the data access layer for clients
type Repository interface {
	CreateClient(ctx context.Context, userID int, req *CreateClientRequest) (*Client, error)
	GetClientByID(ctx context.Context, id int, userID int) (*Client, error)
	GetClients(ctx context.Context, userID int, filter *ClientFilter) ([]*Client, error)
	UpdateClient(ctx context.Context, id int, userID int, req *UpdateClientRequest) (*Client, error)
	DeleteClient(ctx context.Context, id int, userID int) error
	GetClientsByStatus(ctx context.Context, userID int, status ClientStatus) ([]*Client, error)
}

// repository implements Repository
type repository struct {
	db *pgxpool.Pool
}

// NewRepository creates a new client repository
func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

// CreateClient creates a new client
func (r *repository) CreateClient(ctx context.Context, userID int, req *CreateClientRequest) (*Client, error) {
	client := &Client{
		UserID:             userID,
		Name:               req.Name,
		Phone:              req.Phone,
		Email:              req.Email,
		Service:            req.Service,
		ContractAmount:     req.ContractAmount,
		InitialDeposit:     req.InitialDeposit,
		InitialDepositDate: req.InitialDepositDate,
		NextPaymentDate:    req.NextPaymentDate,
		Partner:            req.Partner,
		PartnerCommission:  req.PartnerCommission,
		ManagerID:          req.ManagerID,
		Status:             req.Status,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	query := `
		INSERT INTO clients (user_id, name, phone, email, service, contract_amount,
		                     initial_deposit, initial_deposit_date, next_payment_date,
		                     partner, partner_commission, manager_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING id
	`

	err := r.db.QueryRow(ctx, query,
		client.UserID, client.Name, client.Phone, client.Email, client.Service,
		client.ContractAmount, client.InitialDeposit, client.InitialDepositDate,
		client.NextPaymentDate, client.Partner, client.PartnerCommission,
		client.ManagerID, client.Status, client.CreatedAt, client.UpdatedAt,
	).Scan(&client.ID)

	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}

	return client, nil
}

// GetClientByID retrieves a client by ID
func (r *repository) GetClientByID(ctx context.Context, id int, userID int) (*Client, error) {
	client := &Client{}

	query := `
		SELECT id, user_id, name, phone, email, service, contract_amount,
		       initial_deposit, initial_deposit_date, next_payment_date,
		       partner, partner_commission, manager_id, status, created_at, updated_at
		FROM clients
		WHERE id = $1 AND user_id = $2
	`

	err := r.db.QueryRow(ctx, query, id, userID).Scan(
		&client.ID, &client.UserID, &client.Name, &client.Phone, &client.Email,
		&client.Service, &client.ContractAmount, &client.InitialDeposit,
		&client.InitialDepositDate, &client.NextPaymentDate, &client.Partner,
		&client.PartnerCommission, &client.ManagerID, &client.Status,
		&client.CreatedAt, &client.UpdatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("client not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get client: %w", err)
	}

	return client, nil
}

// GetClients retrieves clients with filters
func (r *repository) GetClients(ctx context.Context, userID int, filter *ClientFilter) ([]*Client, error) {
	if filter == nil {
		filter = &ClientFilter{Limit: 100, Offset: 0}
	}

	query := `
		SELECT id, user_id, name, phone, email, service, contract_amount,
		       initial_deposit, initial_deposit_date, next_payment_date,
		       partner, partner_commission, manager_id, status, created_at, updated_at
		FROM clients
		WHERE user_id = $1
	`

	args := []interface{}{userID}
	argCount := 2

	if filter.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, filter.Status)
		argCount++
	}

	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get clients: %w", err)
	}
	defer rows.Close()

	var clients []*Client
	for rows.Next() {
		client := &Client{}
		err := rows.Scan(
			&client.ID, &client.UserID, &client.Name, &client.Phone, &client.Email,
			&client.Service, &client.ContractAmount, &client.InitialDeposit,
			&client.InitialDepositDate, &client.NextPaymentDate, &client.Partner,
			&client.PartnerCommission, &client.ManagerID, &client.Status,
			&client.CreatedAt, &client.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan client: %w", err)
		}
		clients = append(clients, client)
	}

	return clients, rows.Err()
}

// UpdateClient updates an existing client
func (r *repository) UpdateClient(ctx context.Context, id int, userID int, req *UpdateClientRequest) (*Client, error) {
	updates := []string{}
	args := []interface{}{userID, id}
	argCount := 3

	if req.Name != nil {
		updates = append(updates, fmt.Sprintf("name = $%d", argCount))
		args = append(args, *req.Name)
		argCount++
	}
	if req.Phone != nil {
		updates = append(updates, fmt.Sprintf("phone = $%d", argCount))
		args = append(args, *req.Phone)
		argCount++
	}
	if req.Email != nil {
		updates = append(updates, fmt.Sprintf("email = $%d", argCount))
		args = append(args, *req.Email)
		argCount++
	}
	if req.Service != nil {
		updates = append(updates, fmt.Sprintf("service = $%d", argCount))
		args = append(args, *req.Service)
		argCount++
	}
	if req.ContractAmount != nil {
		updates = append(updates, fmt.Sprintf("contract_amount = $%d", argCount))
		args = append(args, *req.ContractAmount)
		argCount++
	}
	if req.InitialDeposit != nil {
		updates = append(updates, fmt.Sprintf("initial_deposit = $%d", argCount))
		args = append(args, *req.InitialDeposit)
		argCount++
	}
	if req.InitialDepositDate != nil {
		updates = append(updates, fmt.Sprintf("initial_deposit_date = $%d", argCount))
		args = append(args, req.InitialDepositDate)
		argCount++
	}
	if req.NextPaymentDate != nil {
		updates = append(updates, fmt.Sprintf("next_payment_date = $%d", argCount))
		args = append(args, req.NextPaymentDate)
		argCount++
	}
	if req.Partner != nil {
		updates = append(updates, fmt.Sprintf("partner = $%d", argCount))
		args = append(args, *req.Partner)
		argCount++
	}
	if req.PartnerCommission != nil {
		updates = append(updates, fmt.Sprintf("partner_commission = $%d", argCount))
		args = append(args, *req.PartnerCommission)
		argCount++
	}
	if req.Status != nil {
		updates = append(updates, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *req.Status)
		argCount++
	}

	updates = append(updates, fmt.Sprintf("updated_at = $%d", argCount))
	args = append(args, time.Now())

	query := fmt.Sprintf(`
		UPDATE clients
		SET %s
		WHERE id = $2 AND user_id = $1
		RETURNING id, user_id, name, phone, email, service, contract_amount,
		          initial_deposit, initial_deposit_date, next_payment_date,
		          partner, partner_commission, manager_id, status, created_at, updated_at
	`, strings.Join(updates, ", "))

	client := &Client{}
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&client.ID, &client.UserID, &client.Name, &client.Phone, &client.Email,
		&client.Service, &client.ContractAmount, &client.InitialDeposit,
		&client.InitialDepositDate, &client.NextPaymentDate, &client.Partner,
		&client.PartnerCommission, &client.ManagerID, &client.Status,
		&client.CreatedAt, &client.UpdatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("client not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to update client: %w", err)
	}

	return client, nil
}

// DeleteClient deletes a client
func (r *repository) DeleteClient(ctx context.Context, id int, userID int) error {
	query := "DELETE FROM clients WHERE id = $1 AND user_id = $2"

	result, err := r.db.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("failed to delete client: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("client not found")
	}

	return nil
}

// GetClientsByStatus retrieves clients filtered by status
func (r *repository) GetClientsByStatus(ctx context.Context, userID int, status ClientStatus) ([]*Client, error) {
	query := `
		SELECT id, user_id, name, phone, email, service, contract_amount,
		       initial_deposit, initial_deposit_date, next_payment_date,
		       partner, partner_commission, manager_id, status, created_at, updated_at
		FROM clients
		WHERE user_id = $1 AND status = $2
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query, userID, status)
	if err != nil {
		return nil, fmt.Errorf("failed to get clients by status: %w", err)
	}
	defer rows.Close()

	var clients []*Client
	for rows.Next() {
		client := &Client{}
		err := rows.Scan(
			&client.ID, &client.UserID, &client.Name, &client.Phone, &client.Email,
			&client.Service, &client.ContractAmount, &client.InitialDeposit,
			&client.InitialDepositDate, &client.NextPaymentDate, &client.Partner,
			&client.PartnerCommission, &client.ManagerID, &client.Status,
			&client.CreatedAt, &client.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan client: %w", err)
		}
		clients = append(clients, client)
	}

	return clients, rows.Err()
}
