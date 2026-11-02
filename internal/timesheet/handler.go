package timesheet

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/Dominic-Talgatto/go-project/internal/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"math"
	"net/http"
	"strconv"
	"time"
)

type Handler struct{ db *pgxpool.Pool }

func NewHandler(db *pgxpool.Pool) *Handler { return &Handler{db: db} }
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.Week)
	r.Get("/month", h.Month)
	r.Get("/plan", h.GetPlan)
	r.Put("/plan", h.SetPlan)
	r.Put("/entry", h.SaveEntry)
	r.Put("/employees/{id}/schedule", h.SaveSchedule)
	r.Post("/employees/{id}/approve", h.ApproveMonth)
	r.Post("/employees/{id}/reopen", h.ReopenMonth)
}

type MonthRow struct {
	EmployeeID int     `json:"employee_id"`
	Name       string  `json:"name"`
	Planned    float64 `json:"planned_hours"`
	Worked     float64 `json:"worked_hours"`
	Missing    float64 `json:"missing_hours"`
	Overtime   float64 `json:"overtime_hours"`
	Status     string  `json:"status"`
}

func (h *Handler) Month(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetAccountID(r.Context())
	month, err := time.Parse("2006-01", r.URL.Query().Get("month"))
	if uid == 0 || err != nil {
		http.Error(w, "month must be YYYY-MM", 400)
		return
	}
	rows, err := h.db.Query(r.Context(), `SELECT e.id,e.name,
	COALESCE((SELECT n.norm_hours FROM work_norm_months n WHERE n.year=EXTRACT(YEAR FROM $2::date) AND n.month=EXTRACT(MONTH FROM $2::date)),0),
	COALESCE((SELECT SUM(t.hours) FROM timesheet_entries t WHERE t.employee_id=e.id AND t.user_id=e.user_id AND t.work_date >= $2::date AND t.work_date < ($2::date+INTERVAL '1 month')),0),COALESCE(a.status,'draft')
	FROM employees e LEFT JOIN timesheet_month_approvals a ON a.employee_id=e.id AND a.user_id=e.user_id AND a.month=$2::date WHERE e.user_id=$1 AND e.role='manager' AND e.status='active' ORDER BY e.name`, uid, month)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()
	out := []MonthRow{}
	for rows.Next() {
		var x MonthRow
		if err := rows.Scan(&x.EmployeeID, &x.Name, &x.Planned, &x.Worked, &x.Status); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		if x.Worked < x.Planned {
			x.Missing = x.Planned - x.Worked
		} else {
			x.Overtime = x.Worked - x.Planned
		}
		out = append(out, x)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

type monthRequest struct {
	Month string `json:"month"`
}

func (h *Handler) ApproveMonth(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetAccountID(r.Context())
	loginID := middleware.GetUserID(r.Context())
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid employee", 400)
		return
	}
	var q monthRequest
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		http.Error(w, "invalid body", 400)
		return
	}
	month, err := time.Parse("2006-01", q.Month)
	if err != nil {
		http.Error(w, "month must be YYYY-MM", 400)
		return
	}
	var hasPlan bool
	if err := h.db.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM work_norm_months WHERE year=EXTRACT(YEAR FROM $1::date) AND month=EXTRACT(MONTH FROM $1::date))`, month).Scan(&hasPlan); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if !hasPlan {
		http.Error(w, "enter the monthly plan before approving", http.StatusBadRequest)
		return
	}
	res, err := h.db.Exec(r.Context(), `INSERT INTO timesheet_month_approvals(user_id,employee_id,month,planned_hours,worked_hours,status,approved_by,approved_at)
	SELECT $1,e.id,$3,
	COALESCE((SELECT n.norm_hours FROM work_norm_months n WHERE n.year=EXTRACT(YEAR FROM $3::date) AND n.month=EXTRACT(MONTH FROM $3::date)),0),
	COALESCE((SELECT SUM(t.hours) FROM timesheet_entries t WHERE t.employee_id=e.id AND t.user_id=e.user_id AND t.work_date >= $3::date AND t.work_date < ($3::date+INTERVAL '1 month')),0),'approved',$4,NOW()
		FROM employees e WHERE e.id=$2 AND e.user_id=$1 AND e.role='manager'
		AND NOT EXISTS(SELECT 1 FROM salaries s WHERE s.user_id=$1 AND s.employee_id=$2 AND s.month=$3 AND s.status IN('approved','paid'))
		ON CONFLICT(user_id,employee_id,month) DO UPDATE SET planned_hours=EXCLUDED.planned_hours,worked_hours=EXCLUDED.worked_hours,status='approved',approved_by=EXCLUDED.approved_by,approved_at=NOW(),updated_at=NOW()`, uid, id, month, loginID)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if res.RowsAffected() == 0 {
		http.Error(w, "employee not found or salary is already approved", http.StatusConflict)
		return
	}
	w.WriteHeader(204)
}
func (h *Handler) ReopenMonth(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetAccountID(r.Context())
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	var q monthRequest
	if err != nil || json.NewDecoder(r.Body).Decode(&q) != nil {
		http.Error(w, "invalid request", 400)
		return
	}
	month, err := time.Parse("2006-01", q.Month)
	if err != nil {
		http.Error(w, "invalid month", 400)
		return
	}
	result, err := h.db.Exec(r.Context(), `UPDATE timesheet_month_approvals SET status='reopened',updated_at=NOW() WHERE user_id=$1 AND employee_id=$2 AND month=$3 AND NOT EXISTS(SELECT 1 FROM salaries s WHERE s.user_id=$1 AND s.employee_id=$2 AND s.month=$3 AND s.status IN('approved','paid'))`, uid, id, month)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if result.RowsAffected() == 0 {
		http.Error(w, "timesheet not found or salary is already approved", http.StatusConflict)
		return
	}
	w.WriteHeader(204)
}

type Day struct {
	Date    string  `json:"date"`
	Weekday int     `json:"weekday"`
	Planned float64 `json:"planned_hours"`
	Hours   float64 `json:"hours"`
	Kind    string  `json:"kind"`
	Comment string  `json:"comment"`
}

// weeklyNormHours is the standard 40-hour working week.
const weeklyNormHours = 40.0

type Row struct {
	EmployeeID        int     `json:"employee_id"`
	Name              string  `json:"name"`
	Days              []Day   `json:"days"`
	Norm              float64 `json:"norm_hours"`
	Worked            float64 `json:"worked_total"`
	Missing           float64 `json:"missing_hours"`
	Overtime          float64 `json:"overtime_hours"`
	CompletionPercent float64 `json:"completion_percent"`
}

func (h *Handler) Week(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetAccountID(r.Context())
	start, err := time.Parse("2006-01-02", r.URL.Query().Get("week"))
	if uid == 0 || err != nil {
		http.Error(w, "week must be YYYY-MM-DD", 400)
		return
	}
	rows, err := h.db.Query(r.Context(), `SELECT e.id,e.name,dates.day::date,EXTRACT(ISODOW FROM dates.day)::int,COALESCE(t.planned_hours,s.planned_hours,0),COALESCE(t.hours,0),COALESCE(t.kind,'worked'),COALESCE(t.comment,'')
	 FROM employees e CROSS JOIN generate_series($2::date, $2::date + INTERVAL '6 days', INTERVAL '1 day') AS dates(day)
	 LEFT JOIN employee_work_schedules s ON s.employee_id=e.id AND s.weekday=EXTRACT(ISODOW FROM dates.day)
	 LEFT JOIN timesheet_entries t ON t.employee_id=e.id AND t.user_id=e.user_id AND t.work_date=dates.day::date
	 WHERE e.user_id=$1 AND e.role='manager' AND e.status='active' ORDER BY e.name,dates.day`, uid, start)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer rows.Close()
	result := []Row{}
	index := map[int]int{}
	for rows.Next() {
		var id, wd int
		var name string
		var date time.Time
		var planned, hours float64
		var kind, comment string
		if err := rows.Scan(&id, &name, &date, &wd, &planned, &hours, &kind, &comment); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		i, ok := index[id]
		if !ok {
			i = len(result)
			index[id] = i
			result = append(result, Row{EmployeeID: id, Name: name, Days: []Day{}})
		}
		result[i].Days = append(result[i].Days, Day{date.Format("2006-01-02"), wd, planned, hours, kind, comment})
		result[i].Worked += hours
	}
	for i := range result {
		result[i].Norm = weeklyNormHours
		result[i].CompletionPercent = math.Round(result[i].Worked/weeklyNormHours*10000) / 100
		if result[i].Worked < weeklyNormHours {
			result[i].Missing = weeklyNormHours - result[i].Worked
		} else {
			result[i].Overtime = result[i].Worked - weeklyNormHours
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

type entryRequest struct {
	EmployeeID int      `json:"employee_id"`
	Date       string   `json:"date"`
	Hours      float64  `json:"hours"`
	Planned    *float64 `json:"planned_hours"`
	Kind       string   `json:"kind"`
	Comment    string   `json:"comment"`
}

func (h *Handler) SaveEntry(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetAccountID(r.Context())
	var q entryRequest
	if json.NewDecoder(r.Body).Decode(&q) != nil || q.EmployeeID == 0 {
		http.Error(w, "invalid body", 400)
		return
	}
	if q.Hours < 0 || q.Hours > 24 {
		http.Error(w, "hours must be 0..24", 400)
		return
	}
	if q.Planned != nil && (*q.Planned < 0 || *q.Planned > 24) {
		http.Error(w, "planned hours must be 0..24", 400)
		return
	}
	d, err := time.Parse("2006-01-02", q.Date)
	if err != nil {
		http.Error(w, "invalid date", 400)
		return
	}
	if q.Kind == "" {
		q.Kind = "worked"
	}
	res, err := h.db.Exec(r.Context(), `INSERT INTO timesheet_entries(user_id,employee_id,work_date,hours,kind,comment,planned_hours)
		SELECT $1,e.id,$3,$4,$5,$6,$7 FROM employees e WHERE e.id=$2 AND e.user_id=$1 AND e.role='manager'
		AND NOT EXISTS(SELECT 1 FROM timesheet_month_approvals a WHERE a.user_id=$1 AND a.employee_id=$2 AND a.month=date_trunc('month',$3::date)::date AND a.status='approved')
		ON CONFLICT(user_id,employee_id,work_date) DO UPDATE SET hours=EXCLUDED.hours,kind=EXCLUDED.kind,comment=EXCLUDED.comment,planned_hours=COALESCE(EXCLUDED.planned_hours,timesheet_entries.planned_hours),updated_at=NOW()`, uid, q.EmployeeID, d, q.Hours, q.Kind, q.Comment, q.Planned)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if res.RowsAffected() == 0 {
		http.Error(w, "employee not found or timesheet month is approved", http.StatusConflict)
		return
	}
	w.WriteHeader(204)
}

type scheduleRequest struct {
	Days []struct {
		Weekday int     `json:"weekday"`
		Planned float64 `json:"planned_hours"`
	} `json:"days"`
}

func (h *Handler) SaveSchedule(w http.ResponseWriter, r *http.Request) {
	uid := middleware.GetAccountID(r.Context())
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid employee", 400)
		return
	}
	var q scheduleRequest
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		http.Error(w, "invalid body", 400)
		return
	}
	tx, err := h.db.Begin(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer tx.Rollback(r.Context())
	for _, d := range q.Days {
		if d.Weekday < 1 || d.Weekday > 7 || d.Planned < 0 || d.Planned > 24 {
			http.Error(w, "invalid schedule", 400)
			return
		}
		_, err = tx.Exec(r.Context(), `INSERT INTO employee_work_schedules(user_id,employee_id,weekday,planned_hours) SELECT $1,e.id,$3,$4 FROM employees e WHERE e.id=$2 AND e.user_id=$1 ON CONFLICT(employee_id,weekday) DO UPDATE SET planned_hours=EXCLUDED.planned_hours`, uid, id, d.Weekday, d.Planned)
		if err != nil {
			http.Error(w, fmt.Sprint(err), 400)
			return
		}
	}
	if err = tx.Commit(r.Context()); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.WriteHeader(204)
}

type monthPlan struct {
	Month       string  `json:"month"`
	WorkingDays int     `json:"working_days"`
	NormHours   float64 `json:"norm_hours"`
}

// GetPlan returns the manually entered plan for a month; norm_hours is 0 when not set.
func (h *Handler) GetPlan(w http.ResponseWriter, r *http.Request) {
	month, err := time.Parse("2006-01", r.URL.Query().Get("month"))
	if err != nil {
		http.Error(w, "month must be YYYY-MM", 400)
		return
	}
	out := monthPlan{Month: month.Format("2006-01")}
	err = h.db.QueryRow(r.Context(), `SELECT working_days,norm_hours::float8 FROM work_norm_months WHERE year=EXTRACT(YEAR FROM $1::date) AND month=EXTRACT(MONTH FROM $1::date)`, month).Scan(&out.WorkingDays, &out.NormHours)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

// SetPlan saves the planned hours for a month, entered by the user.
func (h *Handler) SetPlan(w http.ResponseWriter, r *http.Request) {
	var q monthPlan
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		http.Error(w, "invalid body", 400)
		return
	}
	month, err := time.Parse("2006-01", q.Month)
	if err != nil {
		http.Error(w, "month must be YYYY-MM", 400)
		return
	}
	if q.NormHours < 0 || q.NormHours > 744 || q.WorkingDays < 0 || q.WorkingDays > 31 {
		http.Error(w, "invalid plan values", 400)
		return
	}
	if _, err := h.db.Exec(r.Context(), `INSERT INTO work_norm_months(year,month,working_days,norm_hours)
		VALUES(EXTRACT(YEAR FROM $1::date)::int,EXTRACT(MONTH FROM $1::date)::int,$2,$3)
		ON CONFLICT(year,month) DO UPDATE SET working_days=EXCLUDED.working_days,norm_hours=EXCLUDED.norm_hours`, month, q.WorkingDays, q.NormHours); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(q)
}
