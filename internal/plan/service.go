package plan

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrValidation marks errors caused by invalid input or business-rule violations
// (as opposed to infrastructure failures like a database error). Handlers use this
// to return 400 for the former and 500 for the latter, instead of collapsing every
// service error into a 400 that hides real server-side failures.
var ErrValidation = errors.New("validation")

func validationErrorf(format string, args ...interface{}) error {
	return fmt.Errorf("%w: "+format, append([]interface{}{ErrValidation}, args...)...)
}

// IsValidationError reports whether err represents invalid input rather than a server failure
func IsValidationError(err error) bool {
	return errors.Is(err, ErrValidation)
}

// ClosureChecker reports whether a given month has been closed for a user.
// Implemented by internal/monthclosure without plan importing that package.
type ClosureChecker interface {
	IsMonthClosed(ctx context.Context, userID int, month time.Time) (bool, error)
}

// Service defines the business logic for plans
type Service interface {
	CreatePlan(ctx context.Context, userID int, req *CreatePlanRequest) (*PlanResponse, error)
	GetPlan(ctx context.Context, userID int, id int) (*PlanResponse, error)
	GetPlans(ctx context.Context, userID int, filter *PlanFilter) ([]*PlanResponse, error)
	UpdatePlan(ctx context.Context, userID int, id int, req *UpdatePlanRequest) (*PlanResponse, error)
	DeletePlan(ctx context.Context, userID int, id int) error
	GetPlansByMonth(ctx context.Context, userID int, month time.Time) ([]*PlanResponse, error)
	GetPlanSummary(ctx context.Context, userID int, month time.Time) (*PlanSummary, error)
}

// service implements Service
type service struct {
	repo     Repository
	closures ClosureChecker
}

// NewService creates a new plan service. closures may be nil if closure enforcement is not needed.
func NewService(repo Repository, closures ClosureChecker) Service {
	return &service{repo: repo, closures: closures}
}

func (s *service) checkMonthOpen(ctx context.Context, userID int, month time.Time) error {
	if s.closures == nil {
		return nil
	}
	closed, err := s.closures.IsMonthClosed(ctx, userID, month)
	if err != nil {
		return err
	}
	if closed {
		return validationErrorf("month %s is closed and cannot be modified", month.Format("2006-01"))
	}
	return nil
}

// CreatePlan creates a new plan
func (s *service) CreatePlan(ctx context.Context, userID int, req *CreatePlanRequest) (*PlanResponse, error) {
	// Validate required fields
	if req.Category == "" {
		return nil, validationErrorf("category is required")
	}

	if req.PlannedAmount <= 0 {
		return nil, validationErrorf("planned amount must be greater than 0")
	}

	// Set default month to current if not provided
	if req.Month.IsZero() {
		req.Month = time.Now()
	}
	req.Month = time.Date(req.Month.Year(), req.Month.Month(), 1, 0, 0, 0, 0, time.UTC)

	if err := s.checkMonthOpen(ctx, userID, req.Month); err != nil {
		return nil, err
	}
	existingPlans, err := s.repo.GetPlansByMonth(ctx, userID, req.Month)
	if err != nil {
		return nil, err
	}
	for _, existing := range existingPlans {
		if existing.Type == req.Type && strings.EqualFold(strings.TrimSpace(existing.Category), strings.TrimSpace(req.Category)) {
			return nil, validationErrorf("a budget category with this type already exists for the month")
		}
	}

	plan, err := s.repo.CreatePlan(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	return NewPlanResponse(plan), nil
}

// GetPlan retrieves a plan by ID
func (s *service) GetPlan(ctx context.Context, userID int, id int) (*PlanResponse, error) {
	plan, err := s.repo.GetPlanByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	return NewPlanResponse(plan), nil
}

// GetPlans retrieves plans with optional filtering
func (s *service) GetPlans(ctx context.Context, userID int, filter *PlanFilter) ([]*PlanResponse, error) {
	if filter == nil {
		filter = &PlanFilter{Limit: 100, Offset: 0}
	}

	plans, err := s.repo.GetPlans(ctx, userID, filter)
	if err != nil {
		return nil, err
	}

	var responses []*PlanResponse
	for _, plan := range plans {
		responses = append(responses, NewPlanResponse(plan))
	}

	return responses, nil
}

// UpdatePlan updates an existing plan
func (s *service) UpdatePlan(ctx context.Context, userID int, id int, req *UpdatePlanRequest) (*PlanResponse, error) {
	// Verify plan exists first
	existing, err := s.repo.GetPlanByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	if err := s.checkMonthOpen(ctx, userID, existing.Month); err != nil {
		return nil, err
	}
	if req.Month != nil {
		normalized := time.Date(req.Month.Year(), req.Month.Month(), 1, 0, 0, 0, 0, time.UTC)
		req.Month = &normalized
		if err := s.checkMonthOpen(ctx, userID, *req.Month); err != nil {
			return nil, err
		}
	}

	// Validate amounts if provided
	if req.PlannedAmount != nil && *req.PlannedAmount <= 0 {
		return nil, validationErrorf("planned amount must be greater than 0")
	}

	// Actual amounts are derived from transactions and cannot be edited manually.
	req.ActualAmount = nil
	targetMonth := existing.Month
	if req.Month != nil {
		targetMonth = *req.Month
	}
	targetType := existing.Type
	if req.Type != nil {
		targetType = *req.Type
	}
	targetCategory := existing.Category
	if req.Category != nil {
		targetCategory = *req.Category
	}
	monthPlans, err := s.repo.GetPlansByMonth(ctx, userID, targetMonth)
	if err != nil {
		return nil, err
	}
	for _, candidate := range monthPlans {
		if candidate.ID != id && candidate.Type == targetType && strings.EqualFold(strings.TrimSpace(candidate.Category), strings.TrimSpace(targetCategory)) {
			return nil, validationErrorf("a budget category with this type already exists for the month")
		}
	}

	plan, err := s.repo.UpdatePlan(ctx, id, userID, req)
	if err != nil {
		return nil, err
	}

	return NewPlanResponse(plan), nil
}

// DeletePlan deletes a plan
func (s *service) DeletePlan(ctx context.Context, userID int, id int) error {
	existing, err := s.repo.GetPlanByID(ctx, id, userID)
	if err != nil {
		return err
	}

	if err := s.checkMonthOpen(ctx, userID, existing.Month); err != nil {
		return err
	}

	return s.repo.DeletePlan(ctx, id, userID)
}

// GetPlansByMonth retrieves all plans for a specific month
func (s *service) GetPlansByMonth(ctx context.Context, userID int, month time.Time) ([]*PlanResponse, error) {
	plans, err := s.repo.GetPlansByMonth(ctx, userID, month)
	if err != nil {
		return nil, err
	}

	var responses []*PlanResponse
	for _, plan := range plans {
		responses = append(responses, NewPlanResponse(plan))
	}

	return responses, nil
}

// GetPlanSummary retrieves aggregated plan data for a month
func (s *service) GetPlanSummary(ctx context.Context, userID int, month time.Time) (*PlanSummary, error) {
	return s.repo.GetPlanSummary(ctx, userID, month)
}
