package kpi

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound         = errors.New("not found")
	ErrEmployeeNotFound = errors.New("employee not found")
	ErrProfileNotLinked = errors.New("аккаунт не связан с карточкой сотрудника: email аккаунта должен совпадать с email сотрудника")
)

type Task struct {
	ID           int        `json:"id"`
	EmployeeID   int        `json:"employee_id"`
	EmployeeName string     `json:"employee_name"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	Deadline     time.Time  `json:"deadline"`
	BonusAmount  float64    `json:"bonus_amount"`
	Status       string     `json:"status"`
	SubmittedAt  *time.Time `json:"submitted_at"`
	AcceptedAt   *time.Time `json:"accepted_at"`
	OnTime       *bool      `json:"on_time"`
	BonusAwarded float64    `json:"bonus_awarded"`
	Overdue      bool       `json:"overdue"`
	CreatedAt    time.Time  `json:"created_at"`
}

type TaskInput struct {
	EmployeeID  int       `json:"employee_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Deadline    time.Time `json:"deadline"`
	BonusAmount float64   `json:"bonus_amount"`
}

type TaskFilter struct {
	EmployeeID int
	Status     string
}

type Summary struct {
	EmployeeID   int     `json:"employee_id"`
	EmployeeName string  `json:"employee_name"`
	Position     string  `json:"position"`
	Open         int     `json:"open"`
	Overdue      int     `json:"overdue"`
	DoneOnTime   int     `json:"done_on_time"`
	DoneLate     int     `json:"done_late"`
	TaskBonus    float64 `json:"task_bonus"`
	ManualBonus  float64 `json:"manual_bonus"`
	TotalBonus   float64 `json:"total_bonus"`
}

type Bonus struct {
	ID           int       `json:"id"`
	EmployeeID   int       `json:"employee_id"`
	EmployeeName string    `json:"employee_name"`
	Month        string    `json:"month"`
	Amount       float64   `json:"amount"`
	Reason       string    `json:"reason"`
	CreatedAt    time.Time `json:"created_at"`
}

type SalaryRow struct {
	Month       string  `json:"month"`
	BaseSalary  float64 `json:"base_salary"`
	Bonus       float64 `json:"bonus"`
	Deductions  float64 `json:"deductions"`
	TotalSalary float64 `json:"total_salary"`
	NetSalary   float64 `json:"net_salary"`
	Currency    string  `json:"currency_code"`
	Status      string  `json:"status"`
}

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

const taskSelect = `
	SELECT t.id, t.employee_id, e.name, t.title, t.description, t.deadline, t.bonus_amount, t.status,
	       t.submitted_at, t.accepted_at, t.on_time, t.bonus_awarded,
	       (t.status IN ('todo','in_progress') AND t.deadline < NOW()), t.created_at
	FROM employee_tasks t JOIN employees e ON e.id = t.employee_id AND e.user_id = t.user_id`

func scanTask(row pgx.Row) (*Task, error) {
	var t Task
	err := row.Scan(&t.ID, &t.EmployeeID, &t.EmployeeName, &t.Title, &t.Description, &t.Deadline, &t.BonusAmount,
		&t.Status, &t.SubmittedAt, &t.AcceptedAt, &t.OnTime, &t.BonusAwarded, &t.Overdue, &t.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, ErrNotFound
	}
	return &t, err
}

func (r *Repository) getTask(ctx context.Context, accountID, id int) (*Task, error) {
	return scanTask(r.db.QueryRow(ctx, taskSelect+` WHERE t.user_id=$1 AND t.id=$2`, accountID, id))
}

// EmployeeIDForLogin links a login account to its employee card by email.
func (r *Repository) EmployeeIDForLogin(ctx context.Context, accountID, loginUserID int) (int, error) {
	rows, err := r.db.Query(ctx, `
		SELECT e.id FROM employees e JOIN users u ON u.id=$2
		WHERE e.user_id=$1 AND NULLIF(trim(e.email),'') IS NOT NULL AND u.email IS NOT NULL
		  AND lower(trim(e.email)) = lower(trim(u.email))`, accountID, loginUserID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(ids) != 1 {
		return 0, ErrProfileNotLinked
	}
	return ids[0], nil
}

func (r *Repository) CreateTask(ctx context.Context, accountID int, in *TaskInput) (*Task, error) {
	var id int
	err := r.db.QueryRow(ctx, `
		INSERT INTO employee_tasks (user_id, employee_id, title, description, deadline, bonus_amount)
		SELECT $1, e.id, $3, $4, $5, $6 FROM employees e WHERE e.id=$2 AND e.user_id=$1 AND e.status='active'
		RETURNING id`, accountID, in.EmployeeID, in.Title, in.Description, in.Deadline, in.BonusAmount).Scan(&id)
	if err == pgx.ErrNoRows {
		return nil, ErrEmployeeNotFound
	}
	if err != nil {
		return nil, err
	}
	return r.getTask(ctx, accountID, id)
}

func (r *Repository) ListTasks(ctx context.Context, accountID int, f TaskFilter) ([]*Task, error) {
	rows, err := r.db.Query(ctx, taskSelect+`
		WHERE t.user_id=$1 AND ($2=0 OR t.employee_id=$2) AND ($3='' OR t.status=$3)
		ORDER BY (t.status='done'), t.deadline`, accountID, f.EmployeeID, f.Status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tasks := []*Task{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (r *Repository) UpdateTask(ctx context.Context, accountID, id int, in *TaskInput) (*Task, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE employee_tasks SET title=$3, description=$4, deadline=$5, bonus_amount=$6, updated_at=NOW()
		WHERE user_id=$1 AND id=$2 AND status <> 'done'`, accountID, id, in.Title, in.Description, in.Deadline, in.BonusAmount)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.getTask(ctx, accountID, id)
}

func (r *Repository) DeleteTask(ctx context.Context, accountID, id int) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM employee_tasks WHERE user_id=$1 AND id=$2 AND status <> 'done'`, accountID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SetEmployeeStatus lets an employee move own task between todo, in_progress and review.
func (r *Repository) SetEmployeeStatus(ctx context.Context, accountID, employeeID, id int, status string) (*Task, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE employee_tasks SET status=$4::varchar,
		       submitted_at = CASE WHEN $4::varchar='review' THEN NOW() ELSE NULL END, updated_at=NOW()
		WHERE user_id=$1 AND employee_id=$2 AND id=$3 AND status <> 'done'`, accountID, employeeID, id, status)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.getTask(ctx, accountID, id)
}

// AcceptTask finalizes a submitted task. The bonus is awarded only when it was submitted before the deadline.
func (r *Repository) AcceptTask(ctx context.Context, accountID, id int) (*Task, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE employee_tasks SET status='done', accepted_at=NOW(), on_time=(submitted_at <= deadline),
		       bonus_awarded=CASE WHEN submitted_at <= deadline THEN bonus_amount ELSE 0 END, updated_at=NOW()
		WHERE user_id=$1 AND id=$2 AND status='review'`, accountID, id)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.getTask(ctx, accountID, id)
}

func (r *Repository) ReturnTask(ctx context.Context, accountID, id int) (*Task, error) {
	tag, err := r.db.Exec(ctx, `
		UPDATE employee_tasks SET status='in_progress', submitted_at=NULL, updated_at=NOW()
		WHERE user_id=$1 AND id=$2 AND status='review'`, accountID, id)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrNotFound
	}
	return r.getTask(ctx, accountID, id)
}

func (r *Repository) Summary(ctx context.Context, accountID int, month time.Time) ([]Summary, error) {
	rows, err := r.db.Query(ctx, `
		SELECT e.id, e.name, e.position,
		       COUNT(t.id) FILTER (WHERE t.status IN ('todo','in_progress','review')),
		       COUNT(t.id) FILTER (WHERE t.status IN ('todo','in_progress') AND t.deadline < NOW()),
		       COUNT(t.id) FILTER (WHERE t.status='done' AND t.on_time),
		       COUNT(t.id) FILTER (WHERE t.status='done' AND NOT t.on_time),
		       COALESCE(SUM(t.bonus_awarded) FILTER (WHERE t.status='done'),0),
		       (SELECT COALESCE(SUM(b.amount),0) FROM employee_bonuses b
		         WHERE b.user_id=e.user_id AND b.employee_id=e.id AND b.month=$2::date)
		FROM employees e
		LEFT JOIN employee_tasks t ON t.employee_id=e.id AND t.user_id=e.user_id
		     AND (t.status <> 'done' OR date_trunc('month', t.submitted_at)::date = $2::date)
		WHERE e.user_id=$1 AND e.status='active'
		GROUP BY e.id ORDER BY e.name`, accountID, month)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Summary{}
	for rows.Next() {
		var s Summary
		if err := rows.Scan(&s.EmployeeID, &s.EmployeeName, &s.Position, &s.Open, &s.Overdue,
			&s.DoneOnTime, &s.DoneLate, &s.TaskBonus, &s.ManualBonus); err != nil {
			return nil, err
		}
		s.TotalBonus = s.TaskBonus + s.ManualBonus
		result = append(result, s)
	}
	return result, rows.Err()
}

// EmployeeSummary returns KPI numbers of one employee for a month.
func (r *Repository) EmployeeSummary(ctx context.Context, accountID, employeeID int, month time.Time) (*Summary, error) {
	all, err := r.Summary(ctx, accountID, month)
	if err != nil {
		return nil, err
	}
	for i := range all {
		if all[i].EmployeeID == employeeID {
			return &all[i], nil
		}
	}
	return &Summary{EmployeeID: employeeID}, nil
}

func (r *Repository) CreateBonus(ctx context.Context, accountID, employeeID int, month time.Time, amount float64, reason string) (*Bonus, error) {
	var b Bonus
	var m time.Time
	err := r.db.QueryRow(ctx, `
		INSERT INTO employee_bonuses (user_id, employee_id, month, amount, reason)
		SELECT $1, e.id, $3::date, $4, $5 FROM employees e WHERE e.id=$2 AND e.user_id=$1
		RETURNING id, employee_id, month, amount, reason, created_at`, accountID, employeeID, month, amount, reason).
		Scan(&b.ID, &b.EmployeeID, &m, &b.Amount, &b.Reason, &b.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, ErrEmployeeNotFound
	}
	b.Month = m.Format("2006-01")
	return &b, err
}

func (r *Repository) ListBonuses(ctx context.Context, accountID, employeeID int, month time.Time) ([]Bonus, error) {
	rows, err := r.db.Query(ctx, `
		SELECT b.id, b.employee_id, e.name, b.month, b.amount, b.reason, b.created_at
		FROM employee_bonuses b JOIN employees e ON e.id=b.employee_id AND e.user_id=b.user_id
		WHERE b.user_id=$1 AND b.month=$2::date AND ($3=0 OR b.employee_id=$3)
		ORDER BY b.created_at DESC`, accountID, month, employeeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Bonus{}
	for rows.Next() {
		var b Bonus
		var m time.Time
		if err := rows.Scan(&b.ID, &b.EmployeeID, &b.EmployeeName, &m, &b.Amount, &b.Reason, &b.CreatedAt); err != nil {
			return nil, err
		}
		b.Month = m.Format("2006-01")
		result = append(result, b)
	}
	return result, rows.Err()
}

func (r *Repository) DeleteBonus(ctx context.Context, accountID, id int) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM employee_bonuses WHERE user_id=$1 AND id=$2`, accountID, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// EmployeeSalaries returns only confirmed (approved or paid) payroll rows of one employee.
func (r *Repository) EmployeeSalaries(ctx context.Context, accountID, employeeID int) ([]SalaryRow, error) {
	rows, err := r.db.Query(ctx, `
		SELECT month, base_salary, bonus, deductions, total_salary, net_salary, currency_code, status
		FROM salaries
		WHERE user_id=$1 AND employee_id=$2 AND status IN ('approved','paid')
		ORDER BY month DESC LIMIT 24`, accountID, employeeID)
	if err != nil {
		return nil, fmt.Errorf("load salaries: %w", err)
	}
	defer rows.Close()
	result := []SalaryRow{}
	for rows.Next() {
		var s SalaryRow
		var m time.Time
		if err := rows.Scan(&m, &s.BaseSalary, &s.Bonus, &s.Deductions, &s.TotalSalary, &s.NetSalary, &s.Currency, &s.Status); err != nil {
			return nil, err
		}
		s.Month = m.Format("2006-01")
		result = append(result, s)
	}
	return result, rows.Err()
}
