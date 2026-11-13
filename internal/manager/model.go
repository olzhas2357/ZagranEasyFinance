package manager

import "time"

type Manager struct {
	ID                       int       `json:"id"`
	UserID                   int       `json:"user_id"`
	Name                     string    `json:"name"`
	Email                    string    `json:"email"`
	Phone                    string    `json:"phone"`
	FixedSalary              float64   `json:"fixed_salary"`
	CommissionPercentDefault float64   `json:"commission_percent_default"`
	IsActive                 bool      `json:"is_active"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

type CreateManagerRequest struct {
	Name                     string  `json:"name"`
	Email                    string  `json:"email"`
	Phone                    string  `json:"phone"`
	FixedSalary              float64 `json:"fixed_salary"`
	CommissionPercentDefault float64 `json:"commission_percent_default"`
}

type UpdateManagerRequest struct {
	Name                     *string  `json:"name"`
	Email                    *string  `json:"email"`
	Phone                    *string  `json:"phone"`
	FixedSalary              *float64 `json:"fixed_salary"`
	CommissionPercentDefault *float64 `json:"commission_percent_default"`
	IsActive                 *bool    `json:"is_active"`
}

// ManagerSalaryReport summarizes a manager's earnings: a fixed base salary plus
// a commission percentage applied to the total amount actually paid by their clients.
type ManagerSalaryReport struct {
	ManagerID         int     `json:"manager_id"`
	Name              string  `json:"name"`
	FixedSalary       float64 `json:"fixed_salary"`
	ClientCount       int     `json:"client_count"`
	TotalPaid         float64 `json:"total_paid"`
	CommissionPercent float64 `json:"commission_percent"`
	CommissionAmount  float64 `json:"commission_amount"`
	TotalSalary       float64 `json:"total_salary"`
}

type PaymentSummary struct {
	ManagerID           int     `json:"manager_id"`
	Name                string  `json:"name"`
	ClientCount         int     `json:"client_count"`
	ContractAmount      float64 `json:"contract_amount"`
	InitialDeposits     float64 `json:"initial_deposits"`
	InstallmentPayments float64 `json:"installment_payments"`
	TotalPaid           float64 `json:"total_paid"`
	Remaining           float64 `json:"remaining"`
}

type Notification struct {
	ID          int        `json:"id"`
	ManagerID   int        `json:"manager_id"`
	ManagerName string     `json:"manager_name"`
	ClientID    int        `json:"client_id"`
	ClientName  string     `json:"client_name"`
	Kind        string     `json:"kind"`
	Amount      float64    `json:"amount"`
	OccurredAt  time.Time  `json:"occurred_at"`
	ReadAt      *time.Time `json:"read_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type MonthlyPlan struct {
	ManagerID                       int     `json:"manager_id"`
	Name                            string  `json:"name"`
	Month                           string  `json:"month"`
	PlannedRevenue                  float64 `json:"planned_revenue"`
	ActualRevenue                   float64 `json:"actual_revenue"`
	PlannedClients                  int     `json:"planned_clients"`
	ActualClients                   int     `json:"actual_clients"`
	PlannedDailyNewLeads            int     `json:"planned_daily_new_leads"`
	PlannedSales                    int     `json:"planned_sales"`
	ActualSales                     int     `json:"actual_sales"`
	PlannedDailyCalls               int     `json:"planned_daily_calls"`
	ActualCalls                     int     `json:"actual_calls"`
	PlannedDailyFollowups           int     `json:"planned_daily_followups"`
	ActualFollowups                 int     `json:"actual_followups"`
	PlannedDailyQualifiedLeads      int     `json:"planned_daily_qualified_leads"`
	ActualQualifiedLeads            int     `json:"actual_qualified_leads"`
	PlannedDailyMeetings            int     `json:"planned_daily_meetings"`
	ActualMeetings                  int     `json:"actual_meetings"`
	PlannedWeeklySuccessfulMeetings int     `json:"planned_weekly_successful_meetings"`
	ActualSuccessfulMeetings        int     `json:"actual_successful_meetings"`
	PlannedDailySuccessfulMeetings  int     `json:"planned_daily_successful_meetings"`
	CompletionPercent               float64 `json:"completion_percent"`
}

type UpdateMonthlyPlanRequest struct {
	Month                           string  `json:"month"`
	PlannedRevenue                  float64 `json:"planned_revenue"`
	PlannedClients                  int     `json:"planned_clients"`
	PlannedSales                    int     `json:"planned_sales"`
	PlannedDailyNewLeads            *int    `json:"planned_daily_new_leads"`
	PlannedDailyCalls               *int    `json:"planned_daily_calls"`
	PlannedDailyFollowups           *int    `json:"planned_daily_followups"`
	PlannedDailyQualifiedLeads      *int    `json:"planned_daily_qualified_leads"`
	PlannedDailyMeetings            *int    `json:"planned_daily_meetings"`
	PlannedWeeklySuccessfulMeetings *int    `json:"planned_weekly_successful_meetings"`
	PlannedDailySuccessfulMeetings  *int    `json:"planned_daily_successful_meetings"`
	ActualSuccessfulMeetings        *int    `json:"actual_successful_meetings"`
}

type DailyActivity struct {
	ManagerID           int     `json:"manager_id"`
	Name                string  `json:"name"`
	Date                string  `json:"date"`
	NewLeads            int     `json:"new_leads"`
	ProcessedLeads      int     `json:"processed_leads"`
	UnprocessedLeads    int     `json:"unprocessed_leads"`
	Calls               int     `json:"calls"`
	Followups           int     `json:"followups"`
	QualifiedLeads      int     `json:"qualified_leads"`
	ScheduledMeetings   int     `json:"scheduled_meetings"`
	SuccessfulMeetings  int     `json:"successful_meetings"`
	DealsWithPrepayment int     `json:"deals_with_prepayment"`
	PrepaymentAmount    float64 `json:"prepayment_amount"`
	FullyPaidDeals      int     `json:"fully_paid_deals"`
	FullPaymentAmount   float64 `json:"full_payment_amount"`
}

type UpsertDailyActivityRequest struct {
	Date               string `json:"date"`
	NewLeads           *int   `json:"new_leads"`
	ProcessedLeads     int    `json:"processed_leads"`
	UnprocessedLeads   int    `json:"unprocessed_leads"`
	Calls              int    `json:"calls"`
	Followups          int    `json:"followups"`
	QualifiedLeads     int    `json:"qualified_leads"`
	ScheduledMeetings  int    `json:"scheduled_meetings"`
	SuccessfulMeetings int    `json:"successful_meetings"`
}

type ManagerKPIWeights struct {
	Revenue            float64 `json:"revenue"`
	NewLeads           float64 `json:"new_leads"`
	Deals              float64 `json:"deals"`
	Calls              float64 `json:"calls"`
	Followups          float64 `json:"followups"`
	QualifiedLeads     float64 `json:"qualified_leads"`
	ScheduledMeetings  float64 `json:"scheduled_meetings"`
	SuccessfulMeetings float64 `json:"successful_meetings"`
}
