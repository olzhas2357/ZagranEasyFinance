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
	UpdateClientStage(ctx context.Context, userID int, id int, req *UpdateClientStageRequest) (*Client, error)
	AssignClientManager(ctx context.Context, userID int, id int, req *AssignClientManagerRequest) (*Client, error)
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
		Funnel:             req.Funnel,
		StageID:            req.StageID,
		Status:             req.Status,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	query := `
		INSERT INTO clients (user_id, name, phone, email, service, contract_amount,
		                     initial_deposit, initial_deposit_date, next_payment_date,
		                     partner, partner_commission, manager_id, funnel, stage_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING id
	`

	err := r.db.QueryRow(ctx, query,
		client.UserID, client.Name, client.Phone, client.Email, client.Service,
		client.ContractAmount, client.InitialDeposit, client.InitialDepositDate,
		client.NextPaymentDate, client.Partner, client.PartnerCommission,
		client.ManagerID, client.Funnel, client.StageID, client.Status, client.CreatedAt, client.UpdatedAt,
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
		       partner, partner_commission, manager_id, responsible_manager_id, commission_percent, funnel, stage_id, status, created_at, updated_at
		FROM clients
		WHERE id = $1 AND user_id = $2
	`

	err := r.db.QueryRow(ctx, query, id, userID).Scan(
		&client.ID, &client.UserID, &client.Name, &client.Phone, &client.Email,
		&client.Service, &client.ContractAmount, &client.InitialDeposit,
		&client.InitialDepositDate, &client.NextPaymentDate, &client.Partner,
		&client.PartnerCommission, &client.ManagerID, &client.ResponsibleManagerID, &client.CommissionPercent, &client.Funnel, &client.StageID, &client.Status,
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
		       partner, partner_commission, manager_id, responsible_manager_id, commission_percent, funnel, stage_id, status, created_at, updated_at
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
			&client.PartnerCommission, &client.ManagerID, &client.ResponsibleManagerID, &client.CommissionPercent, &client.Funnel, &client.StageID, &client.Status,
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
		          partner, partner_commission, manager_id, responsible_manager_id, commission_percent, funnel, stage_id, status, created_at, updated_at
	`, strings.Join(updates, ", "))

	client := &Client{}
	err := r.db.QueryRow(ctx, query, args...).Scan(
		&client.ID, &client.UserID, &client.Name, &client.Phone, &client.Email,
		&client.Service, &client.ContractAmount, &client.InitialDeposit,
		&client.InitialDepositDate, &client.NextPaymentDate, &client.Partner,
		&client.PartnerCommission, &client.ManagerID, &client.ResponsibleManagerID, &client.CommissionPercent, &client.Funnel, &client.StageID, &client.Status,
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
		       partner, partner_commission, manager_id, responsible_manager_id, commission_percent, funnel, stage_id, status, created_at, updated_at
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
			&client.PartnerCommission, &client.ManagerID, &client.ResponsibleManagerID, &client.CommissionPercent, &client.Funnel, &client.StageID, &client.Status,
			&client.CreatedAt, &client.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan client: %w", err)
		}
		clients = append(clients, client)
	}

	return clients, rows.Err()
}

func (r *repository) UpdateClientStage(ctx context.Context, userID int, id int, req *UpdateClientStageRequest) (*Client, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin stage update: %w", err)
	}
	defer tx.Rollback(ctx)

	var fromFunnel Funnel
	var fromStage int
	var client Client
	if err := tx.QueryRow(ctx, "SELECT funnel, stage_id FROM clients WHERE id = $1 AND user_id = $2", id, userID).Scan(&fromFunnel, &fromStage); err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("client not found")
		}
		return nil, fmt.Errorf("failed to read previous client stage: %w", err)
	}
	query := `
		UPDATE clients
		SET funnel = $3, stage_id = $4, updated_at = NOW()
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, name, phone, email, service, contract_amount,
		          initial_deposit, initial_deposit_date, next_payment_date,
		          partner, partner_commission, manager_id, responsible_manager_id, commission_percent, funnel, stage_id, status,
		          created_at, updated_at`
	err = tx.QueryRow(ctx, query, id, userID, req.Funnel, req.StageID).Scan(
		&client.ID, &client.UserID, &client.Name, &client.Phone, &client.Email,
		&client.Service, &client.ContractAmount, &client.InitialDeposit,
		&client.InitialDepositDate, &client.NextPaymentDate, &client.Partner,
		&client.PartnerCommission, &client.ManagerID, &client.ResponsibleManagerID, &client.CommissionPercent, &client.Funnel, &client.StageID,
		&client.Status, &client.CreatedAt, &client.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("client not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to update client stage: %w", err)
	}

	_, err = tx.Exec(ctx, `INSERT INTO clients_stage_history
		(client_id, from_funnel, from_stage, to_funnel, to_stage, changed_by)
		VALUES ($1, $2, $3, $4, $5, $6)`, id, fromFunnel, fromStage, req.Funnel, req.StageID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to record stage history: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit stage update: %w", err)
	}
	return &client, nil
}

func (r *repository) AssignClientManager(ctx context.Context, userID int, id int, req *AssignClientManagerRequest) (*Client, error) {
	var client Client
	query := `
		UPDATE clients AS c
		SET responsible_manager_id = $3, commission_percent = $4, updated_at = NOW()
		WHERE c.id = $1 AND c.user_id = $2
		  AND ($3::int IS NULL OR EXISTS (
			SELECT 1 FROM managers m WHERE m.id = $3 AND m.user_id = $2
		  ))
		RETURNING c.id, c.user_id, c.name, c.phone, c.email, c.service, c.contract_amount,
		          c.initial_deposit, c.initial_deposit_date, c.next_payment_date,
		          c.partner, c.partner_commission, c.manager_id, c.responsible_manager_id,
		          c.commission_percent, c.funnel, c.stage_id, c.status, c.created_at, c.updated_at`
	err := r.db.QueryRow(ctx, query, id, userID, req.ManagerID, req.CommissionPercent).Scan(
		&client.ID, &client.UserID, &client.Name, &client.Phone, &client.Email,
		&client.Service, &client.ContractAmount, &client.InitialDeposit,
		&client.InitialDepositDate, &client.NextPaymentDate, &client.Partner,
		&client.PartnerCommission, &client.ManagerID, &client.ResponsibleManagerID,
		&client.CommissionPercent, &client.Funnel, &client.StageID, &client.Status,
		&client.CreatedAt, &client.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("client or manager not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to assign client manager: %w", err)
	}
	return &client, nil
}
