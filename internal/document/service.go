package document

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
)

// ErrValidation marks errors caused by invalid input or business-rule violations
// (as opposed to infrastructure failures like a database or filesystem error).
// Handlers use this to return 400 for the former and 500 for the latter.
var ErrValidation = errors.New("validation")

func validationErrorf(format string, args ...interface{}) error {
	return fmt.Errorf("%w: "+format, append([]interface{}{ErrValidation}, args...)...)
}

// IsValidationError reports whether err represents invalid input rather than a server failure
func IsValidationError(err error) bool {
	return errors.Is(err, ErrValidation)
}

// Service defines the business logic for documents
type Service interface {
	CreateDocument(ctx context.Context, userID int, req *CreateDocumentRequest) (*DocumentResponse, error)
	GetDocument(ctx context.Context, userID int, id int) (*DocumentResponse, error)
	GetDocuments(ctx context.Context, userID int, filter *DocumentFilter) ([]*DocumentResponse, error)
	UpdateDocument(ctx context.Context, userID int, id int, req *UpdateDocumentRequest) (*DocumentResponse, error)
	DeleteDocument(ctx context.Context, userID int, id int) error
	AttachFile(ctx context.Context, userID int, id int, header *multipart.FileHeader, file multipart.File) (*DocumentResponse, error)
	OpenDocumentFile(ctx context.Context, userID int, id int) (*Document, *os.File, error)
	// ManagerCanAccess verifies that a contract document belongs to a client assigned to the manager.
	ManagerCanAccess(ctx context.Context, userID, managerID, id int) error
	ManagerOwnsClient(ctx context.Context, userID, managerID, clientID int) error
}

// service implements Service
type service struct {
	repo    Repository
	baseDir string
}

// NewService creates a new document service. baseDir is the directory where uploaded files are stored.
func NewService(repo Repository, baseDir string) Service {
	return &service{repo: repo, baseDir: baseDir}
}

func randomToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// CreateDocument creates a new document record
func (s *service) CreateDocument(ctx context.Context, userID int, req *CreateDocumentRequest) (*DocumentResponse, error) {
	if req == nil {
		return nil, validationErrorf("document details are required")
	}
	if req.ClientID == 0 {
		return nil, validationErrorf("client_id is required")
	}
	if req.Number == "" {
		return nil, validationErrorf("number is required")
	}
	if !isValidDocumentType(req.Type) {
		return nil, validationErrorf("unsupported document type: %s", req.Type)
	}

	record, err := s.repo.CreateDocument(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	return NewDocumentResponse(record), nil
}

// GetDocument retrieves a document by ID
func (s *service) GetDocument(ctx context.Context, userID int, id int) (*DocumentResponse, error) {
	record, err := s.repo.GetDocumentByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	return NewDocumentResponse(record), nil
}

// GetDocuments retrieves documents for a user with filters
func (s *service) GetDocuments(ctx context.Context, userID int, filter *DocumentFilter) ([]*DocumentResponse, error) {
	records, err := s.repo.GetDocuments(ctx, userID, filter)
	if err != nil {
		return nil, err
	}

	var responses []*DocumentResponse
	for _, record := range records {
		responses = append(responses, NewDocumentResponse(record))
	}

	return responses, nil
}

// UpdateDocument updates an existing document
func (s *service) UpdateDocument(ctx context.Context, userID int, id int, req *UpdateDocumentRequest) (*DocumentResponse, error) {
	if req == nil {
		return nil, validationErrorf("document details are required")
	}
	if req.Type != nil && !isValidDocumentType(*req.Type) {
		return nil, validationErrorf("unsupported document type: %s", *req.Type)
	}

	if req.Status != nil && !isValidDocumentStatus(*req.Status) {
		return nil, validationErrorf("unsupported document status: %s", *req.Status)
	}

	record, err := s.repo.UpdateDocument(ctx, id, userID, req)
	if err != nil {
		return nil, err
	}

	return NewDocumentResponse(record), nil
}

// DeleteDocument deletes a document and its attached file, if any
func (s *service) DeleteDocument(ctx context.Context, userID int, id int) error {
	record, err := s.repo.GetDocumentByID(ctx, id, userID)
	if err != nil {
		return err
	}

	if err := s.repo.DeleteDocument(ctx, id, userID); err != nil {
		return err
	}

	if record.FilePath != nil {
		os.Remove(*record.FilePath)
	}

	return nil
}

// AttachFile validates and stores an uploaded file, attaching it to an existing document.
func (s *service) AttachFile(ctx context.Context, userID int, id int, header *multipart.FileHeader, file multipart.File) (*DocumentResponse, error) {
	existing, err := s.repo.GetDocumentByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	if header.Size > MaxFileSize {
		return nil, validationErrorf("file exceeds the 10MB size limit")
	}

	mimeType := header.Header.Get("Content-Type")
	if !AllowedMimeTypes[mimeType] {
		return nil, validationErrorf("unsupported file type: %s (allowed: PDF, DOC, DOCX, JPEG, PNG, WEBP)", mimeType)
	}

	if err := os.MkdirAll(s.baseDir, 0o755); err != nil {
		return nil, fmt.Errorf("failed to prepare storage: %w", err)
	}

	token, err := randomToken()
	if err != nil {
		return nil, fmt.Errorf("failed to generate storage name: %w", err)
	}

	storedName := token + filepath.Ext(header.Filename)
	storedPath := filepath.Join(s.baseDir, storedName)

	dst, err := os.OpenFile(storedPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	written, err := io.Copy(dst, file)
	if err != nil {
		os.Remove(storedPath)
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	previousFile := existing.FilePath

	record, err := s.repo.AttachFile(ctx, id, userID, header.Filename, storedPath, written, mimeType)
	if err != nil {
		os.Remove(storedPath)
		return nil, err
	}

	if previousFile != nil {
		os.Remove(*previousFile)
	}

	return NewDocumentResponse(record), nil
}

// OpenDocumentFile returns the document metadata and an open file handle for download
func (s *service) OpenDocumentFile(ctx context.Context, userID int, id int) (*Document, *os.File, error) {
	record, err := s.repo.GetDocumentByID(ctx, id, userID)
	if err != nil {
		return nil, nil, err
	}

	if record.FilePath == nil {
		return nil, nil, validationErrorf("document has no attached file")
	}

	f, err := os.Open(*record.FilePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open file: %w", err)
	}

	return record, f, nil
}

// ManagerCanAccess allows managers to touch only contracts of their own clients
func (s *service) ManagerCanAccess(ctx context.Context, userID, managerID, id int) error {
	record, err := s.repo.GetDocumentByID(ctx, id, userID)
	if err != nil {
		return err
	}
	if record.Type != TypeContract {
		return validationErrorf("managers can only work with contracts")
	}
	return s.ManagerOwnsClient(ctx, userID, managerID, record.ClientID)
}

// ManagerOwnsClient checks that the client is assigned to the manager
func (s *service) ManagerOwnsClient(ctx context.Context, userID, managerID, clientID int) error {
	ok, err := s.repo.IsClientOfManager(ctx, userID, clientID, managerID)
	if err != nil {
		return err
	}
	if !ok {
		return validationErrorf("client is not assigned to this manager")
	}
	return nil
}
