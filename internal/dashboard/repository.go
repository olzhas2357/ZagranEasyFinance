package dashboard

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

type Summary struct {
	TotalIncome    float64 `json:"total_income"`
	TotalExpenses  float64 `json:"total_expenses"`
	Profit         float64 `json:"profit"`
	TotalClients   int     `json:"total_clients"`
	CompletedSales int     `json:"completed_sales"`
	SalesAmount    float64 `json:"sales_amount"`
	ClientRevenue  float64 `json:"client_revenue"`
	Period         string  `json:"period"`
}

type SalesPerformance struct {
	ManagerID      int     `json:"manager_id"`
	ManagerName    string  `json:"manager_name"`
	ClientCount    int     `json:"client_count"`
	CompletedSales int     `json:"completed_sales"`
	SalesAmount    float64 `json:"sales_amount"`
	ClientRevenue  float64 `json:"client_revenue"`
}

type Breakdown struct {
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Count    int     `json:"count"`
	Percent  float64 `json:"percent"`
}

type CashFlowPoint struct {
	Date    time.Time `json:"date"`
	Income  float64   `json:"income"`
	Expense float64   `json:"expense"`
	Balance float64   `json:"balance"`
}

func (r *Repository) Summary(ctx context.Context, userID int) (Summary, error) {
	var result Summary
	err := r.db.QueryRow(ctx, `SELECT COALESCE(SUM(amount_base) FILTER (WHERE type='income'),0), COALESCE(SUM(amount_base) FILTER (WHERE type='expense'),0) FROM transactions WHERE user_id=$1`, userID).Scan(&result.TotalIncome, &result.TotalExpenses)
	if err != nil {
		return result, err
	}
	err = r.db.QueryRow(ctx, `
		SELECT COUNT(*),
		       COUNT(*) FILTER (WHERE funnel = 'sales' AND (stage_id = 5 OR status = 'completed')),
		       COALESCE(SUM(contract_amount) FILTER (WHERE funnel = 'sales' AND (stage_id = 5 OR status = 'completed')), 0),
		       (SELECT COALESCE(SUM(t.amount_base), 0) FROM transactions t
		        WHERE t.user_id = $1 AND t.type = 'income' AND t.client_id IS NOT NULL)
		FROM clients WHERE user_id = $1`, userID).Scan(
		&result.TotalClients, &result.CompletedSales, &result.SalesAmount, &result.ClientRevenue)
	result.Profit = result.TotalIncome - result.TotalExpenses
	result.Period = "За всё время"
	return result, err
}

func (r *Repository) SalesPerformance(ctx context.Context, userID int) ([]SalesPerformance, error) {
	rows, err := r.db.Query(ctx, `
		SELECT m.id, m.name,
		       COUNT(c.id),
		       COUNT(c.id) FILTER (WHERE c.funnel = 'sales' AND (c.stage_id = 5 OR c.status = 'completed')),
		       COALESCE(SUM(c.contract_amount) FILTER (WHERE c.funnel = 'sales' AND (c.stage_id = 5 OR c.status = 'completed')), 0),
		       COALESCE((SELECT SUM(t.amount_base)
		                 FROM transactions t JOIN clients paid_client ON paid_client.id = t.client_id
		                 WHERE t.user_id = m.user_id AND t.type = 'income'
		                   AND paid_client.responsible_manager_id = m.id), 0)
		FROM managers m
		LEFT JOIN clients c ON c.responsible_manager_id = m.id AND c.user_id = m.user_id
		WHERE m.user_id = $1
		GROUP BY m.id, m.name
		ORDER BY COUNT(c.id) FILTER (WHERE c.funnel = 'sales' AND (c.stage_id = 5 OR c.status = 'completed')) DESC,
		         COALESCE((SELECT SUM(t.amount_base)
		                   FROM transactions t JOIN clients paid_client ON paid_client.id = t.client_id
		                   WHERE t.user_id = m.user_id AND t.type = 'income'
		                     AND paid_client.responsible_manager_id = m.id), 0) DESC,
		         m.name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]SalesPerformance, 0)
	for rows.Next() {
		var item SalesPerformance
		if err := rows.Scan(&item.ManagerID, &item.ManagerName, &item.ClientCount,
			&item.CompletedSales, &item.SalesAmount, &item.ClientRevenue); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) Breakdown(ctx context.Context, userID int) ([]Breakdown, error) {
	rows, err := r.db.Query(ctx, `SELECT category, SUM(amount_base), COUNT(*) FROM transactions WHERE user_id=$1 AND type='expense' GROUP BY category ORDER BY SUM(amount_base) DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []Breakdown
	var total float64
	for rows.Next() {
		var item Breakdown
		if err := rows.Scan(&item.Category, &item.Amount, &item.Count); err != nil {
			return nil, err
		}
		total += item.Amount
		result = append(result, item)
	}
	for i := range result {
		if total > 0 {
			result[i].Percent = result[i].Amount / total * 100
		}
	}
	return result, rows.Err()
}

func (r *Repository) CashFlow(ctx context.Context, userID int) ([]CashFlowPoint, error) {
	rows, err := r.db.Query(ctx, `SELECT date, COALESCE(SUM(amount_base) FILTER (WHERE type='income'),0), COALESCE(SUM(amount_base) FILTER (WHERE type='expense'),0) FROM transactions WHERE user_id=$1 GROUP BY date ORDER BY date`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []CashFlowPoint
	var balance float64
	for rows.Next() {
		var item CashFlowPoint
		if err := rows.Scan(&item.Date, &item.Income, &item.Expense); err != nil {
			return nil, err
		}
		balance += item.Income - item.Expense
		item.Balance = balance
		result = append(result, item)
	}
	return result, rows.Err()
}
