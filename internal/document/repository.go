package document

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines the data access layer for documents
type Repository interface {
	CreateDocument(ctx context.Context, userID int, req *CreateDocumentRequest) (*Document, error)
	GetDocumentByID(ctx context.Context, id int, userID int) (*Document, error)
	GetDocuments(ctx context.Context, userID int, filter *DocumentFilter) ([]*Document, error)
	UpdateDocument(ctx context.Context, id int, userID int, req *UpdateDocumentRequest) (*Document, error)
	DeleteDocument(ctx context.Context, id int, userID int) error
	AttachFile(ctx context.Context, id int, userID int, fileName, filePath string, fileSize int64, mimeType string) (*Document, error)
	IsClientOfManager(ctx context.Context, userID, clientID, managerID int) (bool, error)
}

// repository implements Repository
type repository struct {
	db *pgxpool.Pool
}

// NewRepository creates a new document repository
func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

const documentColumns = `id, user_id, client_id, type, number, amount, date, description, status,
	       file_name, file_path, file_size, mime_type, created_at, updated_at`

func scanDocument(row pgx.Row) (*Document, error) {
	d := &Document{}
	err := row.Scan(
		&d.ID, &d.UserID, &d.ClientID, &d.Type, &d.Number, &d.Amount, &d.Date, &d.Description, &d.Status,
		&d.FileName, &d.FilePath, &d.FileSize, &d.MimeType, &d.CreatedAt, &d.UpdatedAt,
	)
	return d, err
}

// CreateDocument creates a new document record (without a file)
func (r *repository) CreateDocument(ctx context.Context, userID int, req *CreateDocumentRequest) (*Document, error) {
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, validationErrorf("invalid date format, expected YYYY-MM-DD")
	}

	query := `
		INSERT INTO documents (user_id, client_id, type, number, amount, date, description, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		RETURNING ` + documentColumns

	d, err := scanDocument(r.db.QueryRow(ctx, query,
		userID, req.ClientID, req.Type, req.Number, req.Amount, date, req.Description, StatusDraft,
	))
	if err != nil {
		return nil, fmt.Errorf("failed to create document: %w", err)
	}

	return d, nil
}

// GetDocumentByID retrieves a document by ID
func (r *repository) GetDocumentByID(ctx context.Context, id int, userID int) (*Document, error) {
	query := `SELECT ` + documentColumns + ` FROM documents WHERE id = $1 AND user_id = $2`

	d, err := scanDocument(r.db.QueryRow(ctx, query, id, userID))
	if err == pgx.ErrNoRows {
		return nil, validationErrorf("document not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get document: %w", err)
	}

	return d, nil
}

// GetDocuments retrieves documents with filters
func (r *repository) GetDocuments(ctx context.Context, userID int, filter *DocumentFilter) ([]*Document, error) {
	if filter == nil {
		filter = &DocumentFilter{Limit: 100, Offset: 0}
	}

	query := `SELECT ` + documentColumns + ` FROM documents WHERE user_id = $1`
	args := []interface{}{userID}
	argCount := 2

	if filter.ClientID != 0 {
		query += fmt.Sprintf(" AND client_id = $%d", argCount)
		args = append(args, filter.ClientID)
		argCount++
	}
	if filter.ManagerID != 0 {
		query += fmt.Sprintf(" AND client_id IN (SELECT id FROM clients WHERE user_id = $1 AND responsible_manager_id = $%d)", argCount)
		args = append(args, filter.ManagerID)
		argCount++
	}
	if filter.Type != "" {
		query += fmt.Sprintf(" AND type = $%d", argCount)
		args = append(args, filter.Type)
		argCount++
	}
	if filter.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, filter.Status)
		argCount++
	}

	limit, offset := filter.Limit, filter.Offset
	if limit == 0 {
		limit = 100
	}
	query += fmt.Sprintf(" ORDER BY date DESC, created_at DESC LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, limit, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get documents: %w", err)
	}
	defer rows.Close()

	var documents []*Document = make([]*Document, 0)

	for rows.Next() {
		d, err := scanDocument(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan document: %w", err)
		}
		documents = append(documents, d)
	}

	return documents, rows.Err()
}

// UpdateDocument updates an existing document
func (r *repository) UpdateDocument(ctx context.Context, id int, userID int, req *UpdateDocumentRequest) (*Document, error) {
	updates := []string{}
	args := []interface{}{userID, id}
	argCount := 3

	if req.Type != nil {
		updates = append(updates, fmt.Sprintf("type = $%d", argCount))
		args = append(args, *req.Type)
		argCount++
	}
	if req.Number != nil {
		updates = append(updates, fmt.Sprintf("number = $%d", argCount))
		args = append(args, *req.Number)
		argCount++
	}
	if req.Amount != nil {
		updates = append(updates, fmt.Sprintf("amount = $%d", argCount))
		args = append(args, *req.Amount)
		argCount++
	}
	if req.Date != nil {
		date, err := time.Parse("2006-01-02", *req.Date)
		if err != nil {
			return nil, validationErrorf("invalid date format, expected YYYY-MM-DD")
		}
		updates = append(updates, fmt.Sprintf("date = $%d", argCount))
		args = append(args, date)
		argCount++
	}
	if req.Description != nil {
		updates = append(updates, fmt.Sprintf("description = $%d", argCount))
		args = append(args, *req.Description)
		argCount++
	}
	if req.Status != nil {
		updates = append(updates, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *req.Status)
		argCount++
	}

	if len(updates) == 0 {
		return r.GetDocumentByID(ctx, id, userID)
	}

	updates = append(updates, "updated_at = NOW()")

	query := fmt.Sprintf(`
		UPDATE documents
		SET %s
		WHERE id = $2 AND user_id = $1
		RETURNING `+documentColumns, strings.Join(updates, ", "))

	d, err := scanDocument(r.db.QueryRow(ctx, query, args...))
	if err == pgx.ErrNoRows {
		return nil, validationErrorf("document not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to update document: %w", err)
	}

	return d, nil
}

// DeleteDocument deletes a document
func (r *repository) DeleteDocument(ctx context.Context, id int, userID int) error {
	result, err := r.db.Exec(ctx, "DELETE FROM documents WHERE id = $1 AND user_id = $2", id, userID)
	if err != nil {
		return fmt.Errorf("failed to delete document: %w", err)
	}

	if result.RowsAffected() == 0 {
		return validationErrorf("document not found")
	}

	return nil
}

// AttachFile attaches (or replaces) the scanned file metadata for a document
func (r *repository) AttachFile(ctx context.Context, id int, userID int, fileName, filePath string, fileSize int64, mimeType string) (*Document, error) {
	query := `
		UPDATE documents
		SET file_name = $3, file_path = $4, file_size = $5, mime_type = $6, updated_at = NOW()
		WHERE id = $1 AND user_id = $2
		RETURNING ` + documentColumns

	d, err := scanDocument(r.db.QueryRow(ctx, query, id, userID, fileName, filePath, fileSize, mimeType))
	if err == pgx.ErrNoRows {
		return nil, validationErrorf("document not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to attach file: %w", err)
	}

	return d, nil
}

// IsClientOfManager reports whether the client is assigned to the given manager
func (r *repository) IsClientOfManager(ctx context.Context, userID, clientID, managerID int) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM clients WHERE id = $1 AND user_id = $2 AND responsible_manager_id = $3)`,
		clientID, userID, managerID).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("failed to check client assignment: %w", err)
	}
	return ok, nil
}
