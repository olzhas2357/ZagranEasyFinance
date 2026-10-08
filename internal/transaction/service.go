package transaction

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

type Service struct {
	repo     *Repository
	closures ClosureChecker
}

func supportedCurrency(value string) bool {
	return value == "KZT" || value == "KGS" || value == "USD"
}

func (s *Service) applyCurrency(ctx context.Context, t *Transaction, requestedRate *float64) error {
	baseCurrency, err := s.repo.GetBaseCurrency(ctx, t.UserID)
	if err != nil {
		return fmt.Errorf("could not determine company base currency: %w", err)
	}
	t.BaseCurrency = baseCurrency
	t.CurrencyCode = strings.ToUpper(strings.TrimSpace(t.CurrencyCode))
	if t.CurrencyCode == "" {
		t.CurrencyCode = baseCurrency
	}
	if !supportedCurrency(t.CurrencyCode) {
		return errors.New("currency must be KZT, KGS or USD")
	}
	if t.CurrencyCode == baseCurrency {
		t.ExchangeRate = 1
		t.ExchangeRateDate = t.Date
		t.ExchangeRateID = nil
		t.RateSource = "base"
	} else if requestedRate != nil {
		if *requestedRate <= 0 {
			return errors.New("exchange_rate must be positive")
		}
		t.ExchangeRate = *requestedRate
		t.ExchangeRateDate = t.Date
		t.ExchangeRateID = nil
		t.RateSource = "manual"
	} else {
		rate, rateErr := s.repo.GetExchangeRate(ctx, baseCurrency, t.CurrencyCode, t.Date)
		if rateErr != nil {
			return fmt.Errorf("exchange rate %s/%s is missing for %s; enter it manually", t.CurrencyCode, baseCurrency, t.Date.Format("2006-01-02"))
		}
		t.ExchangeRate = rate.Rate
		t.ExchangeRateDate = rate.Date
		t.ExchangeRateID = &rate.ID
		t.RateSource = rate.Source
	}
	t.AmountBase = math.Round(t.Amount*t.ExchangeRate*100) / 100
	return nil
}

type ClosureChecker interface {
	IsMonthClosed(ctx context.Context, userID int, month time.Time) (bool, error)
}

func NewService(repo *Repository, closures ClosureChecker) *Service {
	return &Service{repo: repo, closures: closures}
}

func (s *Service) checkMonthOpen(ctx context.Context, userID int, date time.Time) error {
	if s.closures == nil {
		return nil
	}
	closed, err := s.closures.IsMonthClosed(ctx, userID, date)
	if err != nil {
		return err
	}
	if closed {
		return errors.New("financial period is closed and cannot be modified")
	}
	return nil
}

func (s *Service) Create(ctx context.Context, userID int, req CreateRequest) (*Transaction, error) {
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		return nil, errors.New("invalid date format, use YYYY-MM-DD")
	}
	if err := s.checkMonthOpen(ctx, userID, date); err != nil {
		return nil, err
	}
	if req.Amount <= 0 {
		return nil, errors.New("amount must be positive")
	}
	if req.Type != TypeIncome && req.Type != TypeExpense {
		return nil, errors.New("type must be income or expense")
	}
	if req.ClientID != nil {
		if *req.ClientID <= 0 {
			req.ClientID = nil
		} else {
			if req.Type != TypeIncome {
				return nil, errors.New("client payment must be an income transaction")
			}
			exists, err := s.repo.ClientBelongsToAccount(ctx, userID, *req.ClientID)
			if err != nil || !exists {
				return nil, errors.New("client not found")
			}
			req.Category = "Оплата клиента"
		}
	}
	category := req.Category
	if category == "" {
		category = "Other"
	}
	if category == "Оплата клиента" && req.ClientID == nil {
		return nil, errors.New("select a client for a client payment")
	}

	t := &Transaction{
		UserID:       userID,
		Amount:       req.Amount,
		CurrencyCode: req.CurrencyCode,
		Type:         req.Type,
		Category:     category,
		Description:  req.Description,
		ClientID:     req.ClientID,
		Date:         date,
		Source:       SourceManual,
	}
	if err := s.applyCurrency(ctx, t, req.ExchangeRate); err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) List(ctx context.Context, f Filter) ([]Transaction, int, error) {
	return s.repo.List(ctx, f)
}

func (s *Service) GetByID(ctx context.Context, id, userID int) (*Transaction, error) {
	return s.repo.GetByID(ctx, id, userID)
}

func (s *Service) GetByIDForManager(ctx context.Context, id, userID, managerLoginUserID int) (*Transaction, error) {
	return s.repo.GetByIDForManager(ctx, id, userID, managerLoginUserID)
}

func (s *Service) Update(ctx context.Context, id, userID int, req UpdateRequest) (*Transaction, error) {
	t, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		return nil, errors.New("transaction not found")
	}
	if err := s.checkMonthOpen(ctx, userID, t.Date); err != nil {
		return nil, err
	}
	if req.Amount != nil {
		if *req.Amount <= 0 {
			return nil, errors.New("amount must be positive")
		}
		t.Amount = *req.Amount
	}
	if req.Type != nil {
		if *req.Type != TypeIncome && *req.Type != TypeExpense {
			return nil, errors.New("type must be income or expense")
		}
		t.Type = *req.Type
	}
	if req.Category != nil {
		t.Category = *req.Category
	}
	if req.Description != nil {
		t.Description = *req.Description
	}
	if req.Date != nil {
		date, err := time.Parse("2006-01-02", *req.Date)
		if err != nil {
			return nil, errors.New("invalid date format, use YYYY-MM-DD")
		}
		t.Date = date
	}
	rateNeedsRefresh := req.Date != nil || req.CurrencyCode != nil || req.ExchangeRate != nil
	if req.CurrencyCode != nil {
		t.CurrencyCode = *req.CurrencyCode
	}
	if rateNeedsRefresh {
		if err := s.applyCurrency(ctx, t, req.ExchangeRate); err != nil {
			return nil, err
		}
	} else {
		t.AmountBase = math.Round(t.Amount*t.ExchangeRate*100) / 100
	}
	if err := s.checkMonthOpen(ctx, userID, t.Date); err != nil {
		return nil, err
	}
	if req.ClientID != nil {
		if *req.ClientID == 0 {
			t.ClientID = nil
		} else {
			exists, err := s.repo.ClientBelongsToAccount(ctx, userID, *req.ClientID)
			if err != nil || !exists {
				return nil, errors.New("client not found")
			}
			clientID := *req.ClientID
			t.ClientID = &clientID
			t.Type = TypeIncome
			t.Category = "Оплата клиента"
		}
	}
	if t.Type == TypeExpense {
		t.ClientID = nil
	}
	if t.Category == "Оплата клиента" && t.ClientID == nil {
		return nil, errors.New("select a client for a client payment")
	}
	if err := s.repo.Update(ctx, t); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *Service) Delete(ctx context.Context, id, userID int) error {
	t, err := s.repo.GetByID(ctx, id, userID)
	if err != nil {
		return errors.New("transaction not found")
	}
	if err := s.checkMonthOpen(ctx, userID, t.Date); err != nil {
		return err
	}
	return s.repo.Delete(ctx, id, userID)
}

func (s *Service) GetMonthlyTotals(ctx context.Context, userID, months int) ([]MonthlyTotal, error) {
	return s.repo.GetMonthlyTotals(ctx, userID, months)
}
