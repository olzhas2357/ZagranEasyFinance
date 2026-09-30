package payment

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"
)

type Service struct {
	repo    *Repository
	baseDir string
}

func NewService(repo *Repository, baseDir string) *Service {
	return &Service{repo: repo, baseDir: baseDir}
}

func (s *Service) List(ctx context.Context, userID, clientID int) ([]Installment, error) {
	return s.repo.List(ctx, userID, clientID)
}
func (s *Service) ListPayments(ctx context.Context, userID, clientID int) ([]Payment, error) {
	return s.repo.ListPayments(ctx, userID, clientID)
}
func (s *Service) Upcoming(ctx context.Context, userID, days int) ([]Installment, error) {
	return s.repo.Upcoming(ctx, userID, days)
}

func (s *Service) Create(ctx context.Context, userID, clientID int, req CreateInstallmentRequest) (*Installment, error) {
	if req.Amount <= 0 {
		return nil, fmt.Errorf("сумма транша должна быть больше нуля")
	}
	dueDate, err := time.Parse("2006-01-02", req.DueDate)
	if err != nil {
		return nil, fmt.Errorf("укажите корректную дату транша")
	}
	return s.repo.Create(ctx, userID, clientID, req.Amount, dueDate, req.Notes)
}

func (s *Service) Delete(ctx context.Context, userID, id int) error {
	return s.repo.Delete(ctx, userID, id)
}

func (s *Service) Record(ctx context.Context, userID, installmentID int, amount float64, paidAt string, header *multipart.FileHeader, file multipart.File) (*Payment, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("сумма оплаты должна быть больше нуля")
	}
	date, err := time.Parse("2006-01-02", paidAt)
	if err != nil {
		return nil, fmt.Errorf("укажите корректную дату оплаты")
	}
	if header.Size <= 0 || header.Size > MaxReceiptSize {
		return nil, fmt.Errorf("чек должен быть размером не более 10 МБ")
	}
	mimeType := header.Header.Get("Content-Type")
	if !allowedReceiptTypes[mimeType] {
		return nil, fmt.Errorf("чек должен быть в формате PDF, JPEG, PNG или WEBP")
	}
	dir := filepath.Join(s.baseDir, "payment-receipts")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	token := make([]byte, 16)
	if _, err := rand.Read(token); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, hex.EncodeToString(token)+filepath.Ext(header.Filename))
	dst, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	written, copyErr := io.Copy(dst, file)
	closeErr := dst.Close()
	if copyErr != nil || closeErr != nil {
		os.Remove(path)
		if copyErr != nil {
			return nil, copyErr
		}
		return nil, closeErr
	}
	payment, err := s.repo.RecordPayment(ctx, userID, installmentID, amount, date, ReceiptData{header.Filename, path, written, mimeType})
	if err != nil {
		os.Remove(path)
		return nil, err
	}
	return payment, nil
}

func (s *Service) OpenReceipt(ctx context.Context, userID, paymentID int) (*ReceiptData, *os.File, error) {
	receipt, err := s.repo.Receipt(ctx, userID, paymentID)
	if err != nil {
		return nil, nil, err
	}
	file, err := os.Open(receipt.FilePath)
	if err != nil {
		return nil, nil, err
	}
	return receipt, file, nil
}
