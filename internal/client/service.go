package client

import (
	"context"
	"fmt"
)

// Service defines the business logic for clients
type Service interface {
	CreateClient(ctx context.Context, userID int, req *CreateClientRequest) (*ClientResponse, error)
	GetClient(ctx context.Context, userID int, id int) (*ClientResponse, error)
	GetClients(ctx context.Context, userID int, filter *ClientFilter) ([]*ClientResponse, error)
	UpdateClient(ctx context.Context, userID int, id int, req *UpdateClientRequest) (*ClientResponse, error)
	DeleteClient(ctx context.Context, userID int, id int) error
	GetKanbanBoard(ctx context.Context, userID int) (*KanbanBoard, error)
	UpdateClientStage(ctx context.Context, userID int, id int, req *UpdateClientStageRequest) (*ClientResponse, error)
	AssignClientManager(ctx context.Context, userID int, id int, req *AssignClientManagerRequest) (*ClientResponse, error)
}

// service implements Service
type service struct {
	repo Repository
}

// NewService creates a new client service
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// CreateClient creates a new client
func (s *service) CreateClient(ctx context.Context, userID int, req *CreateClientRequest) (*ClientResponse, error) {
	// Validate required fields
	if req.Name == "" {
		return nil, fmt.Errorf("client name is required")
	}

	// Set default status if not provided
	if req.Status == "" {
		req.Status = StatusLead
	}
	if req.Funnel == "" {
		req.Funnel = FunnelSales
	}
	if req.StageID == 0 {
		req.StageID = 1
	}

	client, err := s.repo.CreateClient(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	return NewClientResponse(client), nil
}

// GetClient retrieves a client by ID
func (s *service) GetClient(ctx context.Context, userID int, id int) (*ClientResponse, error) {
	client, err := s.repo.GetClientByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	return NewClientResponse(client), nil
}

// GetClients retrieves all clients for a user
func (s *service) GetClients(ctx context.Context, userID int, filter *ClientFilter) ([]*ClientResponse, error) {
	if filter == nil {
		filter = &ClientFilter{Limit: 100, Offset: 0}
	}

	clients, err := s.repo.GetClients(ctx, userID, filter)
	if err != nil {
		return nil, err
	}

	var responses []*ClientResponse
	for _, client := range clients {
		responses = append(responses, NewClientResponse(client))
	}

	return responses, nil
}

// UpdateClient updates an existing client
func (s *service) UpdateClient(ctx context.Context, userID int, id int, req *UpdateClientRequest) (*ClientResponse, error) {
	// Verify client exists first
	_, err := s.repo.GetClientByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	client, err := s.repo.UpdateClient(ctx, id, userID, req)
	if err != nil {
		return nil, err
	}

	return NewClientResponse(client), nil
}

// DeleteClient deletes a client
func (s *service) DeleteClient(ctx context.Context, userID int, id int) error {
	return s.repo.DeleteClient(ctx, id, userID)
}

func (s *service) UpdateClientStage(ctx context.Context, userID int, id int, req *UpdateClientStageRequest) (*ClientResponse, error) {
	if !IsValidStage(req.Funnel, req.StageID) {
		return nil, fmt.Errorf("invalid stage_id for funnel %q", req.Funnel)
	}
	client, err := s.repo.UpdateClientStage(ctx, userID, id, req)
	if err != nil {
		return nil, err
	}
	return NewClientResponse(client), nil
}

func (s *service) AssignClientManager(ctx context.Context, userID int, id int, req *AssignClientManagerRequest) (*ClientResponse, error) {
	if req.CommissionPercent != nil && (*req.CommissionPercent < 0 || *req.CommissionPercent > 100) {
		return nil, fmt.Errorf("commission percent must be between 0 and 100")
	}
	client, err := s.repo.AssignClientManager(ctx, userID, id, req)
	if err != nil {
		return nil, err
	}
	return NewClientResponse(client), nil
}

// GetKanbanBoard retrieves clients grouped by status for kanban view
func (s *service) GetKanbanBoard(ctx context.Context, userID int) (*KanbanBoard, error) {
	leads, err := s.repo.GetClientsByStatus(ctx, userID, StatusLead)
	if err != nil {
		return nil, err
	}

	inProgress, err := s.repo.GetClientsByStatus(ctx, userID, StatusInProgress)
	if err != nil {
		return nil, err
	}

	completed, err := s.repo.GetClientsByStatus(ctx, userID, StatusCompleted)
	if err != nil {
		return nil, err
	}

	board := &KanbanBoard{
		Leads:      make([]ClientResponse, 0),
		InProgress: make([]ClientResponse, 0),
		Completed:  make([]ClientResponse, 0),
	}

	for _, client := range leads {
		board.Leads = append(board.Leads, *NewClientResponse(client))
	}

	for _, client := range inProgress {
		board.InProgress = append(board.InProgress, *NewClientResponse(client))
	}

	for _, client := range completed {
		board.Completed = append(board.Completed, *NewClientResponse(client))
	}

	return board, nil
}
