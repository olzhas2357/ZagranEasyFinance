package salary

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/Dominic-Talgatto/go-project/internal/employee"
)

// Service defines the business logic for salaries
type Service interface {
	CreateSalary(ctx context.Context, userID int, req *CreateSalaryRequest) (*SalaryResponse, error)
	GetSalary(ctx context.Context, userID int, id int) (*SalaryResponse, error)
	GetSalaries(ctx context.Context, userID int, filter *SalaryFilter) ([]*SalaryResponse, error)
	UpdateSalary(ctx context.Context, userID int, id int, req *UpdateSalaryRequest) (*SalaryResponse, error)
	DeleteSalary(ctx context.Context, userID int, id int) error
	CalculateMonthlySalaries(ctx context.Context, userID int, req *CalculateSalaryRequest) ([]*SalaryResponse, error)
	ApproveSalary(ctx context.Context, userID int, id int) (*SalaryResponse, error)
	MarkAsPaid(ctx context.Context, userID int, id int) (*SalaryResponse, error)
	GetMonthlySalaryReport(ctx context.Context, userID int, month time.Time) (*MonthlySalaryReport, error)
}

// service implements Service
type service struct {
	repo         Repository
	employeeRepo employee.Repository
}

// NewService creates a new salary service
func NewService(repo Repository, employeeRepo employee.Repository) Service {
	return &service{repo: repo, employeeRepo: employeeRepo}
}

// normalizeMonth truncates a month value to its first day (UTC midnight)
func normalizeMonth(month time.Time) time.Time {
	return time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
}
func proratedSalary(fixed, planned, worked float64) (base, missing, overtime float64) {
	if worked < planned {
		missing = planned - worked
	} else {
		overtime = worked - planned
	}
	if planned <= 0 {
		return 0, missing, overtime
	}
	base = math.Round(fixed*math.Min(worked, planned)/planned*100) / 100
	return
}

// CreateSalary creates a new salary record, auto-calculating bonus and total
func (s *service) CreateSalary(ctx context.Context, userID int, req *CreateSalaryRequest) (*SalaryResponse, error) {
	if req.EmployeeID == 0 {
		return nil, fmt.Errorf("employee_id is required")
	}

	emp, err := s.employeeRepo.GetEmployeeByID(ctx, req.EmployeeID, userID)
	if err != nil {
		return nil, fmt.Errorf("employee not found")
	}
	month := normalizeMonth(req.Month.Time())
	planned, worked, err := s.repo.GetApprovedHours(ctx, userID, emp.ID, month)
	if err != nil {
		return nil, fmt.Errorf("approve employee timesheet before salary calculation: %w", err)
	}
	base, missing, overtime := proratedSalary(emp.DefaultSalary, planned, worked)
	if req.BaseSalary > 0 {
		base = req.BaseSalary
	}
	clientPayments, bonus := 0.0, 0.0
	if emp.Role == employee.RoleManager {
		clientPayments, bonus, err = s.repo.GetManagerCompensation(ctx, userID, emp.ID, month)
		if err != nil {
			return nil, err
		}
	}
	kpiBonus, err := s.repo.GetKPIBonus(ctx, userID, emp.ID, month)
	if err != nil {
		return nil, err
	}
	bonus += kpiBonus
	total := CalculateTotal(base, bonus, req.Deductions)

	record := &Salary{
		EmployeeID:     req.EmployeeID,
		Month:          month,
		BaseSalary:     base,
		ClientPayments: clientPayments,
		Bonus:          bonus,
		Deductions:     req.Deductions,
		TotalSalary:    total,
		Status:         StatusDraft,
		PlannedHours:   planned, WorkedHours: worked, MissingHours: missing, OvertimeHours: overtime,
	}

	created, err := s.repo.CreateSalary(ctx, userID, record)
	if err != nil {
		return nil, err
	}

	return NewSalaryResponse(created), nil
}

// GetSalary retrieves a salary record by ID
func (s *service) GetSalary(ctx context.Context, userID int, id int) (*SalaryResponse, error) {
	record, err := s.repo.GetSalaryByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	return NewSalaryResponse(record), nil
}

// GetSalaries retrieves all salary records for a user
func (s *service) GetSalaries(ctx context.Context, userID int, filter *SalaryFilter) ([]*SalaryResponse, error) {
	if filter == nil {
		filter = &SalaryFilter{Limit: 100, Offset: 0}
	}

	records, err := s.repo.GetSalaries(ctx, userID, filter)
	if err != nil {
		return nil, err
	}

	var responses []*SalaryResponse
	for _, record := range records {
		responses = append(responses, NewSalaryResponse(record))
	}

	return responses, nil
}

// UpdateSalary updates an existing salary record, recalculating bonus/total when relevant fields change
func (s *service) UpdateSalary(ctx context.Context, userID int, id int, req *UpdateSalaryRequest) (*SalaryResponse, error) {
	existing, err := s.repo.GetSalaryByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	if existing.Status != StatusDraft {
		return nil, fmt.Errorf("only draft salary can be changed")
	}

	baseSalary := existing.BaseSalary
	if req.BaseSalary != nil {
		baseSalary = *req.BaseSalary
	}
	clientPayments := 0.0
	deductions := existing.Deductions
	if req.Deductions != nil {
		deductions = *req.Deductions
	}
	bonus := 0.0
	emp, err := s.employeeRepo.GetEmployeeByID(ctx, existing.EmployeeID, userID)
	if err != nil {
		return nil, err
	}
	if emp.Role == employee.RoleManager {
		clientPayments, bonus, err = s.repo.GetManagerCompensation(ctx, userID, emp.ID, existing.Month)
		if err != nil {
			return nil, err
		}
	}
	kpiBonus, err := s.repo.GetKPIBonus(ctx, userID, emp.ID, existing.Month)
	if err != nil {
		return nil, err
	}
	bonus += kpiBonus
	total := CalculateTotal(baseSalary, bonus, deductions)

	updated, err := s.repo.UpsertSalary(ctx, userID, &Salary{
		EmployeeID:     existing.EmployeeID,
		Month:          existing.Month,
		BaseSalary:     baseSalary,
		ClientPayments: clientPayments,
		Bonus:          bonus,
		Deductions:     deductions,
		TotalSalary:    total,
		Status:         existing.Status,
		PlannedHours:   existing.PlannedHours, WorkedHours: existing.WorkedHours, MissingHours: existing.MissingHours, OvertimeHours: existing.OvertimeHours,
	})
	if err != nil {
		return nil, err
	}

	return NewSalaryResponse(updated), nil
}

// DeleteSalary deletes a salary record
func (s *service) DeleteSalary(ctx context.Context, userID int, id int) error {
	record, err := s.repo.GetSalaryByID(ctx, id, userID)
	if err != nil {
		return err
	}
	if record.Status != StatusDraft {
		return fmt.Errorf("only draft salary can be deleted")
	}
	return s.repo.DeleteSalary(ctx, id, userID)
}

// CalculateMonthlySalaries computes and stores salaries for all (or specified) employees for a month.
// When no entries are provided, it generates draft salaries for every active employee using their
// default salary as the base and zero client payments/deductions.
func (s *service) CalculateMonthlySalaries(ctx context.Context, userID int, req *CalculateSalaryRequest) ([]*SalaryResponse, error) {
	month := normalizeMonth(req.Month.Time())

	entries := req.Entries
	if len(entries) == 0 {
		activeEmployees, err := s.employeeRepo.GetEmployeesByStatus(ctx, userID, employee.StatusActive)
		if err != nil {
			return nil, err
		}
		for _, emp := range activeEmployees {
			entries = append(entries, SalaryCalculationEntry{EmployeeID: emp.ID})
		}
	}

	var responses []*SalaryResponse
	for _, entry := range entries {
		emp, err := s.employeeRepo.GetEmployeeByID(ctx, entry.EmployeeID, userID)
		if err != nil {
			return nil, fmt.Errorf("employee %d not found", entry.EmployeeID)
		}
		planned, worked, err := s.repo.GetApprovedHours(ctx, userID, emp.ID, month)
		if err != nil {
			return nil, fmt.Errorf("approve timesheet for %s before salary calculation: %w", emp.Name, err)
		}
		base, missing, overtime := proratedSalary(emp.DefaultSalary, planned, worked)

		clientPayments, bonus := 0.0, 0.0
		if emp.Role == employee.RoleManager {
			clientPayments, bonus, err = s.repo.GetManagerCompensation(ctx, userID, emp.ID, month)
			if err != nil {
				return nil, err
			}
		}
		kpiBonus, err := s.repo.GetKPIBonus(ctx, userID, emp.ID, month)
		if err != nil {
			return nil, err
		}
		bonus += kpiBonus
		total := CalculateTotal(base, bonus, entry.Deductions)

		record := &Salary{
			EmployeeID:     emp.ID,
			Month:          month,
			BaseSalary:     base,
			ClientPayments: clientPayments,
			Bonus:          bonus,
			Deductions:     entry.Deductions,
			TotalSalary:    total,
			Status:         StatusDraft,
			PlannedHours:   planned, WorkedHours: worked, MissingHours: missing, OvertimeHours: overtime,
		}

		saved, err := s.repo.UpsertSalary(ctx, userID, record)
		if err != nil {
			return nil, err
		}

		responses = append(responses, NewSalaryResponse(saved))
	}

	return responses, nil
}

// ApproveSalary marks a salary record as approved
func (s *service) ApproveSalary(ctx context.Context, userID int, id int) (*SalaryResponse, error) {
	existing, err := s.repo.GetSalaryByID(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	if existing.Status != StatusDraft {
		return nil, fmt.Errorf("only draft salary can be approved")
	}
	record, err := s.repo.UpdateSalaryStatus(ctx, id, userID, StatusApproved)
	if err != nil {
		return nil, err
	}

	return NewSalaryResponse(record), nil
}

// MarkAsPaid marks a salary record as paid
func (s *service) MarkAsPaid(ctx context.Context, userID int, id int) (*SalaryResponse, error) {
	record, err := s.repo.MarkAsPaid(ctx, id, userID)
	if err != nil {
		return nil, err
	}

	return NewSalaryResponse(record), nil
}

// GetMonthlySalaryReport summarizes all salaries for a given month
func (s *service) GetMonthlySalaryReport(ctx context.Context, userID int, month time.Time) (*MonthlySalaryReport, error) {
	normalized := normalizeMonth(month)

	records, err := s.repo.GetSalariesByMonth(ctx, userID, normalized)
	if err != nil {
		return nil, err
	}

	report := &MonthlySalaryReport{
		Month:    normalized,
		Salaries: make([]SalaryResponse, 0, len(records)),
	}

	for _, record := range records {
		report.Count++
		report.TotalBaseSalary += record.BaseSalary
		report.TotalBonus += record.Bonus
		report.TotalDeductions += record.Deductions
		report.TotalSalary += record.TotalSalary
		report.Salaries = append(report.Salaries, *NewSalaryResponse(record))
	}

	return report, nil
}
