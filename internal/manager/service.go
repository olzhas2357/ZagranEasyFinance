package manager

import (
	"context"
	"fmt"
	"time"
)

type Service interface {
	Create(ctx context.Context, userID int, req *CreateManagerRequest) (*Manager, error)
	List(ctx context.Context, userID int, activeOnly bool) ([]*Manager, error)
	Get(ctx context.Context, userID, id int) (*Manager, error)
	Update(ctx context.Context, userID, id int, req *UpdateManagerRequest) (*Manager, error)
	Deactivate(ctx context.Context, userID, id int) (*Manager, error)
	GetSalaryReport(ctx context.Context, userID int, managerID *int) ([]*ManagerSalaryReport, error)
	GetPaymentSummary(ctx context.Context, userID int, managerID *int) ([]*PaymentSummary, error)
	GetNotifications(ctx context.Context, userID int, managerID *int) ([]*Notification, error)
	MarkNotificationRead(ctx context.Context, userID, id int) error
	ResolveByLoginUser(ctx context.Context, userID, loginUserID int) (*Manager, error)
	GetMonthlyPlans(ctx context.Context, userID int, managerID *int, month time.Time) ([]*MonthlyPlan, error)
	UpdateMonthlyPlan(ctx context.Context, userID, managerID int, req *UpdateMonthlyPlanRequest) error
}

func (s *service) GetPaymentSummary(ctx context.Context, userID int, managerID *int) ([]*PaymentSummary, error) {
	return s.repo.GetPaymentSummary(ctx, userID, managerID)
}
func (s *service) GetNotifications(ctx context.Context, userID int, managerID *int) ([]*Notification, error) {
	return s.repo.GetNotifications(ctx, userID, managerID)
}
func (s *service) MarkNotificationRead(ctx context.Context, userID, id int) error {
	return s.repo.MarkNotificationRead(ctx, userID, id)
}
func (s *service) ResolveByLoginUser(ctx context.Context, userID, loginUserID int) (*Manager, error) {
	return s.repo.ResolveByLoginUser(ctx, userID, loginUserID)
}
func (s *service) GetMonthlyPlans(ctx context.Context, userID int, managerID *int, month time.Time) ([]*MonthlyPlan, error) {
	return s.repo.GetMonthlyPlans(ctx, userID, managerID, month)
}
func (s *service) UpdateMonthlyPlan(ctx context.Context, userID, managerID int, req *UpdateMonthlyPlanRequest) error {
	if req.PlannedRevenue < 0 || req.PlannedClients < 0 || req.PlannedSales < 0 {
		return fmt.Errorf("plan values must not be negative")
	}
	return s.repo.UpsertMonthlyPlan(ctx, userID, managerID, req)
}

type service struct{ repo Repository }

func NewService(repo Repository) Service { return &service{repo: repo} }

func (s *service) Create(ctx context.Context, userID int, req *CreateManagerRequest) (*Manager, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("manager name is required")
	}
	if req.CommissionPercentDefault < 0 || req.CommissionPercentDefault > 100 {
		return nil, fmt.Errorf("commission percent must be between 0 and 100")
	}
	if req.FixedSalary < 0 {
		return nil, fmt.Errorf("fixed salary must not be negative")
	}
	return s.repo.Create(ctx, userID, req)
}
func (s *service) List(ctx context.Context, userID int, activeOnly bool) ([]*Manager, error) {
	return s.repo.List(ctx, userID, activeOnly)
}
func (s *service) Get(ctx context.Context, userID, id int) (*Manager, error) {
	return s.repo.Get(ctx, userID, id)
}
func (s *service) Update(ctx context.Context, userID, id int, req *UpdateManagerRequest) (*Manager, error) {
	if req.CommissionPercentDefault != nil && (*req.CommissionPercentDefault < 0 || *req.CommissionPercentDefault > 100) {
		return nil, fmt.Errorf("commission percent must be between 0 and 100")
	}
	if req.FixedSalary != nil && *req.FixedSalary < 0 {
		return nil, fmt.Errorf("fixed salary must not be negative")
	}
	return s.repo.Update(ctx, userID, id, req)
}
func (s *service) Deactivate(ctx context.Context, userID, id int) (*Manager, error) {
	active := false
	return s.Update(ctx, userID, id, &UpdateManagerRequest{IsActive: &active})
}
func (s *service) GetSalaryReport(ctx context.Context, userID int, managerID *int) ([]*ManagerSalaryReport, error) {
	return s.repo.GetSalaryReport(ctx, userID, managerID)
}
