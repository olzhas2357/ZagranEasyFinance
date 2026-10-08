package salary

import (
	"bytes"
	"fmt"
	"time"
)

// FlexDate unmarshals JSON date strings in "2006-01-02", "2006-01", or RFC3339 format
type FlexDate time.Time

func (d *FlexDate) UnmarshalJSON(data []byte) error {
	s := string(bytes.Trim(data, `"`))
	if s == "null" || s == "" {
		return nil
	}
	for _, layout := range []string{"2006-01-02", "2006-01", time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			*d = FlexDate(t)
			return nil
		}
	}
	return fmt.Errorf("invalid date format: %s", s)
}

func (d FlexDate) MarshalJSON() ([]byte, error) {
	return []byte(`"` + time.Time(d).Format("2006-01-02") + `"`), nil
}

func (d FlexDate) Time() time.Time {
	return time.Time(d)
}

// SalaryStatus represents the status of a salary record
type SalaryStatus string

const (
	StatusDraft    SalaryStatus = "draft"
	StatusApproved SalaryStatus = "approved"
	StatusPaid     SalaryStatus = "paid"
)

// BonusRate is the percentage of client payments awarded as bonus
const BonusRate = 0.10

// Salary represents a monthly salary record for an employee
type Salary struct {
	ID                  int          `db:"id" json:"id"`
	UserID              int          `db:"user_id" json:"user_id"`
	EmployeeID          int          `db:"employee_id" json:"employee_id"`
	Month               time.Time    `db:"month" json:"month"`
	BaseSalary          float64      `db:"base_salary" json:"base_salary"`
	ClientPayments      float64      `db:"client_payments" json:"client_payments"`
	Bonus               float64      `db:"bonus" json:"bonus"`
	Deductions          float64      `db:"deductions" json:"deductions"`
	TotalSalary         float64      `db:"total_salary" json:"total_salary"`
	PensionRate         float64      `db:"pension_rate" json:"pension_rate"`
	PensionContribution float64      `db:"pension_contribution" json:"pension_contribution"`
	IncomeTaxRate       float64      `db:"income_tax_rate" json:"income_tax_rate"`
	IncomeTax           float64      `db:"income_tax" json:"income_tax"`
	MedicalRate         float64      `db:"medical_rate" json:"medical_rate"`
	MedicalContribution float64      `db:"medical_contribution" json:"medical_contribution"`
	StatutoryDeductions float64      `db:"statutory_deductions" json:"statutory_deductions"`
	SocialRate          float64      `db:"social_rate" json:"social_rate"`
	SocialContribution  float64      `db:"social_contribution" json:"social_contribution"`
	NetSalary           float64      `db:"net_salary" json:"net_salary"`
	EmployerCost        float64      `db:"employer_cost" json:"employer_cost"`
	CalculationCountry  string       `db:"calculation_country_code" json:"calculation_country_code"`
	CurrencyCode        string       `db:"currency_code" json:"currency_code"`
	DeductionPolicy     string       `db:"deduction_policy_version" json:"deduction_policy_version"`
	PlannedHours        float64      `db:"planned_hours" json:"planned_hours"`
	WorkedHours         float64      `db:"worked_hours" json:"worked_hours"`
	MissingHours        float64      `db:"missing_hours" json:"missing_hours"`
	OvertimeHours       float64      `db:"overtime_hours" json:"overtime_hours"`
	Status              SalaryStatus `db:"status" json:"status"`
	CreatedAt           time.Time    `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time    `db:"updated_at" json:"updated_at"`
}

// CreateSalaryRequest is the request DTO for creating a salary record
type CreateSalaryRequest struct {
	EmployeeID     int          `json:"employee_id" validate:"required"`
	Month          FlexDate     `json:"month" validate:"required"`
	BaseSalary     float64      `json:"base_salary"`
	ClientPayments float64      `json:"client_payments"`
	Deductions     float64      `json:"deductions"`
	Status         SalaryStatus `json:"status"`
}

// UpdateSalaryRequest is the request DTO for updating a salary record
type UpdateSalaryRequest struct {
	BaseSalary     *float64      `json:"base_salary"`
	ClientPayments *float64      `json:"client_payments"`
	Deductions     *float64      `json:"deductions"`
	Status         *SalaryStatus `json:"status"`
}

// SalaryCalculationEntry describes per-employee inputs for bulk monthly calculation
type SalaryCalculationEntry struct {
	EmployeeID     int     `json:"employee_id" validate:"required"`
	ClientPayments float64 `json:"client_payments"`
	Deductions     float64 `json:"deductions"`
}

// CalculateSalaryRequest is the request DTO for calculating salaries for all employees in a month
type CalculateSalaryRequest struct {
	Month   FlexDate                 `json:"month" validate:"required"`
	Entries []SalaryCalculationEntry `json:"entries"`
}

// SalaryResponse is the response DTO for a salary record
type SalaryResponse struct {
	ID                  int          `json:"id"`
	EmployeeID          int          `json:"employee_id"`
	Month               time.Time    `json:"month"`
	BaseSalary          float64      `json:"base_salary"`
	ClientPayments      float64      `json:"client_payments"`
	Bonus               float64      `json:"bonus"`
	Deductions          float64      `json:"deductions"`
	TotalSalary         float64      `json:"total_salary"`
	PensionRate         float64      `json:"pension_rate"`
	PensionContribution float64      `json:"pension_contribution"`
	IncomeTaxRate       float64      `json:"income_tax_rate"`
	IncomeTax           float64      `json:"income_tax"`
	MedicalRate         float64      `json:"medical_rate"`
	MedicalContribution float64      `json:"medical_contribution"`
	StatutoryDeductions float64      `json:"statutory_deductions"`
	SocialRate          float64      `json:"social_rate"`
	SocialContribution  float64      `json:"social_contribution"`
	NetSalary           float64      `json:"net_salary"`
	EmployerCost        float64      `json:"employer_cost"`
	CalculationCountry  string       `json:"calculation_country_code"`
	CurrencyCode        string       `json:"currency_code"`
	DeductionPolicy     string       `json:"deduction_policy_version"`
	PlannedHours        float64      `json:"planned_hours"`
	WorkedHours         float64      `json:"worked_hours"`
	MissingHours        float64      `json:"missing_hours"`
	OvertimeHours       float64      `json:"overtime_hours"`
	Status              SalaryStatus `json:"status"`
	CreatedAt           time.Time    `json:"created_at"`
	UpdatedAt           time.Time    `json:"updated_at"`
}

// SalaryFilter is used for filtering salary records
type SalaryFilter struct {
	Month      *time.Time
	Status     SalaryStatus
	EmployeeID int
	Limit      int
	Offset     int
}

// MonthlySalaryReport summarizes salaries for a given month
type MonthlySalaryReport struct {
	Month           time.Time        `json:"month"`
	Count           int              `json:"count"`
	TotalBaseSalary float64          `json:"total_base_salary"`
	TotalBonus      float64          `json:"total_bonus"`
	TotalDeductions float64          `json:"total_deductions"`
	TotalSalary     float64          `json:"total_salary"`
	Salaries        []SalaryResponse `json:"salaries"`
}

// CalculateBonus computes the bonus for a given amount of client payments
func CalculateBonus(clientPayments float64) float64 {
	return clientPayments * BonusRate
}

// CalculateTotal computes the total salary from its components
func CalculateTotal(base, bonus, deductions float64) float64 {
	return base + bonus - deductions
}

// NewSalaryResponse converts a Salary to SalaryResponse
func NewSalaryResponse(s *Salary) *SalaryResponse {
	return &SalaryResponse{
		ID:             s.ID,
		EmployeeID:     s.EmployeeID,
		Month:          s.Month,
		BaseSalary:     s.BaseSalary,
		ClientPayments: s.ClientPayments,
		Bonus:          s.Bonus,
		Deductions:     s.Deductions,
		TotalSalary:    s.TotalSalary,
		PensionRate:    s.PensionRate, PensionContribution: s.PensionContribution,
		IncomeTaxRate: s.IncomeTaxRate, IncomeTax: s.IncomeTax,
		MedicalRate: s.MedicalRate, MedicalContribution: s.MedicalContribution,
		StatutoryDeductions: s.StatutoryDeductions,
		SocialRate:          s.SocialRate, SocialContribution: s.SocialContribution,
		NetSalary: s.NetSalary, EmployerCost: s.EmployerCost,
		CalculationCountry: s.CalculationCountry, CurrencyCode: s.CurrencyCode,
		DeductionPolicy: s.DeductionPolicy,
		PlannedHours:    s.PlannedHours, WorkedHours: s.WorkedHours,
		MissingHours: s.MissingHours, OvertimeHours: s.OvertimeHours,
		Status:    s.Status,
		CreatedAt: s.CreatedAt,
		UpdatedAt: s.UpdatedAt,
	}
}
