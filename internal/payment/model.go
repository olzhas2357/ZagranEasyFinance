package payment

import "time"

const MaxReceiptSize = 10 << 20

var allowedReceiptTypes = map[string]bool{
	"application/pdf": true,
	"image/jpeg":      true,
	"image/png":       true,
	"image/webp":      true,
}

type Installment struct {
	ID         int       `json:"id"`
	ClientID   int       `json:"client_id"`
	ClientName string    `json:"client_name,omitempty"`
	Amount     float64   `json:"amount"`
	PaidAmount float64   `json:"paid_amount"`
	DueDate    time.Time `json:"due_date"`
	Status     string    `json:"status"`
	Notes      string    `json:"notes"`
}

type CreateInstallmentRequest struct {
	Amount  float64 `json:"amount"`
	DueDate string  `json:"due_date"`
	Notes   string  `json:"notes"`
}

type Payment struct {
	ID            int       `json:"id"`
	InstallmentID int       `json:"installment_id"`
	Amount        float64   `json:"amount"`
	PaidAt        time.Time `json:"paid_at"`
	ReceiptName   string    `json:"receipt_file_name"`
}

type ReceiptData struct {
	FileName string
	FilePath string
	FileSize int64
	MimeType string
}
