package monthclosure

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Dominic-Talgatto/go-project/internal/plan"
)

// Service defines the business logic for month closures
type Service interface {
	CreateMonthClosure(ctx context.Context, userID int, req *CreateMonthClosureRequest) (*MonthClosureResponse, error)
	GetMonthClosure(ctx context.Context, userID int, id int) (*MonthClosureResponse, error)
	GetMonthClosures(ctx context.Context, userID int, filter *MonthClosureFilter) ([]*MonthClosureResponse, error)
	UpdateMonthClosure(ctx context.Context, userID int, id int, req *UpdateMonthClosureRequest) (*MonthClosureResponse, error)
	DeleteMonthClosure(ctx context.Context, userID int, id int) error
	CloseMonth(ctx context.Context, userID int, id int, notes string) (*MonthClosureResponse, error)
	GetClosedMonths(ctx context.Context, userID int, year *int) ([]*MonthClosureResponse, error)
}

// service implements Service
type service struct {
	repo     Repository
	planRepo plan.Repository
}

// NewService creates a new month closure service
func NewService(repo Repository, planRepo plan.Repository) Service {
	return &service{repo: repo, planRepo: planRepo}
}

// CreateMonthClosure creates a new month closure
func (s *service) CreateMonthClosure(ctx context.Context, userID int, req *CreateMonthClosureRequest) (*MonthClosureResponse, error) {
	// Validate month format (YYYY-MM)
	if req.Month == "" {
		return nil, fmt.Errorf("month is required")
	}

	parts := strings.Split(req.Month, "-")
	if len(parts) != 2 || len(parts[0]) != 4 || len(parts[1]) != 2 {
		return nil, fmt.Errorf("month must be in format YYYY-MM")
	}
	parsedMonth, err := time.Parse("2006-01", req.Month)
	if err != nil || parsedMonth.Year() != req.Year {
		return nil, fmt.Errorf("month must be a valid month matching year")
	}

	// Validate year
	if req.Year <= 0 {
		return nil, fmt.Errorf("year must be greater than 0")
	}

	mc, err := s.repo.CreateMonthClosure(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	return NewMonthClosureResponse(mc), nil
}

// GetMonthClosure retrieves a month closure by ID
func (s *service) GetMonthClosure(ctx context.Context, userID int, id int) (*MonthClosureResponse, error) {
	mc, err := s.repo.GetMonthClosureByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	return NewMonthClosureResponse(mc), nil
}

// GetMonthClosures retrieves month closures with optional filtering
func (s *service) GetMonthClosures(ctx context.Context, userID int, filter *MonthClosureFilter) ([]*MonthClosureResponse, error) {
	if filter == nil {
		filter = &MonthClosureFilter{Limit: 100, Offset: 0}
	}

	mcs, err := s.repo.GetMonthClosures(ctx, userID, filter)
	if err != nil {
		return nil, err
	}

	var responses []*MonthClosureResponse
	for _, mc := range mcs {
		responses = append(responses, NewMonthClosureResponse(mc))
	}

	return responses, nil
}

// UpdateMonthClosure updates an existing month closure
func (s *service) UpdateMonthClosure(ctx context.Context, userID int, id int, req *UpdateMonthClosureRequest) (*MonthClosureResponse, error) {
	// Verify month closure exists first
	_, err := s.repo.GetMonthClosureByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	mc, err := s.repo.UpdateMonthClosure(ctx, id, userID, req)
	if err != nil {
		return nil, err
	}

	return NewMonthClosureResponse(mc), nil
}

// DeleteMonthClosure deletes a month closure (only in draft status)
func (s *service) DeleteMonthClosure(ctx context.Context, userID int, id int) error {
	return s.repo.DeleteMonthClosure(ctx, id, userID)
}

// CloseMonth closes a month: computes final income/expense totals from transactions,
// blocks further edits to those plans (enforced via plan.Service's ClosureChecker), and carries
// each plan's realized actual_amount forward as the planned_amount of the same category/type
// for the following month.
func (s *service) CloseMonth(ctx context.Context, userID int, id int, notes string) (*MonthClosureResponse, error) {
	// Verify month closure exists first
	existing, err := s.repo.GetMonthClosureByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	if existing.Status != string(StatusDraft) {
		return nil, fmt.Errorf("month closure is already finalized")
	}

	month, err := time.Parse("2006-01", existing.Month)
	if err != nil {
		return nil, fmt.Errorf("invalid month on closure record: %w", err)
	}
	missingSalaries, unpaidSalaries, err := s.repo.GetPayrollReadiness(ctx, userID, month)
	if err != nil {
		return nil, fmt.Errorf("failed to verify payroll: %w", err)
	}
	if missingSalaries > 0 || unpaidSalaries > 0 {
		return nil, fmt.Errorf("cannot close month: salaries missing for %d employees, unpaid salaries: %d", missingSalaries, unpaidSalaries)
	}

	plans, err := s.planRepo.GetPlansByMonth(ctx, userID, month)
	if err != nil {
		return nil, fmt.Errorf("failed to load plans for month: %w", err)
	}

	totalIncome, totalExpense, err := s.repo.GetTransactionTotals(ctx, userID, month)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate transaction totals: %w", err)
	}

	mc, err := s.repo.CloseMonth(ctx, id, userID, notes, totalIncome, totalExpense)
	if err != nil {
		return nil, err
	}

	nextMonth := time.Date(month.Year(), month.Month()+1, 1, 0, 0, 0, 0, time.UTC)
	for _, p := range plans {
		if p.ActualAmount <= 0 {
			continue
		}
		_, err := s.planRepo.CreatePlan(ctx, userID, &plan.CreatePlanRequest{
			Month:         nextMonth,
			Type:          p.Type,
			Category:      p.Category,
			PlannedAmount: p.ActualAmount,
			Comments:      fmt.Sprintf("Перенесено из закрытия %s", existing.Month),
		})
		if err != nil {
			return nil, fmt.Errorf("failed to carry forward plan for category %q: %w", p.Category, err)
		}
	}

	return NewMonthClosureResponse(mc), nil
}

// GetClosedMonths retrieves closed months for a user
func (s *service) GetClosedMonths(ctx context.Context, userID int, year *int) ([]*MonthClosureResponse, error) {
	mcs, err := s.repo.GetClosedMonths(ctx, userID, year)
	if err != nil {
		return nil, err
	}

	var responses []*MonthClosureResponse
	for _, mc := range mcs {
		responses = append(responses, NewMonthClosureResponse(mc))
	}

	return responses, nil
}
