package client

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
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
	AttachReceipt(ctx context.Context, userID int, clientID int, header *multipart.FileHeader, file multipart.File) error
	OpenReceipt(ctx context.Context, userID int, clientID int) (*ClientReceipt, *os.File, error)
	GetReceipts(ctx context.Context, userID int) ([]ClientReceiptResponse, error)
}

// service implements Service
type service struct {
	repo    Repository
	baseDir string
}

// NewService creates a new client service. The optional base directory keeps
// compatibility with callers that do not configure file uploads explicitly.
func NewService(repo Repository, baseDirs ...string) Service {
	baseDir := "./uploads"
	if len(baseDirs) > 0 && baseDirs[0] != "" {
		baseDir = baseDirs[0]
	}
	return &service{repo: repo, baseDir: baseDir}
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

func (s *service) AttachReceipt(ctx context.Context, userID int, clientID int, header *multipart.FileHeader, file multipart.File) error {
	if _, err := s.repo.GetClientByID(ctx, clientID, userID); err != nil {
		return err
	}
	if header.Size <= 0 {
		return fmt.Errorf("receipt file is empty")
	}
	if header.Size > MaxReceiptFileSize {
		return fmt.Errorf("receipt exceeds the 10MB size limit")
	}
	mimeType := header.Header.Get("Content-Type")
	if !AllowedReceiptMimeTypes[mimeType] {
		return fmt.Errorf("unsupported receipt type: use PDF, JPEG, PNG or WEBP")
	}

	receiptDir := filepath.Join(s.baseDir, "client-receipts")
	if err := os.MkdirAll(receiptDir, 0o755); err != nil {
		return fmt.Errorf("failed to prepare receipt storage: %w", err)
	}
	tokenBytes := make([]byte, 16)
	if _, err := rand.Read(tokenBytes); err != nil {
		return fmt.Errorf("failed to generate receipt name: %w", err)
	}
	storedPath := filepath.Join(receiptDir, hex.EncodeToString(tokenBytes)+filepath.Ext(header.Filename))
	dst, err := os.OpenFile(storedPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("failed to create receipt file: %w", err)
	}
	written, copyErr := io.Copy(dst, file)
	closeErr := dst.Close()
	if copyErr != nil {
		os.Remove(storedPath)
		return fmt.Errorf("failed to save receipt: %w", copyErr)
	}
	if closeErr != nil {
		os.Remove(storedPath)
		return fmt.Errorf("failed to close receipt file: %w", closeErr)
	}

	previous, _ := s.repo.GetReceipt(ctx, userID, clientID)
	receipt := &ClientReceipt{
		ClientID: clientID,
		UserID:   userID,
		FileName: header.Filename,
		FilePath: storedPath,
		FileSize: written,
		MimeType: mimeType,
	}
	if err := s.repo.UpsertReceipt(ctx, receipt); err != nil {
		os.Remove(storedPath)
		return err
	}
	if previous != nil && previous.FilePath != storedPath {
		os.Remove(previous.FilePath)
	}
	return nil
}

func (s *service) OpenReceipt(ctx context.Context, userID int, clientID int) (*ClientReceipt, *os.File, error) {
	receipt, err := s.repo.GetReceipt(ctx, userID, clientID)
	if err != nil {
		return nil, nil, err
	}
	file, err := os.Open(receipt.FilePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open receipt: %w", err)
	}
	return receipt, file, nil
}

func (s *service) GetReceipts(ctx context.Context, userID int) ([]ClientReceiptResponse, error) {
	return s.repo.GetReceipts(ctx, userID)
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
