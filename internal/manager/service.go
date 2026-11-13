package manager

import (
	"context"
	"fmt"
	"math"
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
	GetDailyActivities(ctx context.Context, userID int, managerID *int, date time.Time) ([]*DailyActivity, error)
	UpsertDailyActivity(ctx context.Context, userID, managerID int, req *UpsertDailyActivityRequest) error
	GetKPIWeights(ctx context.Context, userID int) (*ManagerKPIWeights, error)
	UpdateKPIWeights(ctx context.Context, userID int, weights *ManagerKPIWeights) error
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
	plans, err := s.repo.GetMonthlyPlans(ctx, userID, managerID, month)
	if err != nil {
		return nil, err
	}
	weights, err := s.repo.GetKPIWeights(ctx, userID)
	if err != nil {
		return nil, err
	}
	daysInMonth := time.Date(month.Year(), month.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	for _, plan := range plans {
		plan.CompletionPercent = calculateCompletionPercent(plan, weights, daysInMonth)
	}
	return plans, nil
}
func (s *service) UpdateMonthlyPlan(ctx context.Context, userID, managerID int, req *UpdateMonthlyPlanRequest) error {
	if req.PlannedRevenue < 0 || req.PlannedClients < 0 || req.PlannedSales < 0 ||
		hasNegative(req.PlannedDailyCalls, req.PlannedDailyFollowups, req.PlannedDailyQualifiedLeads, req.PlannedDailyMeetings,
			req.PlannedWeeklySuccessfulMeetings, req.PlannedDailyNewLeads, req.PlannedDailySuccessfulMeetings, req.ActualSuccessfulMeetings) {
		return fmt.Errorf("plan values must not be negative")
	}
	return s.repo.UpsertMonthlyPlan(ctx, userID, managerID, req)
}

func hasNegative(values ...*int) bool {
	for _, value := range values {
		if value != nil && *value < 0 {
			return true
		}
	}
	return false
}

func (s *service) GetDailyActivities(ctx context.Context, userID int, managerID *int, date time.Time) ([]*DailyActivity, error) {
	return s.repo.GetDailyActivities(ctx, userID, managerID, date)
}

func (s *service) UpsertDailyActivity(ctx context.Context, userID, managerID int, req *UpsertDailyActivityRequest) error {
	if (req.NewLeads != nil && *req.NewLeads < 0) || req.ProcessedLeads < 0 || req.UnprocessedLeads < 0 ||
		req.Calls < 0 || req.Followups < 0 || req.QualifiedLeads < 0 ||
		req.ScheduledMeetings < 0 || req.SuccessfulMeetings < 0 {
		return fmt.Errorf("daily activity values must not be negative")
	}
	if _, err := time.Parse("2006-01-02", req.Date); err != nil {
		return fmt.Errorf("date must be YYYY-MM-DD")
	}
	return s.repo.UpsertDailyActivity(ctx, userID, managerID, req)
}

func (s *service) GetKPIWeights(ctx context.Context, userID int) (*ManagerKPIWeights, error) {
	return s.repo.GetKPIWeights(ctx, userID)
}

func (s *service) UpdateKPIWeights(ctx context.Context, userID int, weights *ManagerKPIWeights) error {
	if err := validateKPIWeights(weights); err != nil {
		return err
	}
	return s.repo.UpdateKPIWeights(ctx, userID, weights)
}

func validateKPIWeights(weights *ManagerKPIWeights) error {
	if weights == nil {
		return fmt.Errorf("KPI weights are required")
	}
	values := []float64{
		weights.Revenue, weights.NewLeads, weights.Deals, weights.Calls,
		weights.Followups, weights.QualifiedLeads, weights.ScheduledMeetings, weights.SuccessfulMeetings,
	}
	var total float64
	for _, weight := range values {
		if math.IsNaN(weight) || math.IsInf(weight, 0) || weight < 0 || weight > 100 {
			return fmt.Errorf("each KPI weight must be between 0 and 100")
		}
		total += weight
	}
	if math.Abs(total-100) > 0.01 {
		return fmt.Errorf("KPI weights must total 100%%")
	}
	return nil
}

type weightedMetric struct {
	actual float64
	target float64
	weight float64
}

func calculateCompletionPercent(plan *MonthlyPlan, weights *ManagerKPIWeights, daysInMonth int) float64 {
	successfulMeetingsTarget := float64(plan.PlannedDailySuccessfulMeetings * daysInMonth)
	if plan.PlannedWeeklySuccessfulMeetings > 0 {
		successfulMeetingsTarget = float64(plan.PlannedWeeklySuccessfulMeetings*daysInMonth) / 7
	}

	metrics := []weightedMetric{
		{plan.ActualRevenue, plan.PlannedRevenue, weights.Revenue},
		{float64(plan.ActualSales), float64(plan.PlannedSales), weights.Deals},
		{float64(plan.ActualCalls), float64(plan.PlannedDailyCalls * daysInMonth), weights.Calls},
		{float64(plan.ActualFollowups), float64(plan.PlannedDailyFollowups * daysInMonth), weights.Followups},
		{float64(plan.ActualQualifiedLeads), float64(plan.PlannedDailyQualifiedLeads * daysInMonth), weights.QualifiedLeads},
		{float64(plan.ActualMeetings), float64(plan.PlannedDailyMeetings * daysInMonth), weights.ScheduledMeetings},
		{float64(plan.ActualSuccessfulMeetings), successfulMeetingsTarget, weights.SuccessfulMeetings},
	}
	var weightedTotal, activeWeight float64
	for _, metric := range metrics {
		if metric.target <= 0 || metric.weight <= 0 {
			continue
		}
		weightedTotal += metric.actual / metric.target * metric.weight
		activeWeight += metric.weight
	}
	if activeWeight == 0 {
		return 0
	}
	return weightedTotal / activeWeight * 100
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
