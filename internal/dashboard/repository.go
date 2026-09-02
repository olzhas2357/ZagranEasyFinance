package dashboard

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

type Summary struct {
	TotalIncome   float64 `json:"total_income"`
	TotalExpenses float64 `json:"total_expenses"`
	Profit        float64 `json:"profit"`
	Period        string  `json:"period"`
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
	err := r.db.QueryRow(ctx, `SELECT COALESCE(SUM(amount) FILTER (WHERE type='income'),0), COALESCE(SUM(amount) FILTER (WHERE type='expense'),0) FROM transactions WHERE user_id=$1`, userID).Scan(&result.TotalIncome, &result.TotalExpenses)
	result.Profit = result.TotalIncome - result.TotalExpenses
	result.Period = "За всё время"
	return result, err
}

func (r *Repository) Breakdown(ctx context.Context, userID int) ([]Breakdown, error) {
	rows, err := r.db.Query(ctx, `SELECT category, SUM(amount), COUNT(*) FROM transactions WHERE user_id=$1 AND type='expense' GROUP BY category ORDER BY SUM(amount) DESC`, userID)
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
	rows, err := r.db.Query(ctx, `SELECT date, COALESCE(SUM(amount) FILTER (WHERE type='income'),0), COALESCE(SUM(amount) FILTER (WHERE type='expense'),0) FROM transactions WHERE user_id=$1 GROUP BY date ORDER BY date`, userID)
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
