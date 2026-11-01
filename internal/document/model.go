package document

import (
	"strconv"
	"time"
)

// MaxFileSize is the maximum allowed upload size (10MB)
const MaxFileSize = 10 << 20

// AllowedMimeTypes lists mime types accepted for document file attachments.
var AllowedMimeTypes = map[string]bool{
	"application/pdf":    true,
	"application/msword": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	"image/jpeg": true,
	"image/png":  true,
	"image/webp": true,
}

// DocumentType represents the kind of financial document
type DocumentType string

const (
	TypeContract DocumentType = "contract"
	TypeAccount  DocumentType = "account"
	TypeAct      DocumentType = "act"
	TypeInvoice  DocumentType = "invoice"
)

func isValidDocumentType(documentType DocumentType) bool {
	switch documentType {
	case TypeContract, TypeAccount, TypeAct, TypeInvoice:
		return true
	default:
		return false
	}
}

// DocumentStatus represents the status of a document
type DocumentStatus string

const (
	StatusDraft         DocumentStatus = "draft"
	StatusSent          DocumentStatus = "sent"
	StatusPartiallyPaid DocumentStatus = "partially_paid"
	StatusPaid          DocumentStatus = "paid"
	StatusCancelled     DocumentStatus = "cancelled"
)

func isValidDocumentStatus(status DocumentStatus) bool {
	switch status {
	case StatusDraft, StatusSent, StatusPartiallyPaid, StatusPaid, StatusCancelled:
		return true
	default:
		return false
	}
}

// Document represents a financial document for a client, optionally with an attached file.
type Document struct {
	ID          int
	UserID      int
	ClientID    int
	Type        DocumentType
	Number      string
	Amount      float64
	Date        time.Time
	Description string
	Status      DocumentStatus
	FileName    *string
	FilePath    *string
	FileSize    *int64
	MimeType    *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// CreateDocumentRequest is the request DTO for creating a document
type CreateDocumentRequest struct {
	ClientID    int          `json:"client_id" validate:"required"`
	Type        DocumentType `json:"type" validate:"required"`
	Number      string       `json:"number" validate:"required"`
	Amount      float64      `json:"amount"`
	Date        string       `json:"date" validate:"required"`
	Description string       `json:"description"`
}

// UpdateDocumentRequest is the request DTO for updating a document
type UpdateDocumentRequest struct {
	Type        *DocumentType   `json:"type"`
	Number      *string         `json:"number"`
	Amount      *float64        `json:"amount"`
	Date        *string         `json:"date"`
	Description *string         `json:"description"`
	Status      *DocumentStatus `json:"status"`
}

// DocumentResponse is the response DTO for a document, matching the frontend's Document/DocumentResponse shape
type DocumentResponse struct {
	ID          int            `json:"id"`
	ClientID    int            `json:"client_id"`
	Type        DocumentType   `json:"type"`
	Number      string         `json:"number"`
	Amount      float64        `json:"amount"`
	Date        string         `json:"date"`
	Description string         `json:"description"`
	Status      DocumentStatus `json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`

	FileName    *string `json:"file_name,omitempty"`
	FileSize    *int64  `json:"file_size,omitempty"`
	MimeType    *string `json:"mime_type,omitempty"`
	DownloadURL *string `json:"download_url,omitempty"`
}

// DocumentFilter is used for filtering documents
type DocumentFilter struct {
	ClientID int
	// ManagerID restricts results to clients assigned to this manager when set.
	ManagerID int
	Type      DocumentType
	Status    DocumentStatus
	Limit     int
	Offset    int
}

// NewDocumentResponse converts a Document to DocumentResponse
func NewDocumentResponse(d *Document) *DocumentResponse {
	resp := &DocumentResponse{
		ID:          d.ID,
		ClientID:    d.ClientID,
		Type:        d.Type,
		Number:      d.Number,
		Amount:      d.Amount,
		Date:        d.Date.Format("2006-01-02"),
		Description: d.Description,
		Status:      d.Status,
		CreatedAt:   d.CreatedAt,
		UpdatedAt:   d.UpdatedAt,
	}

	if d.FileName != nil {
		resp.FileName = d.FileName
		resp.FileSize = d.FileSize
		resp.MimeType = d.MimeType
		url := "/api/documents/" + strconv.Itoa(d.ID) + "/download"
		resp.DownloadURL = &url
	}

	return resp
}
