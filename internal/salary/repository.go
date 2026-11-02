package salary

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines the data access layer for salaries
type Repository interface {
	CreateSalary(ctx context.Context, userID int, s *Salary) (*Salary, error)
	GetSalaryByID(ctx context.Context, id int, userID int) (*Salary, error)
	GetSalaries(ctx context.Context, userID int, filter *SalaryFilter) ([]*Salary, error)
	DeleteSalary(ctx context.Context, id int, userID int) error
	GetSalariesByMonth(ctx context.Context, userID int, month time.Time) ([]*Salary, error)
	GetSalariesByStatus(ctx context.Context, userID int, status SalaryStatus) ([]*Salary, error)
	UpdateSalaryStatus(ctx context.Context, id int, userID int, status SalaryStatus) (*Salary, error)
	UpsertSalary(ctx context.Context, userID int, s *Salary) (*Salary, error)
	GetManagerCompensation(ctx context.Context, userID, employeeID int, month time.Time) (float64, float64, error)
	GetKPIBonus(ctx context.Context, userID, employeeID int, month time.Time) (float64, error)
	MarkAsPaid(ctx context.Context, id, userID int) (*Salary, error)
	GetApprovedHours(ctx context.Context, userID, employeeID int, month time.Time) (float64, float64, error)
}

// repository implements Repository
type repository struct {
	db *pgxpool.Pool
}

// NewRepository creates a new salary repository
func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

const salaryColumns = `id, user_id, employee_id, month, base_salary, client_payments,
	       bonus, deductions, total_salary, pension_rate, pension_contribution,
	       income_tax_rate, income_tax, medical_rate, medical_contribution, statutory_deductions,
	       social_rate, social_contribution, net_salary, employer_cost,
	       calculation_country_code,currency_code,deduction_policy_version,
	       planned_hours,worked_hours,missing_hours,overtime_hours,status,created_at,updated_at`

func applyStatutoryContributions(s *Salary) {
	applyStatutoryContributionsForCountry(s, "KZ")
}

func applyStatutoryContributionsForCountry(s *Salary, countryCode string) {
	if countryCode == "KG" {
		s.PensionRate = 0
		s.PensionContribution = 0
		s.IncomeTaxRate = 0
		s.IncomeTax = 0
		s.MedicalRate = 0
		s.MedicalContribution = 0
		s.StatutoryDeductions = 0
		s.SocialRate = 0
		s.SocialContribution = 0
		s.NetSalary = s.TotalSalary
		s.EmployerCost = s.TotalSalary
		s.DeductionPolicy = "KG-NOT-CONFIGURED"
		return
	}
	const minimumSalary = 85000.0
	s.PensionRate = 10
	s.IncomeTaxRate = 10
	s.MedicalRate = 2
	s.SocialRate = 5
	if s.Month.Year() < 2025 {
		s.SocialRate = 3.5
	}
	deductionBase := math.Max(s.TotalSalary, 0)
	s.PensionContribution = math.Round(deductionBase*(s.PensionRate/100)*100) / 100
	s.IncomeTax = math.Round(deductionBase*(s.IncomeTaxRate/100)*100) / 100
	s.MedicalContribution = math.Round(deductionBase*(s.MedicalRate/100)*100) / 100
	s.StatutoryDeductions = s.PensionContribution + s.IncomeTax + s.MedicalContribution
	socialBase := math.Min(math.Max(s.TotalSalary-s.PensionContribution, minimumSalary), 7*minimumSalary)
	if s.TotalSalary <= 0 {
		socialBase = 0
	}
	s.SocialContribution = math.Round(socialBase*(s.SocialRate/100)*100) / 100
	s.NetSalary = s.TotalSalary - s.StatutoryDeductions
	s.EmployerCost = s.TotalSalary + s.SocialContribution
	s.DeductionPolicy = "KZ-2025"
}

func (r *repository) companyAccountingSettings(ctx context.Context, userID int) (string, string, error) {
	var country, currency string
	err := r.db.QueryRow(ctx, `SELECT c.country_code,c.base_currency_code FROM users u JOIN companies c ON c.id=u.company_id WHERE u.id=$1`, userID).
		Scan(&country, &currency)
	return country, currency, err
}

func scanSalary(row pgx.Row) (*Salary, error) {
	s := &Salary{}
	err := row.Scan(
		&s.ID, &s.UserID, &s.EmployeeID, &s.Month, &s.BaseSalary,
		&s.ClientPayments, &s.Bonus, &s.Deductions, &s.TotalSalary,
		&s.PensionRate, &s.PensionContribution,
		&s.IncomeTaxRate, &s.IncomeTax, &s.MedicalRate, &s.MedicalContribution, &s.StatutoryDeductions,
		&s.SocialRate, &s.SocialContribution, &s.NetSalary, &s.EmployerCost,
		&s.CalculationCountry, &s.CurrencyCode, &s.DeductionPolicy,
		&s.PlannedHours, &s.WorkedHours, &s.MissingHours, &s.OvertimeHours,
		&s.Status, &s.CreatedAt, &s.UpdatedAt,
	)
	return s, err
}

// CreateSalary creates a new salary record
func (r *repository) CreateSalary(ctx context.Context, userID int, s *Salary) (*Salary, error) {
	country, currency, err := r.companyAccountingSettings(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to load company accounting settings: %w", err)
	}
	s.CalculationCountry, s.CurrencyCode = country, currency
	applyStatutoryContributionsForCountry(s, country)
	s.UserID = userID
	s.CreatedAt = time.Now()
	s.UpdatedAt = time.Now()

	query := `
		INSERT INTO salaries (user_id, employee_id, month, base_salary, client_payments,
		                      bonus,deductions,total_salary,pension_rate,pension_contribution,income_tax_rate,income_tax,medical_rate,medical_contribution,statutory_deductions,social_rate,social_contribution,net_salary,employer_cost,calculation_country_code,currency_code,deduction_policy_version,planned_hours,worked_hours,missing_hours,overtime_hours,status,created_at,updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29)
		RETURNING id
	`

	err = r.db.QueryRow(ctx, query,
		s.UserID, s.EmployeeID, s.Month, s.BaseSalary, s.ClientPayments,
		s.Bonus, s.Deductions, s.TotalSalary, s.PensionRate, s.PensionContribution,
		s.IncomeTaxRate, s.IncomeTax, s.MedicalRate, s.MedicalContribution, s.StatutoryDeductions,
		s.SocialRate, s.SocialContribution, s.NetSalary, s.EmployerCost,
		s.CalculationCountry, s.CurrencyCode, s.DeductionPolicy,
		s.PlannedHours, s.WorkedHours, s.MissingHours, s.OvertimeHours, s.Status, s.CreatedAt, s.UpdatedAt,
	).Scan(&s.ID)

	if err != nil {
		return nil, fmt.Errorf("failed to create salary: %w", err)
	}

	return s, nil
}

// UpsertSalary creates or updates a salary record for (user_id, employee_id, month)
func (r *repository) UpsertSalary(ctx context.Context, userID int, s *Salary) (*Salary, error) {
	country, currency, err := r.companyAccountingSettings(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to load company accounting settings: %w", err)
	}
	s.CalculationCountry, s.CurrencyCode = country, currency
	applyStatutoryContributionsForCountry(s, country)
	s.UserID = userID
	now := time.Now()
	s.UpdatedAt = now

	query := `
		INSERT INTO salaries (user_id, employee_id, month, base_salary, client_payments,
		                      bonus,deductions,total_salary,pension_rate,pension_contribution,income_tax_rate,income_tax,medical_rate,medical_contribution,statutory_deductions,social_rate,social_contribution,net_salary,employer_cost,calculation_country_code,currency_code,deduction_policy_version,planned_hours,worked_hours,missing_hours,overtime_hours,status,created_at,updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$28)
		ON CONFLICT (user_id, employee_id, month)
		DO UPDATE SET
			base_salary = EXCLUDED.base_salary,
			client_payments = EXCLUDED.client_payments,
			bonus = EXCLUDED.bonus,
			deductions = EXCLUDED.deductions,
			total_salary = EXCLUDED.total_salary,
			pension_rate=EXCLUDED.pension_rate,pension_contribution=EXCLUDED.pension_contribution,
			income_tax_rate=EXCLUDED.income_tax_rate,income_tax=EXCLUDED.income_tax,
			medical_rate=EXCLUDED.medical_rate,medical_contribution=EXCLUDED.medical_contribution,
			statutory_deductions=EXCLUDED.statutory_deductions,
			social_rate=EXCLUDED.social_rate,social_contribution=EXCLUDED.social_contribution,
			net_salary=EXCLUDED.net_salary,employer_cost=EXCLUDED.employer_cost,
			calculation_country_code=EXCLUDED.calculation_country_code,currency_code=EXCLUDED.currency_code,
			deduction_policy_version=EXCLUDED.deduction_policy_version,
			planned_hours=EXCLUDED.planned_hours,worked_hours=EXCLUDED.worked_hours,
			missing_hours=EXCLUDED.missing_hours,overtime_hours=EXCLUDED.overtime_hours,
			updated_at = EXCLUDED.updated_at
		WHERE salaries.status = 'draft'
		RETURNING ` + salaryColumns

	row := r.db.QueryRow(ctx, query,
		s.UserID, s.EmployeeID, s.Month, s.BaseSalary, s.ClientPayments,
		s.Bonus, s.Deductions, s.TotalSalary, s.PensionRate, s.PensionContribution,
		s.IncomeTaxRate, s.IncomeTax, s.MedicalRate, s.MedicalContribution, s.StatutoryDeductions,
		s.SocialRate, s.SocialContribution, s.NetSalary, s.EmployerCost,
		s.CalculationCountry, s.CurrencyCode, s.DeductionPolicy,
		s.PlannedHours, s.WorkedHours, s.MissingHours, s.OvertimeHours, s.Status, now,
	)

	result, err := scanSalary(row)
	if err == pgx.ErrNoRows {
		return r.getSalaryByEmployeeMonth(ctx, userID, s.EmployeeID, s.Month)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to upsert salary: %w", err)
	}

	return result, nil
}

func (r *repository) GetApprovedHours(ctx context.Context, userID, employeeID int, month time.Time) (float64, float64, error) {
	var planned, worked float64
	err := r.db.QueryRow(ctx, `SELECT COALESCE((SELECT n.norm_hours FROM work_norm_months n WHERE n.year=EXTRACT(YEAR FROM a.month)::smallint AND n.month=EXTRACT(MONTH FROM a.month)::smallint), a.planned_hours), a.worked_hours
		FROM timesheet_month_approvals a WHERE a.user_id=$1 AND a.employee_id=$2 AND a.month=$3 AND a.status='approved'`, userID, employeeID, month).Scan(&planned, &worked)
	if err == pgx.ErrNoRows {
		return 0, 0, fmt.Errorf("timesheet is not approved")
	}
	return planned, worked, err
}

func (r *repository) getSalaryByEmployeeMonth(ctx context.Context, userID, employeeID int, month time.Time) (*Salary, error) {
	s, err := scanSalary(r.db.QueryRow(ctx, `SELECT `+salaryColumns+` FROM salaries WHERE user_id=$1 AND employee_id=$2 AND month=$3`, userID, employeeID, month))
	if err != nil {
		return nil, err
	}
	return s, nil
}

// GetManagerCompensation returns actual client receipts and earned commission
// for one calendar month. Each income transaction is counted once.
func (r *repository) GetManagerCompensation(ctx context.Context, userID, employeeID int, month time.Time) (float64, float64, error) {
	var payments, commission float64
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(t.amount_base),0),
		       COALESCE(SUM(t.amount_base * COALESCE(c.commission_percent,m.commission_percent_default) / 100.0),0)
		FROM managers m
		JOIN clients c ON c.responsible_manager_id=m.id AND c.user_id=m.user_id
		JOIN transactions t ON t.client_id=c.id AND t.user_id=m.user_id AND t.type='income'
		WHERE m.user_id=$1 AND m.employee_id=$2
		  AND t.date >= $3::date AND t.date < ($3::date + INTERVAL '1 month')`, userID, employeeID, month).Scan(&payments, &commission)
	return payments, commission, err
}

// GetKPIBonus sums on-time task bonuses (by submission month) and manual director bonuses for the month.
func (r *repository) GetKPIBonus(ctx context.Context, userID, employeeID int, month time.Time) (float64, error) {
	var total float64
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE((SELECT SUM(bonus_awarded) FROM employee_tasks
		        WHERE user_id=$1 AND employee_id=$2 AND status='done'
		          AND date_trunc('month', submitted_at)::date = $3::date),0)
		     + COALESCE((SELECT SUM(amount) FROM employee_bonuses
		        WHERE user_id=$1 AND employee_id=$2 AND month=$3::date),0)`, userID, employeeID, month).Scan(&total)
	return total, err
}

// MarkAsPaid creates and links exactly one salary expense in the same transaction.
func (r *repository) MarkAsPaid(ctx context.Context, id, userID int) (*Salary, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var status SalaryStatus
	var total float64
	var social float64
	var month time.Time
	var employeeName string
	var transactionID *int
	var socialTransactionID *int
	err = tx.QueryRow(ctx, `SELECT s.status,s.total_salary,s.social_contribution,s.month,e.name,s.payment_transaction_id,s.social_transaction_id
		FROM salaries s JOIN employees e ON e.id=s.employee_id
		WHERE s.id=$1 AND s.user_id=$2 FOR UPDATE`, id, userID).Scan(&status, &total, &social, &month, &employeeName, &transactionID, &socialTransactionID)
	if err != nil {
		return nil, err
	}
	if status == StatusPaid && transactionID != nil {
		if err := tx.Commit(ctx); err != nil {
			return nil, err
		}
		return r.GetSalaryByID(ctx, id, userID)
	}
	if status != StatusApproved {
		return nil, fmt.Errorf("salary must be approved before payment")
	}
	paymentDate := month.AddDate(0, 1, -1)
	var periodClosed bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(
		SELECT 1 FROM month_closures WHERE user_id=$1 AND month=TO_CHAR($2::date,'YYYY-MM') AND status='closed'
	)`, userID, paymentDate).Scan(&periodClosed); err != nil {
		return nil, err
	}
	if periodClosed {
		return nil, fmt.Errorf("financial period is closed and salary payment cannot be changed")
	}
	err = tx.QueryRow(ctx, `INSERT INTO transactions(user_id,amount,type,category,description,date,source)
		VALUES($1,$2,'expense','Зарплата',$3,$4,'manual') RETURNING id`,
		userID, total, fmt.Sprintf("Зарплата %s за %s", employeeName, month.Format("01.2006")), paymentDate).Scan(&transactionID)
	if err != nil {
		return nil, err
	}
	if social > 0 {
		err = tx.QueryRow(ctx, `INSERT INTO transactions(user_id,amount,type,category,description,date,source)
			VALUES($1,$2,'expense','Социальные отчисления',$3,$4,'manual') RETURNING id`, userID, social,
			fmt.Sprintf("Социальные отчисления за %s за %s", employeeName, month.Format("01.2006")), paymentDate).Scan(&socialTransactionID)
		if err != nil {
			return nil, err
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE salaries SET status='paid',payment_transaction_id=$3,social_transaction_id=$4,paid_at=NOW(),updated_at=NOW() WHERE id=$1 AND user_id=$2`, id, userID, transactionID, socialTransactionID); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.GetSalaryByID(ctx, id, userID)
}

// GetSalaryByID retrieves a salary record by ID
func (r *repository) GetSalaryByID(ctx context.Context, id int, userID int) (*Salary, error) {
	query := `SELECT ` + salaryColumns + ` FROM salaries WHERE id = $1 AND user_id = $2`

	s, err := scanSalary(r.db.QueryRow(ctx, query, id, userID))
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("salary not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get salary: %w", err)
	}

	return s, nil
}

// GetSalaries retrieves salary records with filters
func (r *repository) GetSalaries(ctx context.Context, userID int, filter *SalaryFilter) ([]*Salary, error) {
	if filter == nil {
		filter = &SalaryFilter{Limit: 100, Offset: 0}
	}

	query := `SELECT ` + salaryColumns + ` FROM salaries WHERE user_id = $1`
	args := []interface{}{userID}
	argCount := 2

	if filter.Month != nil {
		query += fmt.Sprintf(" AND month = $%d", argCount)
		args = append(args, *filter.Month)
		argCount++
	}
	if filter.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argCount)
		args = append(args, filter.Status)
		argCount++
	}
	if filter.EmployeeID != 0 {
		query += fmt.Sprintf(" AND employee_id = $%d", argCount)
		args = append(args, filter.EmployeeID)
		argCount++
	}

	query += fmt.Sprintf(" ORDER BY month DESC, created_at DESC LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get salaries: %w", err)
	}
	defer rows.Close()

	var salaries []*Salary
	for rows.Next() {
		s, err := scanSalary(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan salary: %w", err)
		}
		salaries = append(salaries, s)
	}

	return salaries, rows.Err()
}

// DeleteSalary deletes a salary record
func (r *repository) DeleteSalary(ctx context.Context, id int, userID int) error {
	result, err := r.db.Exec(ctx, "DELETE FROM salaries WHERE id = $1 AND user_id = $2", id, userID)
	if err != nil {
		return fmt.Errorf("failed to delete salary: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("salary not found")
	}

	return nil
}

// GetSalariesByMonth retrieves salary records for a given month
func (r *repository) GetSalariesByMonth(ctx context.Context, userID int, month time.Time) ([]*Salary, error) {
	query := `SELECT ` + salaryColumns + ` FROM salaries WHERE user_id = $1 AND month = $2 ORDER BY created_at DESC`

	rows, err := r.db.Query(ctx, query, userID, month)
	if err != nil {
		return nil, fmt.Errorf("failed to get salaries by month: %w", err)
	}
	defer rows.Close()

	var salaries []*Salary
	for rows.Next() {
		s, err := scanSalary(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan salary: %w", err)
		}
		salaries = append(salaries, s)
	}

	return salaries, rows.Err()
}

// GetSalariesByStatus retrieves salary records filtered by status
func (r *repository) GetSalariesByStatus(ctx context.Context, userID int, status SalaryStatus) ([]*Salary, error) {
	query := `SELECT ` + salaryColumns + ` FROM salaries WHERE user_id = $1 AND status = $2 ORDER BY month DESC, created_at DESC`

	rows, err := r.db.Query(ctx, query, userID, status)
	if err != nil {
		return nil, fmt.Errorf("failed to get salaries by status: %w", err)
	}
	defer rows.Close()

	var salaries []*Salary
	for rows.Next() {
		s, err := scanSalary(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan salary: %w", err)
		}
		salaries = append(salaries, s)
	}

	return salaries, rows.Err()
}

// UpdateSalaryStatus updates only the status of a salary record
func (r *repository) UpdateSalaryStatus(ctx context.Context, id int, userID int, status SalaryStatus) (*Salary, error) {
	query := `
		UPDATE salaries
		SET status = $3, updated_at = $4
		WHERE id = $1 AND user_id = $2
		RETURNING ` + salaryColumns

	s, err := scanSalary(r.db.QueryRow(ctx, query, id, userID, status, time.Now()))
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("salary not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to update salary status: %w", err)
	}

	return s, nil
}
