package kpi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Dominic-Talgatto/go-project/internal/middleware"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler { return &Handler{repo: repo} }

// RegisterDirectorRoutes: task assignment, review and bonuses (resource "kpi").
func (h *Handler) RegisterDirectorRoutes(r chi.Router) {
	r.Get("/summary", h.summary)
	r.Get("/tasks", h.listTasks)
	r.Post("/tasks", h.createTask)
	r.Patch("/tasks/{id}", h.updateTask)
	r.Delete("/tasks/{id}", h.deleteTask)
	r.Post("/tasks/{id}/accept", h.acceptTask)
	r.Post("/tasks/{id}/return", h.returnTask)
	r.Get("/bonuses", h.listBonuses)
	r.Post("/bonuses", h.createBonus)
	r.Delete("/bonuses/{id}", h.deleteBonus)
}

// RegisterMyRoutes: employee self-service, limited to own tasks and salary (resource "my_work").
func (h *Handler) RegisterMyRoutes(r chi.Router) {
	r.Get("/tasks", h.myTasks)
	r.Patch("/tasks/{id}/status", h.mySetStatus)
	r.Get("/salary", h.mySalary)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound), errors.Is(err, ErrEmployeeNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrProfileNotLinked):
		http.Error(w, err.Error(), http.StatusConflict)
	default:
		log.Printf("kpi: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func parseMonth(value string) (time.Time, error) {
	if value == "" {
		now := time.Now()
		return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC), nil
	}
	return time.Parse("2006-01", value)
}

func validateTask(in *TaskInput, requireFuture bool) string {
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || len(in.Title) > 200 {
		return "название задачи обязательно (до 200 символов)"
	}
	if in.Deadline.IsZero() {
		return "укажите дедлайн"
	}
	if requireFuture && in.Deadline.Before(time.Now()) {
		return "дедлайн не может быть в прошлом"
	}
	if in.BonusAmount < 0 {
		return "бонус не может быть отрицательным"
	}
	return ""
}

func idParam(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	return id, err == nil && id > 0
}

func (h *Handler) summary(w http.ResponseWriter, r *http.Request) {
	month, err := parseMonth(r.URL.Query().Get("month"))
	if err != nil {
		http.Error(w, "month must be YYYY-MM", http.StatusBadRequest)
		return
	}
	data, err := h.repo.Summary(r.Context(), middleware.GetAccountID(r.Context()), month)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, data)
}

func (h *Handler) listTasks(w http.ResponseWriter, r *http.Request) {
	employeeID, _ := strconv.Atoi(r.URL.Query().Get("employee_id"))
	data, err := h.repo.ListTasks(r.Context(), middleware.GetAccountID(r.Context()),
		TaskFilter{EmployeeID: employeeID, Status: r.URL.Query().Get("status")})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, data)
}

func (h *Handler) createTask(w http.ResponseWriter, r *http.Request) {
	var in TaskInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if in.EmployeeID <= 0 {
		http.Error(w, "выберите сотрудника", http.StatusBadRequest)
		return
	}
	if msg := validateTask(&in, true); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}
	task, err := h.repo.CreateTask(r.Context(), middleware.GetAccountID(r.Context()), &in)
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
	writeJSON(w, task)
}

func (h *Handler) updateTask(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	var in TaskInput
	if !ok || json.NewDecoder(r.Body).Decode(&in) != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if msg := validateTask(&in, false); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}
	task, err := h.repo.UpdateTask(r.Context(), middleware.GetAccountID(r.Context()), id, &in)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, task)
}

func (h *Handler) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.repo.DeleteTask(r.Context(), middleware.GetAccountID(r.Context()), id); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) acceptTask(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	task, err := h.repo.AcceptTask(r.Context(), middleware.GetAccountID(r.Context()), id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, task)
}

func (h *Handler) returnTask(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	task, err := h.repo.ReturnTask(r.Context(), middleware.GetAccountID(r.Context()), id)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, task)
}

func (h *Handler) listBonuses(w http.ResponseWriter, r *http.Request) {
	month, err := parseMonth(r.URL.Query().Get("month"))
	if err != nil {
		http.Error(w, "month must be YYYY-MM", http.StatusBadRequest)
		return
	}
	data, err := h.repo.ListBonuses(r.Context(), middleware.GetAccountID(r.Context()), 0, month)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, data)
}

func (h *Handler) createBonus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		EmployeeID int     `json:"employee_id"`
		Month      string  `json:"month"`
		Amount     float64 `json:"amount"`
		Reason     string  `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	month, err := parseMonth(in.Month)
	if err != nil || in.EmployeeID <= 0 || in.Amount <= 0 {
		http.Error(w, "укажите сотрудника, месяц (YYYY-MM) и сумму больше 0", http.StatusBadRequest)
		return
	}
	reason := strings.TrimSpace(in.Reason)
	if len(reason) > 300 {
		http.Error(w, "причина слишком длинная", http.StatusBadRequest)
		return
	}
	bonus, err := h.repo.CreateBonus(r.Context(), middleware.GetAccountID(r.Context()), in.EmployeeID, month, in.Amount, reason)
	if err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
	writeJSON(w, bonus)
}

func (h *Handler) deleteBonus(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	if !ok {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	if err := h.repo.DeleteBonus(r.Context(), middleware.GetAccountID(r.Context()), id); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) myEmployeeID(r *http.Request) (int, error) {
	return h.repo.EmployeeIDForLogin(r.Context(), middleware.GetAccountID(r.Context()), middleware.GetUserID(r.Context()))
}

func (h *Handler) myTasks(w http.ResponseWriter, r *http.Request) {
	employeeID, err := h.myEmployeeID(r)
	if err != nil {
		fail(w, err)
		return
	}
	data, err := h.repo.ListTasks(r.Context(), middleware.GetAccountID(r.Context()), TaskFilter{EmployeeID: employeeID})
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, data)
}

func (h *Handler) mySetStatus(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(r)
	var in struct {
		Status string `json:"status"`
	}
	if !ok || json.NewDecoder(r.Body).Decode(&in) != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	if in.Status != "todo" && in.Status != "in_progress" && in.Status != "review" {
		http.Error(w, "статус: todo, in_progress или review", http.StatusBadRequest)
		return
	}
	employeeID, err := h.myEmployeeID(r)
	if err != nil {
		fail(w, err)
		return
	}
	task, err := h.repo.SetEmployeeStatus(r.Context(), middleware.GetAccountID(r.Context()), employeeID, id, in.Status)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, task)
}

func (h *Handler) mySalary(w http.ResponseWriter, r *http.Request) {
	month, err := parseMonth(r.URL.Query().Get("month"))
	if err != nil {
		http.Error(w, "month must be YYYY-MM", http.StatusBadRequest)
		return
	}
	accountID := middleware.GetAccountID(r.Context())
	employeeID, err := h.myEmployeeID(r)
	if err != nil {
		fail(w, err)
		return
	}
	summary, err := h.repo.EmployeeSummary(r.Context(), accountID, employeeID, month)
	if err != nil {
		fail(w, err)
		return
	}
	bonuses, err := h.repo.ListBonuses(r.Context(), accountID, employeeID, month)
	if err != nil {
		fail(w, err)
		return
	}
	salaries, err := h.repo.EmployeeSalaries(r.Context(), accountID, employeeID)
	if err != nil {
		fail(w, err)
		return
	}
	writeJSON(w, map[string]interface{}{"month": month.Format("2006-01"), "kpi": summary, "bonuses": bonuses, "salaries": salaries})
}
