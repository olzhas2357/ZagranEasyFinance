package transaction

import "time"

type Type string
type Source string

const (
	TypeIncome  Type = "income"
	TypeExpense Type = "expense"

	SourceManual Source = "manual"
)

type Transaction struct {
	ID               int       `json:"id"`
	UserID           int       `json:"user_id"`
	Amount           float64   `json:"amount"`
	CurrencyCode     string    `json:"currency_code"`
	BaseCurrency     string    `json:"base_currency_code"`
	ExchangeRate     float64   `json:"exchange_rate"`
	ExchangeRateDate time.Time `json:"exchange_rate_date"`
	ExchangeRateID   *int64    `json:"exchange_rate_id,omitempty"`
	AmountBase       float64   `json:"amount_base"`
	RateSource       string    `json:"rate_source"`
	Type             Type      `json:"type"`
	Category         string    `json:"category"`
	Description      string    `json:"description"`
	ClientID         *int      `json:"client_id,omitempty"`
	ClientName       *string   `json:"client_name,omitempty"`
	Date             time.Time `json:"date"`
	Source           Source    `json:"source"`
	CreatedAt        time.Time `json:"created_at"`
}

type CreateRequest struct {
	Amount       float64  `json:"amount"`
	CurrencyCode string   `json:"currency_code"`
	ExchangeRate *float64 `json:"exchange_rate,omitempty"`
	Type         Type     `json:"type"`
	Category     string   `json:"category"`
	Description  string   `json:"description"`
	Date         string   `json:"date"`
	ClientID     *int     `json:"client_id,omitempty"`
}

type UpdateRequest struct {
	Amount       *float64 `json:"amount,omitempty"`
	CurrencyCode *string  `json:"currency_code,omitempty"`
	ExchangeRate *float64 `json:"exchange_rate,omitempty"`
	Type         *Type    `json:"type,omitempty"`
	Category     *string  `json:"category,omitempty"`
	Description  *string  `json:"description,omitempty"`
	Date         *string  `json:"date,omitempty"`
	ClientID     *int     `json:"client_id,omitempty"`
}

type Filter struct {
	UserID             int
	ManagerLoginUserID int
	Type               string
	Category           string
	DateFrom           string
	DateTo             string
	Page               int
	PageSize           int
}
